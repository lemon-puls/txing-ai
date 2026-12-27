package config

import (
	"fmt"
	"time"
	model "txing-ai/internal/domain"
	"txing-ai/internal/global"
	"txing-ai/internal/global/logging"
	"txing-ai/internal/global/logging/log"

	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

// 分页
func Paginate(page int, pageSize int) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		if page == 0 {
			page = 1
		}

		switch {
		case pageSize > 100:
			pageSize = 100
		case pageSize <= 0:
			pageSize = 10
		}

		offset := (page - 1) * pageSize
		return db.Offset(offset).Limit(pageSize)
	}
}

func NewMysqlDB(conf *global.MysqlConfig) *gorm.DB {

	username := conf.Username
	password := conf.Password
	host := conf.Host
	port := conf.Port
	database := conf.Database
	maxIdleConns := conf.MaxIdleConns
	maxOpenConns := conf.MaxOpenConns
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		username,
		password,
		host,
		port,
		database,
	)
	// gorm 日志配置
	newLogger := logging.NewGormLogger(zap.L())

	// 打开数据库连接
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: newLogger,
		NamingStrategy: schema.NamingStrategy{
			TablePrefix:   "",
			SingularTable: true, // 使用单数
		},
	})

	if err != nil {
		log.Error("mysql connect failed, panic", zap.Error(err))
		panic(err)
	}
	// 连接池
	sqlDB, err := db.DB()
	if err != nil {
		log.Error("get sqlDB failed, panic", zap.Error(err))
		panic(err)
	}
	sqlDB.SetMaxIdleConns(maxIdleConns) // 设置连接池中空闲连接的最大数量
	sqlDB.SetMaxOpenConns(maxOpenConns) //设置打开数据库连接的最大数量
	sqlDB.SetConnMaxLifetime(time.Hour) //设置了连接可复用的最大时间

	//数据库迁移
	db.AutoMigrate(&model.User{})
	// 第三方 OAuth 账号绑定（github / google / gitee ...）
	db.AutoMigrate(&model.UserOAuthAccount{})
	db.AutoMigrate(&model.Model{})
	db.AutoMigrate(&model.Channel{})
	db.AutoMigrate(&model.Preset{})
	db.AutoMigrate(&model.Conversation{})
	db.AutoMigrate(&model.Website{})
	db.AutoMigrate(&model.AgentFlow{})
	db.AutoMigrate(&model.AgentFlowVersion{})
	db.AutoMigrate(&model.WorkflowExecution{})
	// 运营助手审计日志
	db.AutoMigrate(&model.OpsAgentLog{})
	// 运营助手会话（聊天记录持久化）
	db.AutoMigrate(&model.OpsChatSession{})
	// 运营 Agent：统一交互（提问/确认）、Run 检查点与 Skills
	if err := db.AutoMigrate(&model.OpsAgentInteraction{}, &model.OpsAgentRun{}, &model.OpsAgentSkill{}); err != nil {
		log.Error("运营 Agent 数据表迁移失败", zap.Error(err))
	}

	// 站点级配置（客户端功能开关等）
	if err := db.AutoMigrate(&model.SiteSetting{}); err != nil {
		log.Error("站点配置数据表迁移失败", zap.Error(err))
	}

	// 关于我页面
	db.AutoMigrate(&model.AboutMeHero{})
	db.AutoMigrate(&model.AboutMeFloatingIcon{})
	db.AutoMigrate(&model.AboutMeReason{})
	db.AutoMigrate(&model.AboutMeSkill{})
	db.AutoMigrate(&model.AboutMeProject{})
	db.AutoMigrate(&model.AboutMeTimeline{})
	db.AutoMigrate(&model.AboutMeContact{})
	if err := db.AutoMigrate(&model.AboutMeFilm{}); err != nil {
		log.Error("关于我影片数据表迁移失败", zap.Error(err))
	}

	// LLM Wiki 知识库（wiki_pages 的 FULLTEXT ngram 索引需手写迁移：sql/wiki_fulltext.sql）
	db.AutoMigrate(&model.WikiKB{})
	db.AutoMigrate(&model.WikiSource{})
	db.AutoMigrate(&model.WikiPage{})
	db.AutoMigrate(&model.WikiLink{})
	db.AutoMigrate(&model.WikiKV{})
	db.AutoMigrate(&model.WikiQALog{})

	// 博客（blog_articles 的 FULLTEXT ngram 索引需手写迁移：sql/blog_fulltext.sql）
	db.AutoMigrate(&model.BlogArticle{})
	db.AutoMigrate(&model.BlogSeries{})
	db.AutoMigrate(&model.BlogTag{})
	db.AutoMigrate(&model.BlogArticleTag{})
	db.AutoMigrate(&model.BlogArticleVersion{})
	db.AutoMigrate(&model.BlogView{})
	db.AutoMigrate(&model.BlogLink{})
	db.AutoMigrate(&model.BlogQALog{})
	db.AutoMigrate(&model.BlogAIImage{})
	db.AutoMigrate(&model.BlogTheme{})
	// 多平台同步：平台凭据（掘金 Cookie，加密落库）+ 每篇文章的同步记录
	db.AutoMigrate(&model.BlogSyncAccount{})
	db.AutoMigrate(&model.BlogSyncRecord{})
	db.AutoMigrate(&model.BlogImportRecord{})
	db.AutoMigrate(&model.BlogSyncAgentToken{})
	db.AutoMigrate(&model.BlogPlatformArticle{})
	db.AutoMigrate(&model.BlogPlatformStatDaily{})
	// 技术热点：设置（单行）/ 运行记录（run_date 唯一）/ 热点条目（url_hash 唯一）
	db.AutoMigrate(&model.BlogHotspotSettings{})
	db.AutoMigrate(&model.BlogHotspotRun{})
	db.AutoMigrate(&model.BlogHotspotItem{})

	// 设置 GORM 的 JSON 序列化器
	db.Config.PrepareStmt = true
	db.Config.DisableForeignKeyConstraintWhenMigrating = true

	return db
}
