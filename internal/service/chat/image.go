package chat

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"time"
	"unicode/utf8"

	"txing-ai/internal/agent/workflow"
	"txing-ai/internal/agent/workflow/resolver"
	"txing-ai/internal/domain"
	"txing-ai/internal/dto"
	"txing-ai/internal/enum"
	"txing-ai/internal/global"
	"txing-ai/internal/global/logging/log"
	"txing-ai/internal/service/imagegen"
	"txing-ai/internal/utils"
	"txing-ai/internal/vo"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

const (
	// imagePromptMaxRunes 提示词最大长度（超出截断）
	imagePromptMaxRunes = 1000
	// imageGenAttempts 生图失败重试次数
	imageGenAttempts = 2
)

// 生图相关友好错误文案
const (
	imageStoppedMessage          = "已停止生成"
	imageGenerateFailedMessage   = "图片生成失败，请稍后重试"
	imageSaveFailedMessage       = "图片保存失败，请稍后重试"
	imageStorageNotConfiguredMsg = "对象存储未配置，暂时无法生成图片"
	imageModelNotConfiguredMsg   = "未配置可用的生图模型，请联系管理员"
	imageOptimizeUnavailableMsg  = "提示词优化暂不可用，请稍后重试"
	imageQuotaExceededFormat     = "您今日的生图次数已达上限（%d张），请明天再试"
)

// ValidateImageModel 校验模型存在且 capability=image（WS 生图消息前置校验）
func ValidateImageModel(db *gorm.DB, modelName string) error {
	modelName = strings.TrimSpace(modelName)
	if modelName == "" {
		return errors.New("请选择生图模型")
	}
	var model domain.Model
	if err := db.Where("name = ?", modelName).First(&model).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("模型「%s」不存在，请重新选择", modelName)
		}
		return err
	}
	if model.Capability != "image" {
		return fmt.Errorf("当前模型「%s」不支持生图，请切换生图模型", modelName)
	}
	return nil
}

// HandleImageChat 处理 AI 对话生图：额度检查 → 解析 provider → 生成 → 上传 COS → 发送结果。
// 生成任务复用 StreamSession，支持 stop 与 resume；失败/停止会回补额度。
func HandleImageChat(ctx *gin.Context, conn *utils.Connection, conversation *domain.Conversation, db *gorm.DB, msg *dto.WsMessageRequest) {
	prompt, ratio := resolveImagePrompt(conversation, msg)
	if prompt == "" {
		sendImageFailure(conn, conversation.Id, "请输入想要生成的画面描述")
		return
	}
	size := imagegen.SizeForRatio(ratio)

	// 对象存储未配置时无法保存/回显图片，直接失败（不占额度）
	cosClient := utils.GetCosClientFromContext[*utils.COSClient](ctx)
	if cosClient == nil {
		log.Error("image chat: cos client not configured")
		sendImageFailure(conn, conversation.Id, imageStorageNotConfiguredMsg)
		return
	}

	uid, exists := utils.GetUIDFromContextAllowEmpty(ctx)
	var role int8
	if exists {
		role = utils.GetRoleFromContext(ctx)
	}
	messageLimiter := utils.GetMessageLimiterFromContext[*utils.MessageLimiter](ctx)

	// 额度检查（普通用户 3 张/天，管理员不限）
	allowed, err := messageLimiter.CheckAndIncrement(ctx, uid, role, utils.BusinessTypeImage)
	if err != nil {
		log.Error("check image limit error", zap.Error(err))
		sendImageFailure(conn, conversation.Id, defaultErrRespMessage)
		return
	}
	if !allowed {
		sendImageFailure(conn, conversation.Id,
			fmt.Sprintf(imageQuotaExceededFormat, utils.BusinessUseLimits[utils.BusinessTypeImage]))
		return
	}
	refund := func() {
		if err := messageLimiter.Refund(ctx, uid, role, utils.BusinessTypeImage); err != nil {
			log.Error("refund image quota failed", zap.Error(err))
		}
	}

	// 解析生图模型对应的渠道；失败不扣额度。
	// 优先使用本次消息指定的模型（regenerate 不会更新 conversation.Model）
	modelName := strings.TrimSpace(msg.Model)
	if modelName == "" {
		modelName = conversation.Model
	}
	provider, err := imagegen.ResolveProviderForModel(ctx, db, modelName)
	if err != nil {
		refund()
		if errors.Is(err, imagegen.ErrModelNotConfigured) {
			sendImageFailure(conn, conversation.Id, imageModelNotConfiguredMsg)
		} else {
			log.Error("resolve image provider failed", zap.Error(err))
			sendImageFailure(conn, conversation.Id, imageGenerateFailedMessage)
		}
		return
	}

	producer := func(produceCtx context.Context, emit func(streamEvent) error) error {
		// 立即回 generating，前端展示占位卡
		if err := emit(streamEvent{ImageStatus: global.ImageStatusGenerating}); err != nil {
			return err
		}

		data, contentType, ext, genErr := imagegen.GenerateWithRetry(
			produceCtx, provider, prompt, size, imageGenAttempts)
		if genErr != nil {
			if produceCtx.Err() != nil || errors.Is(genErr, context.Canceled) {
				return emit(streamEvent{ImageStatus: global.ImageStatusFailed, Content: imageStoppedMessage})
			}
			log.Error("generate image failed", zap.Error(genErr))
			return emit(streamEvent{ImageStatus: global.ImageStatusFailed, Content: imageGenerateFailedMessage})
		}

		key := fmt.Sprintf("chat/images/%d/%d/%d-%06d.%s",
			conversation.UserID, conversation.Id, time.Now().UnixMilli(), rand.Intn(1000000), ext)
		if putErr := cosClient.PutObject(produceCtx, key, data, contentType); putErr != nil {
			if produceCtx.Err() != nil {
				return emit(streamEvent{ImageStatus: global.ImageStatusFailed, Content: imageStoppedMessage})
			}
			log.Error("upload generated image failed", zap.Error(putErr))
			return emit(streamEvent{ImageStatus: global.ImageStatusFailed, Content: imageSaveFailedMessage})
		}
		url, urlErr := cosClient.GenerateDownloadPresignedURL(key)
		if urlErr != nil {
			if produceCtx.Err() != nil {
				return emit(streamEvent{ImageStatus: global.ImageStatusFailed, Content: imageStoppedMessage})
			}
			log.Error("presign generated image failed", zap.Error(urlErr))
			return emit(streamEvent{ImageStatus: global.ImageStatusFailed, Content: imageSaveFailedMessage})
		}

		return emit(streamEvent{
			ImageStatus: global.ImageStatusCompleted,
			Images: []global.GeneratedImage{{
				Key:    key,
				URL:    url,
				Prompt: prompt,
				Ratio:  ratio,
				Size:   size,
				Model:  provider.Model,
			}},
		})
	}

	session := streamManager.StartWithProducer(db, conversation, true, producer)
	if err := session.Attach(conn); err != nil {
		log.Error("attach image stream consumer failed", zap.Error(err))
	}

	// 等待生成结束（连接断开不影响任务，可 resume 恢复）
	<-session.Done()

	_, _, images, _ := session.Snapshot()
	if len(images) == 0 {
		// 失败/停止：回补额度
		refund()
		return
	}
	conversation.SaveImageResponse(db, images)
}

// resolveImagePrompt 生图提示词与比例：
// regenerate=true 且未带内容时，回退到最近一条用户提示词/最近一张图片比例
func resolveImagePrompt(conversation *domain.Conversation, msg *dto.WsMessageRequest) (prompt, ratio string) {
	prompt = strings.TrimSpace(msg.Content)
	ratio = imagegen.NormalizeRatio(msg.ImageRatio)

	if !msg.Regenerate || conversation == nil {
		return prompt, ratio
	}
	ratioFromHistory := strings.TrimSpace(msg.ImageRatio) == ""
	ratioFound := false
	for i := len(conversation.FormattedMessage) - 1; i >= 0; i-- {
		m := conversation.FormattedMessage[i]
		if ratioFromHistory && !ratioFound && m.Role == global.Assistant && len(m.GeneratedImages) > 0 {
			if r := strings.TrimSpace(m.GeneratedImages[0].Ratio); r != "" {
				ratio = imagegen.NormalizeRatio(r)
				ratioFound = true
			}
		}
		if prompt == "" && m.Role == global.User && strings.TrimSpace(m.Content) != "" {
			prompt = strings.TrimSpace(m.Content)
		}
		if prompt != "" && (!ratioFromHistory || ratioFound) {
			break
		}
	}
	return prompt, ratio
}

// sendImageFailure 生图前置/异步失败时直接回终态失败消息
func sendImageFailure(conn *utils.Connection, convId int64, content string) {
	if err := conn.Send(dto.WsMessageResponse{
		ConversationId: convId,
		ImageStatus:    global.ImageStatusFailed,
		Content:        content,
		End:            true,
	}); err != nil {
		log.Error("send image failure message failed", zap.Error(err))
	}
}

// ImageQuota 返回今日生图额度与生图模型是否可用
func ImageQuota(ctx *gin.Context, db *gorm.DB) (*vo.ImageQuotaVO, error) {
	uid := utils.GetUIDFromContext(ctx)
	role := utils.GetRoleFromContext(ctx)
	limit := utils.BusinessUseLimits[utils.BusinessTypeImage]

	_, providerErr := imagegen.ResolveProvider(ctx, db)
	result := &vo.ImageQuotaVO{
		Limit:      limit,
		Configured: providerErr == nil,
	}
	if role == enum.UserTypeSuper {
		result.Unlimited = true
		result.Remaining = -1
		return result, nil
	}

	messageLimiter := utils.GetMessageLimiterFromContext[*utils.MessageLimiter](ctx)
	remaining, err := messageLimiter.GetRemainingCount(ctx, uid, role, utils.BusinessTypeImage)
	if err != nil {
		return nil, err
	}
	result.Remaining = int64(remaining)
	result.Used = int64(limit - remaining)
	if result.Used < 0 {
		result.Used = 0
	}
	return result, nil
}

// OptimizeImagePrompt 用默认文本模型把用户描述扩写为 80–160 字中文生图提示词。
// 提示词优化不占用生图额度；输入截断 1000 字
func OptimizeImagePrompt(ctx *gin.Context, db *gorm.DB, req *dto.ImageOptimizeReq) (string, error) {
	prompt := truncateImagePrompt(req.Prompt)
	if prompt == "" {
		return "", errors.New("请输入想要生成的画面描述")
	}

	modelName, err := defaultTextModelName(db)
	if err != nil {
		log.Error("resolve default text model failed", zap.Error(err))
		return "", errors.New(imageOptimizeUnavailableMsg)
	}
	// 预热校验模型映射，避免 ExecuteLLM 在解析失败时静默回退默认 OpenAI 配置
	if _, err := resolver.NewChannelModelResolver(db).Resolve(modelName); err != nil {
		log.Error("resolve model channel failed", zap.String("model", modelName), zap.Error(err))
		return "", errors.New(imageOptimizeUnavailableMsg)
	}

	system := `你是资深的 AI 绘图提示词工程师。请把用户的中文描述改写为一段适合文生图模型的中文提示词。
要求：
1. 80-160 个汉字，只输出提示词正文，不要引号、前缀、解释或 Markdown；
2. 补充主体、构图、镜头、光线、色彩、氛围与风格等可见细节，保留用户原意；
3. 如果给出画面比例，构图需匹配该比例；
4. 不出现真实人物姓名、品牌 logo，也不得包含政治、暴力、色情等违规内容。`

	var input strings.Builder
	if ratio := strings.TrimSpace(req.Ratio); ratio != "" {
		input.WriteString("画面比例：" + imagegen.NormalizeRatio(ratio) + "\n")
	}
	input.WriteString("用户描述：" + prompt)

	out, err := workflow.ExecuteLLM(ctx, &workflow.LLMExecConfig{
		NodeID:        "chat-image-optimize",
		NodeLabel:     "生图提示词优化",
		NodeType:      "llm",
		ModelResolver: resolver.NewChannelModelResolver(db),
		ModelName:     modelName,
		SystemPrompt:  system,
		MaxTokens:     512,
		Temperature:   0.7,
		Stream:        false,
	}, input.String(), nil)
	if err != nil {
		log.Error("optimize image prompt failed", zap.Error(err))
		return "", errors.New(imageOptimizeUnavailableMsg)
	}

	out = strings.TrimSpace(strings.Trim(strings.TrimSpace(out), "\"'“”‘’`"))
	if out == "" {
		return "", errors.New("提示词优化结果为空，请重试")
	}
	return out, nil
}

// defaultTextModelName 选择提示词优化用的文本模型：
// capability=text，default 优先、id 兜底，并跳过当前渠道映射不可用的模型
// （例如默认模型只配置了带 enableWeb 条件的映射，workflow resolver 无法命中）
func defaultTextModelName(db *gorm.DB) (string, error) {
	var models []domain.Model
	if err := db.Where("capability = ?", "text").
		Order("`default` DESC, id ASC").
		Find(&models).Error; err != nil {
		return "", err
	}
	if len(models) == 0 {
		return "", errors.New("没有可用的文本模型")
	}

	modelResolver := resolver.NewChannelModelResolver(db)
	for _, model := range models {
		if _, err := modelResolver.Resolve(model.Name); err == nil {
			return model.Name, nil
		}
	}
	return "", errors.New("没有渠道可用的文本模型")
}

// truncateImagePrompt 按 rune 截断提示词，避免截断多字节字符
func truncateImagePrompt(prompt string) string {
	prompt = strings.TrimSpace(prompt)
	if utf8.RuneCountInString(prompt) <= imagePromptMaxRunes {
		return prompt
	}
	return string([]rune(prompt)[:imagePromptMaxRunes])
}
