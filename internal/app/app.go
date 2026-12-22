package app

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"runtime/debug"
	"time"

	"go.uber.org/zap"

	"gorm.io/gorm"

	agent "txing-ai/internal/agent/agent"
	"txing-ai/internal/global"
	"txing-ai/internal/global/config"
	"txing-ai/internal/global/logging/log"
	"txing-ai/internal/iface"
	"txing-ai/internal/middleware"
	obs "txing-ai/internal/observability"
	"txing-ai/internal/route"
	"txing-ai/internal/tool/mcp"
	toolops "txing-ai/internal/tool/ops"
	"txing-ai/internal/utils"
	"txing-ai/internal/utils/captcha"

	blogsvc "txing-ai/internal/service/blog"
	wikisvc "txing-ai/internal/service/wiki"
	workflowservice "txing-ai/internal/service/workflow"

	"github.com/gin-gonic/gin"
)

type Server interface {
	Start()
	Shutdown(context.Context) error
}

type server struct {
	impl        *http.Server
	resProvider iface.ResourceProvider
	obsStop     func()
}

// serverPort 服务监听端口（/ Service listen port）
// 必须在包级注册：global.LoadConfig 会先执行 flag.Parse()，
// 局部定义的 -port 到那时还未注册，命令行传入会报 "flag provided but not defined"
var serverPort = flag.Int("port", 8080, "port to listen on")

var _ Server = (*server)(nil)

func (s *server) Start() {

	go func() {
		defer func() {
			if r := recover(); r != nil {
				log.Error("http server panic recovered", zap.Any("panic", r), zap.String("stack", string(debug.Stack())))
			}
		}()
		if err := s.impl.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("listen and serve error", zap.Error(err))
		}
		log.Info("server closed")
	}()
}

func (s *server) Shutdown(ctx context.Context) error {
	// 停 observability 采样（best-effort 收尾采样落槽）
	if s.obsStop != nil {
		s.obsStop()
	}

	err := s.resProvider.GetRedisClient().Close()
	if err != nil {
		log.Error("redis client close error", zap.Error(err))
	}

	// 关闭 MCP 服务
	mcpClientManager := s.resProvider.GetMCPClientManager()
	err = mcpClientManager.CloseAllMCPServers()
	if err != nil {
		log.Error("close mcp client error", zap.Error(err))
	}

	return s.impl.Shutdown(ctx)
}

func New(ctx context.Context, appConfig *global.AppConfig) Server {
	// 加载必要的资源，包括配置、日志、数据库连接等
	engine := gin.Default() // Default() 带了部分默认配置，要完全自定义使用 gin.New()

	// 初始化 DB
	db := config.NewMysqlDB(appConfig.MysqlConfig)

	// 初始化 Redis
	redisClient := config.NewRedisClient(appConfig.RedisConfig, ctx)

	mcpClientManager := mcp.NewMCPClientManager(ctx)

	// MCP 配置文件路径支持通过配置项 mcp_config_path 指定，留空使用默认 ./runtime/mcp_config.json
	err := mcpClientManager.Init(appConfig.MCPConfigPath)
	if err != nil {
		log.Error("mcpClientManager init error", zap.Error(err))
	}

	// 初始化资源提供者
	resProvider := NewResourceProvider(redisClient, db, mcpClientManager)

	// 初始化 jwt 工具
	utils.InitJwtSecret(appConfig.AuthConfig)

	// 初始化 captcha 验证码 store
	captcha.InitStore(redisClient)

	// 初始化 COS 客户端
	cosClient, err := utils.NewCOSClient(appConfig.CosConfig)
	if err != nil {
		log.Error("cos client init error", zap.Error(err))
		panic(err)
	}

	factory := agent.NewSimpleAgentFactory(resProvider)

	// 初始化知识库：确保个人库/博客库存在，并把历史数据迁入个人库
	if err := wikisvc.SeedKBs(db); err != nil {
		log.Error("初始化知识库失败", zap.Error(err))
	}

	// 初始化种子数据（旅游攻略工作流）
	if err := workflowservice.SeedTravelWorkflow(db); err != nil {
		log.Error("初始化旅游攻略工作流种子数据失败", zap.Error(err))
	}

	// 初始化运营 Agent 内置 Skills
	if err := toolops.SeedBuiltinSkills(db); err != nil {
		log.Error("初始化运营 Agent 内置 Skills 失败", zap.Error(err))
	}

	// 初始化可观测性（构建指标实现；enabled 热生效，external 端点 startup 决策）
	obs.Setup(appConfig.ObservabilityConfig)

	// 注册全局中间（局部中间件在具体的路由处注册）
	middleware.RegisterMiddleware(engine, db, redisClient, cosClient, factory)
	// 注册路由
	route.Register(engine, resProvider)

	// 启动指标采样协程（周期 Gather → 环形缓冲）
	obsStop := obs.StartSampler()

	// 启动第三方平台每日快照协程：每小时检查一次，缺当日快照则补（趋势图数据源）
	startPlatformStatSampler(db)

	// 启动技术热点采集调度协程：每 10 分钟 tick（到点采集/失败重试/过期清理）
	blogsvc.StartHotspotScheduler(db)

	// 端口在包级 serverPort 定义（确保先于 LoadConfig 的 flag.Parse 注册）
	flag.Parse()

	log.Info("server listening on port", zap.Int("port", *serverPort))

	// 创建一个HTTP服务器
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", *serverPort),
		Handler: engine,
	}

	return &server{
		impl:        srv,
		resProvider: resProvider,
		obsStop:     obsStop}
}

// startPlatformStatSampler 每小时检查一次第三方平台当日快照，缺失则采集。
// 单次采集含平台 API 请求，放在独立协程且失败静默（不影响主服务）。
func startPlatformStatSampler(db *gorm.DB) {
	go func() {
		time.Sleep(30 * time.Second) // 启动后稍等，避开启动高峰
		svc := blogsvc.NewService(db)
		for {
			func() {
				defer func() {
					if r := recover(); r != nil {
						log.Error("平台每日快照采集 panic", zap.Any("recover", r))
					}
				}()
				svc.EnsureDailyStats(context.Background())
				// 每日校验平台凭据，失效时后台显示提醒
				svc.VerifyAllSyncAccounts(context.Background())
			}()
			time.Sleep(time.Hour)
		}
	}()
}
