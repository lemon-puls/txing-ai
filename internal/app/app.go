package app

import (
	"context"
	"flag"
	"fmt"
	"go.uber.org/zap"
	"net/http"
	agent "txing-ai/internal/agent/agent"
	"txing-ai/internal/global"
	"txing-ai/internal/global/config"
	"txing-ai/internal/global/logging/log"
	"txing-ai/internal/iface"
	"txing-ai/internal/middleware"
	obs "txing-ai/internal/observability"
	"txing-ai/internal/route"
	"txing-ai/internal/tool/mcp"
	"txing-ai/internal/utils"
	"txing-ai/internal/utils/captcha"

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
		// TODO 加 recover 处理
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

	// TODO 支持配置路径 暂时先用默认路径
	err := mcpClientManager.Init("")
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

	// 初始化可观测性（构建指标实现；enabled 热生效，external 端点 startup 决策）
	obs.Setup(appConfig.ObservabilityConfig)

	// 注册全局中间（局部中间件在具体的路由处注册）
	middleware.RegisterMiddleware(engine, db, redisClient, cosClient, factory)
	// 注册路由
	route.Register(engine, resProvider)

	// 启动指标采样协程（周期 Gather → 环形缓冲）
	obsStop := obs.StartSampler()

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
