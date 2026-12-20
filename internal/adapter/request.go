package adapter

import (
	"context"
	"errors"
	"time"

	adaptercommon "txing-ai/internal/adapter/common"
	"txing-ai/internal/global"
	"txing-ai/internal/global/logging/log"
	"txing-ai/internal/iface"

	"go.uber.org/zap"
)

// NewChatRequest 发起一次聊天请求，并在允许的条件下按渠道配置的 retry 次数重试。
//
// 重试策略：只有在上一次尝试**尚未向客户端输出任何内容**时才重试，避免流式内容重复；
// 一旦已经输出过增量（Content/ReasoningContent/Tool*），失败会直接返回。
// 按用户的消息限流由上层 MessageLimiter 负责，本层只负责渠道级重试。
func NewChatRequest(ctx context.Context, channelConfig iface.ChannelConfig, chatConfig *adaptercommon.ChatConfig, hook global.Hook) error {
	attempts := 1
	if channelConfig != nil && channelConfig.GetRetry() > 0 {
		attempts += channelConfig.GetRetry()
	}

	emitted := false
	wrappedHook := func(chunk *global.Chunk) error {
		if chunk != nil && hasChunkOutput(chunk) {
			emitted = true
		}
		if hook == nil {
			return nil
		}
		return hook(chunk)
	}

	var lastErr error
	for attempt := 0; attempt < attempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		err := createChatRequest(ctx, channelConfig, chatConfig, wrappedHook)
		if err == nil {
			return nil
		}
		lastErr = err

		// 已输出内容、上下文取消或已到最大尝试次数：不再重试
		if emitted || errors.Is(err, context.Canceled) || attempt == attempts-1 {
			return err
		}
		log.Warn("chat request failed, retrying",
			zap.Int("attempt", attempt+1),
			zap.Int("maxAttempts", attempts),
			zap.Error(err))

		// 简单退避：200ms 起线性递增，且可被 context 取消打断
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Duration(attempt+1) * 200 * time.Millisecond):
		}
	}
	return lastErr
}

// hasChunkOutput 判断 chunk 是否包含对用户可见/已产生的输出
func hasChunkOutput(chunk *global.Chunk) bool {
	return chunk.Content != "" || chunk.ReasoningContent != "" ||
		chunk.ToolCallId != "" || chunk.ToolName != "" ||
		chunk.ToolParams != "" || chunk.ToolResult != "" ||
		chunk.ShowMsg != "" || chunk.NodeId != "" || chunk.NodeStatus != ""
}
