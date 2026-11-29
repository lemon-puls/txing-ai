package chat

import (
	"strings"

	"txing-ai/internal/dto"
	"txing-ai/internal/global"
	"txing-ai/internal/global/logging/log"
	"txing-ai/internal/service/chat"
	"txing-ai/internal/utils"
	"txing-ai/internal/vo"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// @Summary 获取今日生图额度
// @Description 返回普通用户今日已用/剩余生图张数与生图模型是否已配置；管理员 unlimited=true
// @Tags 聊天生图
// @Accept json
// @Produce json
// @Success 200 {object} utils.Response{data=vo.ImageQuotaVO} "成功"
// @Failure 401 {object} utils.Response "未授权"
// @Failure 500 {object} utils.Response "服务器内部错误"
// @Router /api/chat/image/quota [get]
func GetImageQuota(c *gin.Context) {
	db := utils.GetDBFromContext[*gorm.DB](c)
	result, err := chat.ImageQuota(c, db)
	if err != nil {
		log.Error("get image quota failed", zap.Error(err))
		utils.ErrorWithMsg(c, "获取生图额度失败，请稍后重试", err)
		return
	}
	utils.OkWithData(c, result)
}

// @Summary 优化生图提示词
// @Description 用默认文本模型把用户描述扩写为 80-160 字中文生图提示词（不占用生图额度）
// @Tags 聊天生图
// @Accept json
// @Produce json
// @Param data body dto.ImageOptimizeReq true "提示词与比例"
// @Success 200 {object} utils.Response{data=vo.ImageOptimizeVO} "成功"
// @Failure 400 {object} utils.Response "请求参数错误"
// @Failure 401 {object} utils.Response "未授权"
// @Failure 500 {object} utils.Response "服务器内部错误"
// @Router /api/chat/image/optimize [post]
func OptimizeImagePrompt(c *gin.Context) {
	var req dto.ImageOptimizeReq
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.Prompt) == "" {
		utils.ErrorWithCode(c, global.CodeInvalidParams, err)
		return
	}

	db := utils.GetDBFromContext[*gorm.DB](c)
	prompt, err := chat.OptimizeImagePrompt(c, db, &req)
	if err != nil {
		log.Error("optimize image prompt failed", zap.Error(err))
		utils.ErrorWithMsg(c, err.Error(), err)
		return
	}
	utils.OkWithData(c, vo.ImageOptimizeVO{Prompt: prompt})
}

// presignGeneratedImages 按 COS Key 现签生图 URL（落库只存 Key，读取时回显）
func presignGeneratedImages(cosClient *utils.COSClient, images []global.GeneratedImage) []global.GeneratedImage {
	if len(images) == 0 {
		return nil
	}
	result := make([]global.GeneratedImage, 0, len(images))
	for _, img := range images {
		out := img
		out.URL = ""
		if img.Key != "" && cosClient != nil {
			if url, err := cosClient.GenerateDownloadPresignedURL(img.Key); err == nil {
				out.URL = url
			} else {
				log.Warn("presign generated image failed", zap.String("key", img.Key), zap.Error(err))
			}
		}
		result = append(result, out)
	}
	return result
}
