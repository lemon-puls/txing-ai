package utils

import (
	"time"
	"txing-ai/internal/global"
)

// 聊天响应消息缓冲区：用于存储大模型的输出（单条消息），每次回答都创建新的
type ChatRespBuffer struct {
	// 消息内容
	Content string `json:"content"`
	// 思考过程消息
	ReasoningContent string `json:"reasoning_content"`
	// 最后的消息块
	Last string `json:"last"`
	// 消息块数
	Count int `json:"count"`
	// 生图结果（image 类型会话）
	Images []global.GeneratedImage `json:"images,omitempty"`
	// 生图任务状态 generating/completed/failed
	ImageStatus string `json:"image_status,omitempty"`
	// 消息开始时间
	StartTime *time.Time `json:"-"`
}

func NewChatRespBuffer() *ChatRespBuffer {
	now := time.Now()
	return &ChatRespBuffer{
		StartTime: &now,
	}
}

func (b *ChatRespBuffer) WriteChunk(chunk *global.Chunk) (content, reasoningContent string) {
	if chunk == nil {
		return
	}

	if chunk.Content != "" {
		b.Write(chunk.Content)
		content = chunk.Content
	}
	if chunk.ReasoningContent != "" {
		b.WriteReasoningContent(chunk.ReasoningContent)
		reasoningContent = chunk.ReasoningContent
	}

	return content, reasoningContent
}

// 写入消息
func (b *ChatRespBuffer) Write(content string) {
	b.Last = content
	b.Count++
	b.Content += content
}

// 写入思考过程消息
func (b *ChatRespBuffer) WriteReasoningContent(reasoningContent string) {
	b.ReasoningContent += reasoningContent
}

// WriteImages 写入生图结果与任务状态（图片覆盖而非追加，一次任务只产出一组结果）
func (b *ChatRespBuffer) WriteImages(status string, images []global.GeneratedImage) {
	if status != "" {
		b.ImageStatus = status
	}
	if len(images) > 0 {
		b.Images = append([]global.GeneratedImage(nil), images...)
	}
}

// IsEmpty 是否没有任何可展示内容（图片也算内容，避免成功生图被替换成默认错误文案）
func (b *ChatRespBuffer) IsEmpty() bool {
	return len(b.Content) == 0 && len(b.ReasoningContent) == 0 && len(b.Images) == 0
}

// 获取消息 （如果消息为空，则返回默认消息）
func (b *ChatRespBuffer) GetOrDefault(defaultMessage string) (content, reasoningContent string) {
	if b.IsEmpty() {
		return defaultMessage, ""
	}
	return b.Content, b.ReasoningContent
}
