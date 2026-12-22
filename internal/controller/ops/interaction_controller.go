package ops

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"txing-ai/internal/domain"
	"txing-ai/internal/dto"
	"txing-ai/internal/global/logging/log"
	toolops "txing-ai/internal/tool/ops"
	"txing-ai/internal/utils"
)

// RespondInteraction 响应统一交互：回答提问 / 确认或取消写操作
// @Summary 响应运营 Agent 统一交互
// @Description 处理 Agent 生成的统一提问或确认卡片：answer 回答提问；cancel 取消；confirm 由服务端校验风险策略后执行已注册写操作。
// @Description 写操作只有通过此接口并由用户确认后才会执行，模型无法绕过确认直接写库。
// @Tags 运营助手
// @Accept json
// @Produce json
// @Param id path int true "交互ID"
// @Param data body dto.OpsInteractionRespondReq true "响应内容"
// @Success 200 {object} utils.Response "成功"
// @Router /api/admin/ops/agent/interactions/{id}/respond [post]
func RespondInteraction(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		utils.ErrorWithMsg(ctx, "无效的交互 ID", err)
		return
	}
	var req dto.OpsInteractionRespondReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}

	db := utils.GetDBFromContext[*gorm.DB](ctx)
	cosClient := utils.GetCosClientFromContext[*utils.COSClient](ctx)
	userId := utils.GetUIDFromContext(ctx)
	deps := toolops.OpsToolDeps{DB: db, COS: cosClient, UserID: userId}

	payload, row, resolveErr := toolops.ResolveInteractionWithDeps(
		ctx, deps, id, userId, req.Decision, req.Values, req.ConfirmText, req.Answer)
	if row != nil && payload != nil {
		// 同步会话消息里的交互快照，保证刷新后回放状态与结果一致
		updateSessionInteractionSnapshot(db, row.SessionId, userId, payload)
	}
	if resolveErr != nil {
		// 写操作已获确认但执行失败：交互已标记 failed 且 result 写入，仍返回 200 数据让卡片展示失败详情
		if row != nil && row.Status == domain.OpsInteractionStatusFailed && payload != nil {
			utils.OkWithData(ctx, gin.H{
				"interaction": payload,
				"status":      row.Status,
				"error":       row.Error,
			})
			return
		}
		utils.ErrorWithMsg(ctx, resolveErr.Error(), resolveErr)
		return
	}
	utils.OkWithData(ctx, gin.H{
		"interaction": payload,
		"status":      row.Status,
	})
}

// updateSessionInteractionSnapshot 将最新交互状态写回会话消息（只更新匹配 id 的条目）
func updateSessionInteractionSnapshot(db *gorm.DB, sessionID, userId int64, payload *domain.OpsInteraction) {
	if db == nil || sessionID <= 0 || payload == nil || payload.Id <= 0 {
		return
	}
	session, err := domain.QueryOpsChatSessionById(db, sessionID)
	if err != nil || session.UserID != userId {
		return
	}
	updated := false
	for i := range session.FormattedMessages {
		items := session.FormattedMessages[i].Interactions
		for j := range items {
			if items[j].Id == payload.Id {
				items[j] = *payload
				session.FormattedMessages[i].Interactions = items
				updated = true
			}
		}
	}
	if !updated {
		return
	}
	if err := session.Save(db); err != nil {
		log.Warn("更新会话交互快照失败", zap.Int64("sessionId", sessionID), zap.Int64("interactionId", payload.Id), zap.Error(err))
	}
}
