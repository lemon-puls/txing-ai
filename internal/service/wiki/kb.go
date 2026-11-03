package wiki

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"gorm.io/gorm"

	"txing-ai/internal/domain"
	"txing-ai/internal/global"
)

// 知识库配置缺省值
const (
	defaultPersonalKBKey = "personal"
	defaultPublicKBKey   = "blog"
)

var kbKeyPattern = regexp.MustCompile(`^[a-z][a-z0-9-]{0,63}$`)

// DefaultKBKey 默认（个人）知识库 key
func DefaultKBKey() string {
	if cfg := global.LoadConfig().WikiConfig; cfg != nil && cfg.DefaultKBKey != "" {
		return cfg.DefaultKBKey
	}
	return defaultPersonalKBKey
}

// PublicKBKey 公开浏览的知识库 key
func PublicKBKey() string {
	if cfg := global.LoadConfig().WikiConfig; cfg != nil && cfg.PublicKBKey != "" {
		return cfg.PublicKBKey
	}
	return defaultPublicKBKey
}

// BlogKBKey 博客场景绑定的知识库 key
func BlogKBKey() string {
	if cfg := global.LoadConfig().BlogConfig; cfg != nil && cfg.WikiKBKey != "" {
		return cfg.WikiKBKey
	}
	return defaultPublicKBKey
}

// ResolveKBID 按 key 解析知识库 ID
func ResolveKBID(ctx context.Context, db *gorm.DB, key string) (int64, error) {
	var kb domain.WikiKB
	if err := db.WithContext(ctx).Where("kb_key = ?", key).First(&kb).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, fmt.Errorf("知识库不存在: %s", key)
		}
		return 0, err
	}
	return kb.Id, nil
}

// SeedKBs 启动时确保个人库与公开库存在，并把历史数据迁入个人库
func SeedKBs(db *gorm.DB) error {
	personalKey := DefaultKBKey()
	publicKey := PublicKBKey()
	if personalKey == publicKey {
		return fmt.Errorf("wiki.public_kb_key 不能与 wiki.default_kb_key 相同（会导致个人库公开）")
	}

	personal, err := ensureKB(db, personalKey, "个人知识库", domain.WikiKBVisibilityPrivate, domain.WikiKBScenarioPersonal)
	if err != nil {
		return err
	}
	if _, err := ensureKB(db, publicKey, "博客知识库", domain.WikiKBVisibilityPublic, domain.WikiKBScenarioBlog); err != nil {
		return err
	}

	// 历史数据（kb_id=0）统一归入个人库，保持原有私有状态
	tables := []string{"wiki_sources", "wiki_pages", "wiki_links", "wiki_kv", "wiki_qa_logs"}
	for _, table := range tables {
		if err := db.Table(table).Where("kb_id = 0").Update("kb_id", personal.Id).Error; err != nil {
			return err
		}
	}

	// 早期版本给 (kb_id, slug) 建过唯一索引，但草稿与已发布页允许同 slug 并存；
	// 这里清理该索引，避免确认发布时冲突。
	dropIndexIfExists(db, "wiki_pages", "uk_wiki_pages_kb_slug")
	// 清理历史重复编译产生的同 slug 草稿
	if err := dedupeDraftPages(db); err != nil {
		return err
	}
	return nil
}

// dropIndexIfExists 按 information_schema 判断后删除索引（MySQL 无 DROP INDEX IF EXISTS）
func dropIndexIfExists(db *gorm.DB, table, index string) {
	var count int64
	if err := db.Raw(
		"SELECT COUNT(*) FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = ? AND index_name = ?",
		table, index,
	).Scan(&count).Error; err != nil {
		return
	}
	if count > 0 {
		db.Exec("ALTER TABLE `" + table + "` DROP INDEX `" + index + "`")
	}
}

// dedupeDraftPages 清理同一知识库内同 slug 的重复草稿（保留最新 id，软删除其余）
func dedupeDraftPages(db *gorm.DB) error {
	return db.Exec(`
UPDATE wiki_pages p
JOIN (
  SELECT kb_id, slug, MAX(id) AS keep_id
  FROM wiki_pages
  WHERE status = 'draft' AND delete_time IS NULL
  GROUP BY kb_id, slug
  HAVING COUNT(*) > 1
) d ON p.kb_id = d.kb_id AND p.slug = d.slug
SET p.delete_time = NOW()
WHERE p.status = 'draft' AND p.delete_time IS NULL AND p.id <> d.keep_id
`).Error
}

func ensureKB(db *gorm.DB, key, name, visibility, scenario string) (*domain.WikiKB, error) {
	var kb domain.WikiKB
	err := db.Where("kb_key = ?", key).First(&kb).Error
	if err == nil {
		return &kb, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	kb = domain.WikiKB{Key: key, Name: name, Visibility: visibility, Scenario: scenario}
	if err := db.Create(&kb).Error; err != nil {
		// 并发创建时回读
		if e := db.Where("kb_key = ?", key).First(&kb).Error; e == nil {
			return &kb, nil
		}
		return nil, err
	}
	return &kb, nil
}

// --- 知识库管理（后台） ---

// ListKBs 列出全部知识库
func (s *Service) ListKBs(ctx context.Context) ([]domain.WikiKB, error) {
	var list []domain.WikiKB
	if err := s.db.WithContext(ctx).Order("id ASC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// ListPublicKBs 列出可公开浏览的知识库
func (s *Service) ListPublicKBs(ctx context.Context) ([]domain.WikiKB, error) {
	var list []domain.WikiKB
	if err := s.db.WithContext(ctx).
		Where("visibility = ?", domain.WikiKBVisibilityPublic).
		Order("id ASC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// GetKBByID 按 ID 获取知识库
func (s *Service) GetKBByID(ctx context.Context, id int64) (*domain.WikiKB, error) {
	var kb domain.WikiKB
	if err := s.db.WithContext(ctx).First(&kb, id).Error; err != nil {
		return nil, fmt.Errorf("知识库不存在")
	}
	return &kb, nil
}

// GetKBByKey 按 key 获取知识库
func (s *Service) GetKBByKey(ctx context.Context, key string) (*domain.WikiKB, error) {
	var kb domain.WikiKB
	if err := s.db.WithContext(ctx).Where("kb_key = ?", key).First(&kb).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("知识库不存在")
		}
		return nil, err
	}
	return &kb, nil
}

// CreateKB 新建知识库
func (s *Service) CreateKB(ctx context.Context, key, name, description, visibility, scenario string) (*domain.WikiKB, error) {
	key = strings.TrimSpace(key)
	name = strings.TrimSpace(name)
	if !kbKeyPattern.MatchString(key) {
		return nil, fmt.Errorf("知识库 key 只能包含小写字母、数字和连字符，且以字母开头")
	}
	if name == "" {
		return nil, fmt.Errorf("知识库名称不能为空")
	}
	if visibility != domain.WikiKBVisibilityPublic {
		visibility = domain.WikiKBVisibilityPrivate
	}
	if scenario == "" {
		scenario = domain.WikiKBScenarioCustom
	}
	kb := &domain.WikiKB{Key: key, Name: name, Description: description, Visibility: visibility, Scenario: scenario}
	if err := s.db.WithContext(ctx).Create(kb).Error; err != nil {
		return nil, err
	}
	return kb, nil
}

// UpdateKB 更新知识库展示信息与可见性
func (s *Service) UpdateKB(ctx context.Context, id int64, name, description, visibility string) (*domain.WikiKB, error) {
	var kb domain.WikiKB
	if err := s.db.WithContext(ctx).First(&kb, id).Error; err != nil {
		return nil, fmt.Errorf("知识库不存在")
	}
	if strings.TrimSpace(name) != "" {
		kb.Name = strings.TrimSpace(name)
	}
	kb.Description = description
	if visibility == domain.WikiKBVisibilityPublic {
		kb.Visibility = domain.WikiKBVisibilityPublic
	} else {
		kb.Visibility = domain.WikiKBVisibilityPrivate
	}
	if err := s.db.WithContext(ctx).Save(&kb).Error; err != nil {
		return nil, err
	}
	return &kb, nil
}
