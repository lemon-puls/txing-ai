package blog

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"txing-ai/internal/domain"
	"txing-ai/internal/vo"
)

// ==================== 多平台同步：平台无关抽象 ====================
// 设计目标：新增第三方平台 = 实现一个 PlatformAdapter + 在其文件 init() 注册，
// 编排层（SyncManager）、同步记录、前端接口全部零改动。
// 参考：掘金适配器的接口/参数来自开源实现逆向验证（androidZzT/juejin-mcp、k8scat/Articli），
// 避免自己重新猜测逆向。

// 平台推送模式
const (
	SyncModeDraft   = "draft"
	SyncModePublish = "publish"
)

// 平台能力缺失时返回；编排层据此降级（如无图床则保留原链接并给警告）
var ErrSyncUnsupported = errors.New("该平台不支持此能力")

// SyncPost 平台无关的待推送文章（图片/封面已转存为平台侧 URL）
type SyncPost struct {
	Title    string
	Markdown string
	CoverURL string
	Summary  string
	// 直接发布模式需要（掘金：分类 ID + 标签 ID；CSDN：分类/标签为自由文本）
	CategoryID string
	TagIDs     []string
	// TagNames 本站文章标签名（CSDN 等用名称而非 ID 的平台使用）
	TagNames []string
	// 平台侧已有标识：非空则走「更新」而非「新建」，保证重复推送不产生重复文章
	PlatformDraftID string
	PlatformPostID  string
}

// PushOptions 推送选项
type PushOptions struct {
	Mode string // draft / publish
}

// PushOutcome 推送结果（平台侧标识与链接）
type PushOutcome struct {
	DraftID string
	PostID  string
	URL     string
}

// PlatformAccount 凭据验证结果
type PlatformAccount struct {
	Name string
}

// PlatformCategory / PlatformTag 直接发布模式的分类与标签
type PlatformCategory struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type PlatformTag struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// PlatformTaxonomy 平台的分类/标签字典
type PlatformTaxonomy struct {
	Categories []PlatformCategory `json:"categories"`
	Tags       []PlatformTag      `json:"tags"`
}

// ==================== 反向导入（平台 → 本站） ====================
// 与推送一样与平台无关：适配器实现 PlatformImporter 即可被导入面板使用；
// 未实现的平台只在列表里不出现导入入口，不影响其它能力。

// PlatformArticle 平台侧文章条目（列表用）
type PlatformArticle struct {
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	Summary     string     `json:"summary"`
	URL         string     `json:"url"`
	CoverURL    string     `json:"coverUrl,omitempty"`
	PublishedAt *time.Time `json:"publishedAt,omitempty"`
	Views       int        `json:"views,omitempty"`
	Diggs       int        `json:"diggs,omitempty"`
	Comments    int        `json:"comments,omitempty"`
	Collects    int        `json:"collects,omitempty"`
}

// PlatformArticlePage 分页结果
type PlatformArticlePage struct {
	Items   []PlatformArticle `json:"items"`
	Cursor  string            `json:"cursor"`
	HasMore bool              `json:"hasMore"`
}

// PlatformArticleContent 平台文章正文（导入用）
type PlatformArticleContent struct {
	Title       string     `json:"title"`
	Markdown    string     `json:"markdown"`
	Summary     string     `json:"summary"`
	CoverURL    string     `json:"coverUrl,omitempty"`
	URL         string     `json:"url,omitempty"`
	PublishedAt *time.Time `json:"publishedAt,omitempty"`
}

// PlatformArticleMeta 已发布文章的发布元信息（重发时复用平台侧分类/标签）
type PlatformArticleMeta struct {
	DraftID    string
	CategoryID string
	TagIDs     []string
}

// PlatformDraftResolver 可选能力：查询平台文章关联的草稿与分类标签（已发布文章覆盖更新用）
type PlatformDraftResolver interface {
	ResolveArticleDraftID(ctx context.Context, cred, articleID string) (string, error)
	ResolveArticleMeta(ctx context.Context, cred, articleID string) (*PlatformArticleMeta, error)
}

// PlatformTaxonomyRequirer 可选能力：发布是否必须先选分类/标签
// （掘金接口强校验；CSDN 的分类/标签是自由文本，由文章标签自动推导）
type PlatformTaxonomyRequirer interface {
	RequiresTaxonomy() bool
}

// PlatformTagSearcher 可选能力：标签搜索（发布时选标签用）
type PlatformTagSearcher interface {
	SearchTags(ctx context.Context, cred, keyword string) ([]PlatformTag, error)
}

// PlatformImporter 可选能力：能列出并读取账号文章的平台实现它
type PlatformImporter interface {
	ListArticles(ctx context.Context, cred, cursor string, limit int) (*PlatformArticlePage, error)
	FetchArticle(ctx context.Context, cred, articleID string) (*PlatformArticleContent, error)
}

// PlatformAdapter 第三方平台适配器。实现必须并发安全（仅依赖传入参数与自身无状态）。
type PlatformAdapter interface {
	// Platform 平台标识（domain.SyncPlatformJuejin 等，落库与前端路由共用）
	Platform() string
	// VerifyCredential 校验凭据有效性，返回账号展示信息
	VerifyCredential(ctx context.Context, cred string) (*PlatformAccount, error)
	// Push 推送文章：opts.Mode=draft 创建/更新平台草稿；publish 在草稿基础上发布
	Push(ctx context.Context, cred string, post *SyncPost, opts PushOptions) (*PushOutcome, error)
	// UploadImage 把图片转存到平台图床，返回可直接访问的 URL（签名过期问题的解法）
	UploadImage(ctx context.Context, cred string, data []byte, filename string) (string, error)
	// Taxonomy 分类/标签字典（直接发布模式的下拉数据）；不支持返回 ErrSyncUnsupported
	Taxonomy(ctx context.Context, cred string) (*PlatformTaxonomy, error)
}

// platformAdapters 平台注册表：新平台在自己的文件里 init() 注册
var platformAdapters = map[string]PlatformAdapter{}

func registerPlatformAdapter(a PlatformAdapter) {
	platformAdapters[a.Platform()] = a
}

// getPlatformAdapter 取适配器；未注册的平台返回友好错误
func (s *Service) getPlatformAdapter(platform string) (PlatformAdapter, error) {
	a, ok := platformAdapters[platform]
	if !ok {
		return nil, errors.New("暂不支持的平台：" + platform)
	}
	return a, nil
}

// SyncPlatforms 列出全部支持的平台与凭据状态
func (s *Service) SyncPlatforms(ctx context.Context) []vo.SyncPlatformVO {
	accounts := map[string]domain.BlogSyncAccount{}
	var rows []domain.BlogSyncAccount
	if err := s.db.WithContext(ctx).Find(&rows).Error; err == nil {
		for _, row := range rows {
			accounts[row.Platform] = row
		}
	}
	out := make([]vo.SyncPlatformVO, 0, len(platformAdapters))
	for _, a := range platformAdapters {
		voItem := vo.SyncPlatformVO{Platform: a.Platform()}
		if acc, ok := accounts[a.Platform()]; ok && acc.Credential != "" {
			voItem.Enabled = acc.Enabled
			voItem.AccountName = acc.AccountName
			voItem.CredentialSaved = true
			voItem.LastVerifiedAt = acc.LastVerifiedAt
			voItem.LastVerifyError = acc.LastVerifyError
			voItem.LastAgentSyncAt = acc.LastAgentSyncAt
		}
		out = append(out, voItem)
	}
	// 平台顺序稳定：按标识排序
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j].Platform < out[j-1].Platform; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

// loadSyncCredential 取某平台解密后的凭据
func (s *Service) loadSyncCredential(ctx context.Context, platform string) (string, error) {
	var acc domain.BlogSyncAccount
	err := s.db.WithContext(ctx).Where("platform = ?", platform).First(&acc).Error
	if err != nil || acc.Credential == "" {
		return "", errors.New("还未配置该平台的凭据，请先到「同步平台」设置里粘贴并验证")
	}
	if !acc.Enabled {
		return "", errors.New("该平台同步已停用")
	}
	return decryptSyncCredential(acc.Credential)
}

// saveSyncCredential 验证并保存凭据（原文不落库、不回传）
func (s *Service) saveSyncCredential(ctx context.Context, adapter PlatformAdapter, cred string) (*vo.SyncPlatformVO, error) {
	accInfo, err := adapter.VerifyCredential(ctx, cred)
	if err != nil {
		return nil, err
	}
	encrypted, err := encryptSyncCredential(cred)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	var acc domain.BlogSyncAccount
	err = s.db.WithContext(ctx).Where("platform = ?", adapter.Platform()).First(&acc).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		acc = domain.BlogSyncAccount{Platform: adapter.Platform()}
	} else if err != nil {
		return nil, err
	}
	acc.Enabled = true
	acc.Credential = encrypted
	acc.AccountName = accInfo.Name
	acc.LastVerifiedAt = &now
	if err := s.db.WithContext(ctx).Save(&acc).Error; err != nil {
		return nil, err
	}
	return &vo.SyncPlatformVO{Platform: adapter.Platform(), Enabled: true, AccountName: acc.AccountName, CredentialSaved: true, LastVerifiedAt: &now}, nil
}

// deleteSyncCredential 移除某平台凭据（记录保留，便于重新配置后继续更新原草稿）
func (s *Service) deleteSyncCredential(ctx context.Context, platform string) error {
	return s.db.WithContext(ctx).Where("platform = ?", platform).Delete(&domain.BlogSyncAccount{}).Error
}

// SyncArticleStatus 某篇文章在全部平台的同步记录
func (s *Service) SyncArticleStatus(ctx context.Context, articleID int64) []vo.SyncRecordVO {
	var rows []domain.BlogSyncRecord
	if err := s.db.WithContext(ctx).Where("article_id = ?", articleID).Find(&rows).Error; err != nil {
		return []vo.SyncRecordVO{}
	}
	out := make([]vo.SyncRecordVO, 0, len(rows))
	for _, r := range rows {
		out = append(out, vo.SyncRecordVO{
			Platform: r.Platform, Status: r.Status,
			DraftId: r.PlatformDraftId, PostId: r.PlatformPostId,
			Url: r.PlatformURL, ErrorMsg: r.ErrorMsg, LastSyncedAt: r.LastSyncedAt,
		})
	}
	return out
}

// SyncTaxonomy 平台分类/标签字典（直接发布模式的下拉数据）
func (s *Service) SyncTaxonomy(ctx context.Context, platform string) (*PlatformTaxonomy, error) {
	adapter, err := s.getPlatformAdapter(platform)
	if err != nil {
		return nil, err
	}
	cred, err := s.loadSyncCredential(ctx, platform)
	if err != nil {
		return nil, err
	}
	return adapter.Taxonomy(ctx, cred)
}

// GetPlatformAdapter 导出适配器查询（控制器层用）
func (s *Service) GetPlatformAdapter(platform domain.SyncPlatform) (PlatformAdapter, error) {
	return s.getPlatformAdapter(platform.String())
}

// SaveSyncCredential 验证并保存凭据（原文不落库、不回传）
func (s *Service) SaveSyncCredential(ctx context.Context, adapter PlatformAdapter, cred string) (*vo.SyncPlatformVO, error) {
	return s.saveSyncCredential(ctx, adapter, cred)
}

// DeleteSyncCredential 移除某平台凭据
func (s *Service) DeleteSyncCredential(ctx context.Context, platform string) error {
	return s.deleteSyncCredential(ctx, platform)
}

// VerifySyncCredential 只验证不保存：cookie 为空时验证已保存的凭据
func (s *Service) VerifySyncCredential(ctx context.Context, adapter PlatformAdapter, cookie string) (*PlatformAccount, error) {
	cred := strings.TrimSpace(cookie)
	if cred == "" {
		var err error
		cred, err = s.loadSyncCredential(ctx, adapter.Platform())
		if err != nil {
			return nil, err
		}
	}
	return adapter.VerifyCredential(ctx, cred)
}

// SearchPlatformTags 平台标签搜索（发布选标签用）
func (s *Service) SearchPlatformTags(ctx context.Context, platform, keyword string) ([]PlatformTag, error) {
	adapter, err := s.getPlatformAdapter(platform)
	if err != nil {
		return nil, err
	}
	searcher, ok := adapter.(PlatformTagSearcher)
	if !ok {
		return nil, ErrSyncUnsupported
	}
	cred, err := s.loadSyncCredential(ctx, platform)
	if err != nil {
		return nil, err
	}
	return searcher.SearchTags(ctx, cred, keyword)
}
