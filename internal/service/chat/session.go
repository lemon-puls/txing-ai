package chat

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	adaptercommon "txing-ai/internal/adapter/common"
	"txing-ai/internal/domain"
	"txing-ai/internal/dto"
	"txing-ai/internal/global"
	"txing-ai/internal/global/logging/log"
	"txing-ai/internal/utils"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// 续流相关常量
const (
	// MsgTypeResume 续流应答消息类型
	MsgTypeResume = "resume"

	// streamConsumerBuffer 单个消费者的增量缓冲大小
	streamConsumerBuffer = 512

	// sessionRetention 会话结束后的保留时长，期间仍可被 resume 查询到最终内容
	sessionRetention = 60 * time.Second

	// sessionCleanupInterval 清理协程的执行间隔
	sessionCleanupInterval = 30 * time.Second

	// endDeliveryTimeout 终态消息（End）下发的最长等待时间：
	// 正常情况下写协程即时消费、立即送达；仅当消费者写协程异常卡住时触发超时
	endDeliveryTimeout = 3 * time.Second
)

// chunkSender 流消息发送接口，便于测试解耦；*utils.Connection 天然满足
type chunkSender interface {
	Send(msg dto.WsMessageResponse) error
}

// StreamSession 一次会话的流式生成任务，与 WS 连接解耦：
// 客户端断开后生成继续，内容在服务端累积；新连接可通过 resume 恢复接收
type StreamSession struct {
	mu           sync.Mutex
	convId       int64
	db           *gorm.DB
	conversation *domain.Conversation
	buffer       *utils.ChatRespBuffer
	consumers    map[chunkSender]*streamConsumer
	done         chan struct{}
	cancel       context.CancelFunc
	err          error
	finished     bool
	finishedAt   time.Time
	// imageMode 生图任务：终态需要填充 imageStatus 并避免默认文本兜底
	imageMode bool
	doneOnce  sync.Once
}

// streamEvent 通用生产事件：文本增量走 Chunk，生图走 Images/ImageStatus，
// Content 用于一次性终态文本（例如生图失败/停止提示）
type streamEvent struct {
	Chunk       *global.Chunk
	Content     string
	Images      []global.GeneratedImage
	ImageStatus string
}

// streamProducer 通用生产函数：把增量交给 emit，返回终止错误
type streamProducer func(ctx context.Context, emit func(streamEvent) error) error

// streamConsumer 单个客户端的写入协程
type streamConsumer struct {
	conn chunkSender
	ch   chan partialChunk
	quit chan struct{}
}

// StreamManager 管理进行中的流式会话，支持客户端刷新后恢复
type StreamManager struct {
	mu       sync.Mutex
	sessions map[int64]*StreamSession
}

// 包级单例：所有 WS 连接共享，保证同一会话只能有一个进行中的流
var streamManager = &StreamManager{sessions: make(map[int64]*StreamSession)}

func init() {
	go func() {
		ticker := time.NewTicker(sessionCleanupInterval)
		for range ticker.C {
			streamManager.cleanup()
		}
	}()
}

// Start 启动（或替换）会话的流式生成任务。
// 若该会话已有进行中的流，会先取消旧流并摘除旧消费者（同一会话不允许并行生成；
// 新流将绑定同一连接，旧写协程必须先退出，避免并发写同一 WebSocket）。
// 流的生命周期不依赖 WS 连接：连接断开后生成继续，直到完成或被取消
func (m *StreamManager) Start(db *gorm.DB, conversation *domain.Conversation, config *adaptercommon.ChatConfig) *StreamSession {
	// 文本链路：把 LLM 流式回调包装成通用生产事件，行为与旧实现一致
	return m.StartWithProducer(db, conversation, false, func(ctx context.Context, emit func(streamEvent) error) error {
		return NewChatRequest(ctx, db, config, func(chunk *global.Chunk) error {
			return emit(streamEvent{Chunk: chunk})
		})
	})
}

// StartWithProducer 启动（或替换）会话的通用生成任务。
// imageMode=true 时终态会按生图语义补充 imageStatus（生图任务同样支持 resume 与 stop）
func (m *StreamManager) StartWithProducer(db *gorm.DB, conversation *domain.Conversation, imageMode bool, produce streamProducer) *StreamSession {
	// 取消并摘除旧会话
	m.cancelForReplace(conversation.Id)

	streamCtx, cancel := context.WithCancel(context.Background())
	s := &StreamSession{
		convId:       conversation.Id,
		db:           db,
		conversation: conversation,
		buffer:       utils.NewChatRespBuffer(),
		consumers:    make(map[chunkSender]*streamConsumer),
		done:         make(chan struct{}),
		cancel:       cancel,
		imageMode:    imageMode,
	}

	m.mu.Lock()
	m.sessions[conversation.Id] = s
	m.mu.Unlock()

	// 启动生产协程：调用生产函数，写入累积缓冲并广播增量
	go s.produce(streamCtx, produce)

	return s
}

// Get 获取会话的流（进行中或刚结束的）
func (m *StreamManager) Get(convId int64) *StreamSession {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.sessions[convId]
}

// Cancel 取消会话的流式生成（用户点击停止生成）。
// 只取消生成上下文、不摘除消费者：生产协程收尾时 finish 会把 End 消息
// 可靠下发给前端收尾（展示已生成的部分内容）；若这里提前摘除消费者，
// 前端流式消息将永远停留在"生成中"状态
func (m *StreamManager) Cancel(convId int64) {
	m.mu.Lock()
	s := m.sessions[convId]
	m.mu.Unlock()
	if s != nil {
		s.cancel()
	}
}

// cancelForReplace 供 Start 替换旧流时使用：取消旧流并摘除旧消费者。
// 与 Cancel 不同，替换场景下新流会立即绑定同一连接，旧写协程必须先行退出，
// 避免新旧两个写协程并发写同一 WebSocket
func (m *StreamManager) cancelForReplace(convId int64) {
	m.mu.Lock()
	s := m.sessions[convId]
	m.mu.Unlock()
	if s != nil {
		s.cancel()
		s.detachAll()
	}
}

// cleanup 清理超过保留期的已结束会话
func (m *StreamManager) cleanup() {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	for id, s := range m.sessions {
		s.mu.Lock()
		expired := s.finished && now.Sub(s.finishedAt) > sessionRetention
		s.mu.Unlock()
		if expired {
			delete(m.sessions, id)
		}
	}
}

// Done 返回流结束通知通道
func (s *StreamSession) Done() <-chan struct{} { return s.done }

// Err 返回流结束时的错误（无错误为 nil）
func (s *StreamSession) Err() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.err
}

// Finished 流是否已结束
func (s *StreamSession) Finished() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.finished
}

// Content 返回当前累积的完整内容（快照/保存用）
func (s *StreamSession) Content() (content, reasoningContent string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buffer.Content, s.buffer.ReasoningContent
}

// Snapshot 返回当前累积的完整状态（含生图结果与任务状态），供 resume/落库使用
func (s *StreamSession) Snapshot() (content, reasoningContent string, images []global.GeneratedImage, imageStatus string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	images = append([]global.GeneratedImage(nil), s.buffer.Images...)
	return s.buffer.Content, s.buffer.ReasoningContent, images, s.buffer.ImageStatus
}

// Attach 绑定一个客户端：先回放当前累积内容快照，再持续推送实时增量。
// 若流已结束，仅回放最终快照（active=false），不建立消费者；
// 若该连接已是消费者（重复 resume），直接返回，避免同一连接多个写协程并发写。
// 仅当已有累积内容或流已结束时才发送快照：全新空会话直接绑定消费者，
// 避免每条普通消息都向客户端发送 "resume" 应答干扰正常流式展示
func (s *StreamSession) Attach(conn chunkSender) error {
	s.mu.Lock()
	if _, ok := s.consumers[conn]; ok {
		s.mu.Unlock()
		return nil
	}
	content := s.buffer.Content
	reasoning := s.buffer.ReasoningContent
	images := append([]global.GeneratedImage(nil), s.buffer.Images...)
	imageStatus := s.buffer.ImageStatus
	finished := s.finished
	s.mu.Unlock()

	if content != "" || reasoning != "" || len(images) > 0 || imageStatus != "" || finished {
		// 先发送快照（保证 wire 顺序：快照 → 实时增量）
		if err := conn.Send(dto.WsMessageResponse{
			Type:             MsgTypeResume,
			Active:           !finished,
			Content:          content,
			ReasoningContent: reasoning,
			Images:           images,
			ImageStatus:      imageStatus,
			ConversationId:   s.convId,
		}); err != nil {
			return err
		}
	}

	if finished {
		return nil
	}

	c := &streamConsumer{
		conn: conn,
		ch:   make(chan partialChunk, streamConsumerBuffer),
		quit: make(chan struct{}),
	}
	s.mu.Lock()
	s.consumers[conn] = c
	s.mu.Unlock()

	go c.writeLoop(s)
	return nil
}

// Detach 摘除单个客户端（连接断开或写入失败时调用）
func (s *StreamSession) Detach(conn chunkSender) {
	s.mu.Lock()
	c, ok := s.consumers[conn]
	if ok {
		delete(s.consumers, conn)
	}
	s.mu.Unlock()
	if ok {
		close(c.quit)
	}
}

// detachAll 摘除所有客户端（会话被新消息替换或取消时调用）
func (s *StreamSession) detachAll() {
	s.mu.Lock()
	consumers := s.consumers
	s.consumers = make(map[chunkSender]*streamConsumer)
	s.mu.Unlock()
	for _, c := range consumers {
		close(c.quit)
	}
}

// produce 生产协程：执行通用生产函数，写入累积缓冲并广播增量
func (s *StreamSession) produce(ctx context.Context, produce streamProducer) {
	defer func() {
		if r := recover(); r != nil {
			log.Error("chat stream produce panic", zap.Any("err", r))
			s.finish(fmt.Errorf("chat stream panic: %v", r))
		}
	}()

	err := produce(ctx, func(ev streamEvent) error {
		s.mu.Lock()
		if ev.Chunk != nil {
			s.buffer.WriteChunk(ev.Chunk)
		}
		if ev.Content != "" {
			s.buffer.Write(ev.Content)
		}
		if ev.ImageStatus != "" || len(ev.Images) > 0 {
			s.buffer.WriteImages(ev.ImageStatus, ev.Images)
		}
		s.mu.Unlock()
		s.broadcast(partialChunk{
			Chunk:       ev.Chunk,
			Content:     ev.Content,
			Images:      ev.Images,
			ImageStatus: ev.ImageStatus,
		})
		return nil
	})

	s.finish(err)
}

// finish 流结束（正常/错误/取消）统一收尾
func (s *StreamSession) finish(err error) {
	s.doneOnce.Do(func() {
		s.mu.Lock()
		s.err = err
		s.finished = true
		s.finishedAt = time.Now()
		s.mu.Unlock()

		// 通知所有仍在线的消费者发送结束标志
		s.broadcast(partialChunk{End: true, Err: err})
		close(s.done)
	})
}

// broadcast 向所有消费者广播一个消息块（非阻塞，慢消费者不拖慢生产）
func (s *StreamSession) broadcast(p partialChunk) {
	s.mu.Lock()
	consumers := make([]*streamConsumer, 0, len(s.consumers))
	for _, c := range s.consumers {
		consumers = append(consumers, c)
	}
	s.mu.Unlock()

	for _, c := range consumers {
		select {
		case c.ch <- p:
		default:
			// 消费者积压过慢（大概率已断开且尚未摘除），跳过本次增量。
			// 断开的消费者会在写入失败后自行摘除，不阻塞流本身
			log.Warn("stream consumer backlog, drop chunk",
				zap.Int64("conversationId", s.convId))
		}
	}
}

// writeLoop 消费者写入协程：把消息块转发给客户端
func (c *streamConsumer) writeLoop(s *StreamSession) {
	defer func() {
		if r := recover(); r != nil {
			log.Error("stream consumer panic", zap.Any("err", r))
		}
		s.Detach(c.conn)
	}()

	for {
		select {
		case p := <-c.ch:
			if p.End {
				content, reasoning, images, imageStatus := s.Snapshot()
				resp := dto.WsMessageResponse{
					End:            true,
					ConversationId: s.convId,
					Images:         images,
					ImageStatus:    imageStatus,
				}
				if p.Err != nil && !errors.Is(p.Err, context.Canceled) {
					// 流中途出错：文本与生图分别给友好提示
					if s.imageMode {
						resp.Content = imageGenerateFailedMessage
						resp.Images = nil
						resp.ImageStatus = global.ImageStatusFailed
					} else {
						model := ""
						if s.conversation != nil {
							model = s.conversation.Model
						}
						resp.Content = friendlyChatErrorMessage(p.Err, model)
					}
				} else {
					// 空响应（正文、思考过程与图片均为空）回退默认提示，避免前端空气泡；
					// 用户停止生成时则提示"已停止生成"（前端以累积的已生成内容为准）
					if content == "" && reasoning == "" && len(images) == 0 {
						if p.Err != nil {
							resp.Content = imageStoppedMessage
						} else {
							resp.Content = defaultRespMessage
						}
					}
					// 生图任务没有显式终态（被停止/异常中断）时统一标记 failed
					if s.imageMode && resp.ImageStatus == global.ImageStatusGenerating {
						resp.ImageStatus = global.ImageStatusFailed
						if resp.Content == "" {
							resp.Content = imageStoppedMessage
						}
					}
				}
				// 生图失败文案保存在缓冲中：终态消息一并带上，满足 {end:true, imageStatus:failed, content}
				if s.imageMode && len(images) == 0 && resp.Content == "" {
					resp.Content = content
				}
				_ = c.conn.Send(resp)
				return
			}

			content := p.Content
			reasoning := ""
			if p.Chunk != nil {
				content = p.Chunk.Content
				reasoning = p.Chunk.ReasoningContent
			}
			if p.Chunk != nil || content != "" || p.ImageStatus != "" || len(p.Images) > 0 {
				// 发送前确认自己仍是该会话的消费者：
				// 会话被新消息替换（supersede）后，残留增量不应再发往连接
				s.mu.Lock()
				_, stillAttached := s.consumers[c.conn]
				s.mu.Unlock()
				if !stillAttached {
					return
				}

				if err := c.conn.Send(dto.WsMessageResponse{
					Content:          content,
					ReasoningContent: reasoning,
					Images:           p.Images,
					ImageStatus:      p.ImageStatus,
					End:              false,
					ConversationId:   s.convId,
				}); err != nil {
					// 客户端已断开，摘除消费者（流本身继续生成，供后续 resume）
					log.Error("failed to send message to client", zap.Error(err))
					return
				}
			}
		case <-c.quit:
			return
		}
	}
}
