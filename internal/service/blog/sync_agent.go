package blog

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"txing-ai/internal/domain"
	"txing-ai/internal/vo"
)

// ==================== 浏览器扩展接入（自动续期凭据） ====================
// 使用场景：后台部署在云端，作者在本地浏览器登录 CSDN/掘金。
// 扩展在本地读取 Cookie，用「接入令牌」把凭据推到云端，避免每次过期手动粘贴。
// 安全边界：令牌只允许调用写入凭据接口，可吊销；库中只存 SHA-256 摘要。

const agentTokenBytes = 32

func hashAgentToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// IssueAgentToken 生成接入令牌（明文只返回一次）
func (s *Service) IssueAgentToken(ctx context.Context, label string) (*vo.SyncAgentTokenVO, error) {
	raw := make([]byte, agentTokenBytes)
	if _, err := rand.Read(raw); err != nil {
		return nil, err
	}
	token := "bgsync_" + base64.RawURLEncoding.EncodeToString(raw)
	row := domain.BlogSyncAgentToken{
		TokenHash: hashAgentToken(token),
		Label:     truncateRunes(strings.TrimSpace(label), 60),
	}
	if err := s.db.WithContext(ctx).Create(&row).Error; err != nil {
		return nil, err
	}
	return &vo.SyncAgentTokenVO{ID: row.Id, Label: row.Label, Token: token, CreateTime: row.CreateTime}, nil
}

// ListAgentTokens 列出接入令牌（不含明文）
func (s *Service) ListAgentTokens(ctx context.Context) ([]vo.SyncAgentTokenVO, error) {
	var rows []domain.BlogSyncAgentToken
	if err := s.db.WithContext(ctx).Where("revoked = ?", false).Order("id DESC").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]vo.SyncAgentTokenVO, 0, len(rows))
	for _, r := range rows {
		out = append(out, vo.SyncAgentTokenVO{
			ID: r.Id, Label: r.Label, LastUsedAt: r.LastUsedAt, CreateTime: r.CreateTime,
		})
	}
	return out, nil
}

// RevokeAgentToken 吊销令牌
func (s *Service) RevokeAgentToken(ctx context.Context, id int64) error {
	return s.db.WithContext(ctx).Model(&domain.BlogSyncAgentToken{}).
		Where("id = ?", id).Update("revoked", true).Error
}

// AgentSyncCredential 扩展推送凭据：令牌校验 → 平台验证 → 加密落库（复用手动粘贴链路）
func (s *Service) AgentSyncCredential(ctx context.Context, token, platform, cookie string) (*vo.SyncPlatformVO, error) {
	token = strings.TrimSpace(token)
	cookie = strings.TrimSpace(cookie)
	if token == "" || cookie == "" {
		return nil, errors.New("缺少接入令牌或 Cookie")
	}
	var row domain.BlogSyncAgentToken
	err := s.db.WithContext(ctx).
		Where("token_hash = ? AND revoked = ?", hashAgentToken(token), false).
		First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errors.New("接入令牌无效或已吊销")
	}
	if err != nil {
		return nil, err
	}
	adapter, err := s.getPlatformAdapter(platform)
	if err != nil {
		return nil, err
	}
	out, err := s.saveSyncCredential(ctx, adapter, cookie)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	s.db.WithContext(ctx).Model(&domain.BlogSyncAgentToken{}).
		Where("id = ?", row.Id).Update("last_used_at", &now)
	// 记录该平台最近一次扩展自动同步时间
	s.db.WithContext(ctx).Model(&domain.BlogSyncAccount{}).
		Where("platform = ?", platform).Update("last_agent_sync_at", &now)
	return out, nil
}

// VerifyAllSyncAccounts 定时校验所有已连接平台的凭据（每天一次）：
// 成功刷新验证时间并清除错误；失败记录原因，后台据此提示「凭据已失效」。
func (s *Service) VerifyAllSyncAccounts(ctx context.Context) {
	var accounts []domain.BlogSyncAccount
	if err := s.db.WithContext(ctx).Where("enabled = ? AND credential <> ''", true).Find(&accounts).Error; err != nil {
		return
	}
	for _, acc := range accounts {
		if acc.LastVerifiedAt != nil && time.Since(*acc.LastVerifiedAt) < 24*time.Hour {
			continue
		}
		adapter, err := s.getPlatformAdapter(acc.Platform)
		if err != nil {
			continue
		}
		cred, err := decryptSyncCredential(acc.Credential)
		if err != nil {
			continue
		}
		now := time.Now()
		if _, err := adapter.VerifyCredential(ctx, cred); err != nil {
			s.db.WithContext(ctx).Model(&domain.BlogSyncAccount{}).
				Where("id = ?", acc.Id).
				Update("last_verify_error", truncateRunes(err.Error(), 500))
			continue
		}
		s.db.WithContext(ctx).Model(&domain.BlogSyncAccount{}).
			Where("id = ?", acc.Id).
			Updates(map[string]any{"last_verified_at": &now, "last_verify_error": ""})
	}
}
