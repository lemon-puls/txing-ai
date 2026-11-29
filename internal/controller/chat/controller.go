package chat

import (
	"errors"
	"strconv"
	"txing-ai/internal/domain"
	"txing-ai/internal/dto"
	"txing-ai/internal/global"
	"txing-ai/internal/global/logging/log"
	"txing-ai/internal/iface"
	obs "txing-ai/internal/observability"
	"txing-ai/internal/service/chat"
	"txing-ai/internal/service/conversation"
	presetservice "txing-ai/internal/service/preset"
	"txing-ai/internal/utils"
	"txing-ai/internal/utils/page"
	"txing-ai/internal/vo"

	"go.uber.org/zap"

	"github.com/jinzhu/copier"
	"github.com/samber/lo"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// @Summary 建立聊天 WebSocket 连接
// @Description 建立用于实时聊天的 WebSocket 连接，支持发送聊天消息和停止生成。连接建立后，客户端可以发送聊天消息和停止指令，服务器会以流式响应的方式返回 AI 回复
// @Tags 聊天会话
// @Accept json
// @Produce json
// @Param id query int true "会话ID"
// @Param token query string false "用户令牌"
// @Success 101 {string} string "Switching Protocols 切换到 WebSocket 协议"
// @Failure 400 {object} utils.Response "请求参数错误"
// @Failure 401 {object} utils.Response "未授权"
// @Failure 500 {object} utils.Response "服务器内部错误"
// @Router /api/chat/ws [get]
// @x-message-request {"type":"chat","content":"聊天内容","model":"模型标识","context":1,"enableWeb":false,"max_tokens":8192,"temperature":1.0,"top_p":0.7,"top_k":50,"presence_penalty":0.0,"frequency_penalty":0.0,"repetition_penalty":1.0}
// @x-message-image-request {"type":"image","content":"赛博朋克城市夜景","model":"doubao-seedream-5-0-flash-260915","imageRatio":"16:9","regenerate":false}
// @x-message-resume {"type":"resume"}
// @x-message-stop {"type":"stop"}
// @x-message-response {"conversationId":123,"content":"AI回复内容","reasoning_content":"思考过程","end":false}
// @x-message-image-response {"conversationId":123,"imageStatus":"generating","end":false}
// @x-message-image-completed {"conversationId":123,"images":[{"key":"chat/images/1/123/a.png","url":"https://...","prompt":"赛博朋克城市夜景","ratio":"16:9","size":"1536x864","model":"doubao-seedream-5-0-flash-260915"}],"imageStatus":"completed","end":true}
// @x-message-image-failed {"conversationId":123,"imageStatus":"failed","content":"图片生成失败，请稍后重试","end":true}
// @x-message-resume-response {"type":"resume","conversationId":123,"active":true,"content":"已生成内容快照","reasoning_content":"已生成思考过程"}
// @x-message-error {"type":"error","message":"错误信息"}
func Chat(c *gin.Context, resProvider iface.ResourceProvider) {
	var webSocket *utils.WebSocket
	if webSocket = utils.NewWebSocket(c); webSocket == nil {
		log.Error("NewWebSocket failed")
		return
	}

	// 从 URL 参数中获取会话 ID
	id := c.Query("id")
	if id == "" {
		id = "-1"
	}

	conversationId, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		log.Error("invalid conversation id")
		panic("invalid conversation id")
	}

	// 从 URL 参数中获取用户令牌
	var userId int64 = -1
	userId, _ = utils.GetUIDFromContextAllowEmpty(c)

	db := utils.GetDBFromContext[*gorm.DB](c)

	// 获取预设 id
	presetId := c.Query("presetId")

	// 获取到 conversation 实例
	conversation := conversation.ExtractConversation(db, conversationId, userId, presetId)
	if conversation == nil {
		log.Error("ExtractConversation failed")
		return
	}

	// 实例化 Connection
	buf := utils.NewConnection(webSocket, userId != -1, 10)
	// 观测：在线 WS 连接数（Handle 阻塞至断连，defer 覆盖 panic 路径防 gauge 泄漏）
	obs.WSConnect()
	defer obs.WSDisconnect()
	// 设置消息处理函数并且启动消息处理协程
	buf.Handle(func(msg *dto.WsMessageRequest) error {
		switch msg.Type {
		case global.MessageTypeChat:
			if msg.WorkflowID != nil {
				// 工作流执行模式
				go func() {
					defer func() {
						if err := recover(); err != nil {
							log.Error("workflow chat panic", zap.Any("err", err))
						}
					}()
					chat.HandleWorkflowChat(c, buf, conversation, db, msg, resProvider)
				}()
			} else {
				// 普通聊天模式
				if err := conversation.HandleMessage(msg, db); err == nil {
					go func() {
						defer func() {
							if err := recover(); err != nil {
								log.Error("chat panic", zap.Any("err", err))
							}
						}()
						content, reasoningContent := chat.HandleChat(c, buf, conversation, db)
						conversation.SaveResponse(db, content, reasoningContent)
					}()
				}
			}

		case global.MessageTypeImage:
			// AI 对话生图：先校验模型与会话消息，再异步生成（完成后保存 assistant 生图消息）
			if err := chat.ValidateImageModel(db, msg.Model); err != nil {
				_ = buf.Send(dto.WsMessageResponse{
					ConversationId: conversation.Id,
					ImageStatus:    global.ImageStatusFailed,
					Content:        err.Error(),
					End:            true,
				})
				return nil
			}
			// regenerate=true 时不新增用户消息、不改会话名，仅追加 assistant 结果
			if !msg.Regenerate {
				if err := conversation.HandleMessage(msg, db); err != nil {
					_ = buf.Send(dto.WsMessageResponse{
						ConversationId: conversation.Id,
						ImageStatus:    global.ImageStatusFailed,
						Content:        "消息内容为空",
						End:            true,
					})
					return nil
				}
			}
			go func() {
				defer func() {
					if err := recover(); err != nil {
						log.Error("image chat panic", zap.Any("err", err))
					}
				}()
				chat.HandleImageChat(c, buf, conversation, db, msg)
			}()

		case global.MessageTypeResume:
			// 恢复进行中的流式输出（客户端刷新页面重连后触发）；
			// 优先恢复工作流（应用调用）会话，否则回退普通聊天会话
			go func() {
				defer func() {
					if err := recover(); err != nil {
						log.Error("resume chat panic", zap.Any("err", err))
					}
				}()
				chat.HandleResumeOrWorkflow(buf, conversation)
			}()

		case global.MessageTypeStop:
			buf.Cancel()
			// 取消会话的流式生成（流已与连接解耦，需显式取消）
			chat.CancelStream(conversation.Id)
			chat.CancelWorkflowStream(conversation.Id)
		}
		return nil
	})
}

// @Summary 获取会话列表
// @Description 获取用户的会话列表
// @Tags 聊天
// @Accept json
// @Produce json
// @Param data body dto.ConversationListRequest true "请求参数"
// @Success 200 {object} utils.Response "成功"
// @Router /api/chat/conversation/list [post]
func GetConversationList(c *gin.Context) {
	// 获取当前用户ID
	userId := utils.GetUIDFromContext(c)

	// 解析分页参数
	var req dto.ConversationListRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorWithCode(c, global.CodeInvalidParams, err)
		return
	}

	// 设置默认分页大小
	if req.PageSize <= 0 {
		req.PageSize = 20
	}

	db := utils.GetDBFromContext[*gorm.DB](c)
	cosClient := utils.GetCosClientFromContext[*utils.COSClient](c)

	// 使用游标分页查询
	result, err := page.GetCursorPageByMySQL[domain.Conversation](
		db,
		req.CursorPageBaseRequest,
		func(db *gorm.DB) {
			db.Where("user_id = ?", userId)
		},
		func(t *domain.Conversation) interface{} {
			return &t.UpdateTime
		},
	)

	if err != nil {
		utils.ErrorWithCode(c, global.CodeServerInternalError, err)
		return
	}

	pageVO, err := page.ConvertCursorPageVO[domain.Conversation, vo.ConversationSimpleVO](result)
	if err != nil {
		log.Error("ConvertCursorPageVO failed", zap.Error(err))
		utils.ErrorWithCode(c, global.CodeServerInternalError, err)
		return
	}

	// 收集所有没有预设的会话用到的模型名称
	modelNames := lo.FilterMap(pageVO.Data, func(item vo.ConversationSimpleVO, _ int) (string, bool) {
		return item.Model, item.PresetId <= 0
	})
	modelNames = lo.Uniq(modelNames)

	// 批量查询模型信息
	var models []domain.Model
	if err := db.Where("name IN ?", modelNames).Find(&models).Error; err != nil {
		log.Error("query models failed", zap.Error(err))
		utils.ErrorWithCode(c, global.CodeServerInternalError, err)
		return
	}

	// 构建模型名称到头像的映射
	modelAvatarMap := lo.SliceToMap(models, func(model domain.Model) (string, string) {
		return model.Name, model.Avatar
	})

	// 更新会话的模型头像（只为没有预设的会话设置）
	pageVO.Data = lo.Map(pageVO.Data, func(item vo.ConversationSimpleVO, _ int) vo.ConversationSimpleVO {
		// 只有当没有预设ID时，才使用模型头像
		if item.PresetId <= 0 {
			if avatar, exists := modelAvatarMap[item.Model]; exists {
				item.Avatar, _ = cosClient.GenerateDownloadPresignedURL(avatar)
			}
		}
		return item
	})

	// 如果有 presetId, 则获取预设信息, 以预设 avatar 作为会话头像
	// 收集 有 presetId 的会话 id 集合
	presetIds := lo.FilterMap(pageVO.Data, func(chat vo.ConversationSimpleVO, _ int) (int64, bool) {
		return chat.PresetId, chat.PresetId > 0
	})

	// 批量查询预设信息
	if len(presetIds) > 0 {
		presets, err := presetservice.GetPresetsByIds(c, presetIds)
		if err != nil {
			log.Error("GetPresetsByIds failed", zap.Error(err))
			utils.ErrorWithCode(c, global.CodeServerInternalError, err)
			return
		}

		// 构建预设信息映射
		presetMap := lo.SliceToMap(presets, func(preset *domain.Preset) (int64, *domain.Preset) {
			return preset.Id, preset
		})

		// 为 presetId 对应的会话设置头像
		pageVO.Data = lo.Map(pageVO.Data, func(chat vo.ConversationSimpleVO, _ int) vo.ConversationSimpleVO {
			if preset, ok := presetMap[chat.PresetId]; ok {
				chat.Avatar = preset.Avatar
			}
			return chat
		})
	}

	utils.OkWithData(c, pageVO)
	return
}

// @Summary 获取会话详情
// @Description 获取指定会话的详细信息，包括基本信息和消息列表
// @Tags 聊天会话
// @Accept json
// @Produce json
// @Param id path int true "会话ID"
// @Success 200 {object} utils.Response{data=vo.ConversationDetailVO} "成功"
// @Failure 400 {object} utils.Response "请求参数错误"
// @Failure 401 {object} utils.Response "未授权"
// @Failure 404 {object} utils.Response "会话不存在"
// @Failure 500 {object} utils.Response "服务器内部错误"
// @Router /api/chat/conversations/{id} [get]
func GetConversationDetail(c *gin.Context) {
	// 获取当前用户ID
	userId := utils.GetUIDFromContext(c)
	//userId := int64(-1)
	// 获取会话ID
	id := c.Param("id")
	conversationId, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		utils.ErrorWithCode(c, global.CodeInvalidParams, err)
		return
	}

	db := utils.GetDBFromContext[*gorm.DB](c)
	cosClient := utils.GetCosClientFromContext[*utils.COSClient](c)

	entity, err := conversation.QueryConversationById(db, conversationId)
	if err != nil {
		utils.ErrorWithCode(c, global.CodeServerInternalError, err)
		return
	}

	if entity.UserID != userId {
		utils.ErrorWithCode(c, global.CodeNotPermission, err)
		return
	}

	// 字段复制
	result := &vo.ConversationDetailVO{}
	copier.Copy(result, entity)

	// 使用 lo 将  entity.FormattedMessage 转换为 vo.MessageVO 列表
	result.Messages = lo.Map(entity.FormattedMessage, func(item global.Message, _ int) vo.MessageVO {
		// 转换附件列表
		var attachments []vo.AttachmentVO
		for _, a := range item.Attachments {
			attachments = append(attachments, vo.AttachmentVO{
				FileName: a.FileName,
				FileURL:  a.FileURL,
				FileType: a.FileType,
				FileSize: a.FileSize,
			})
		}

		return vo.MessageVO{
			Role:             item.Role,
			Content:          item.Content,
			ReasoningContent: item.ReasoningContent,
			Name:             item.Name,
			WorkflowStatus:   item.WorkflowStatus,
			WorkflowError:    item.WorkflowError,
			Artifacts:        item.Artifacts,
			AppName:          item.AppName,
			Files:            item.Files,
			ExecutionLogs:    item.ExecutionLogs,
			Images:           item.Images,
			Attachments:      attachments,
			GeneratedImages:  presignGeneratedImages(cosClient, item.GeneratedImages),
		}
	})

	// 如果有 presetId，则获取预设信息
	if entity.PresetID != nil {
		preset, err := presetservice.GetPresetByID(db, cosClient, *entity.PresetID)
		if err != nil {
			log.Error("GetPresetByID failed", zap.Error(err))
			utils.ErrorWithCode(c, global.CodeServerInternalError, err)
			return
		}
		presetVO := vo.ToPresetVO(*preset)
		result.Preset = &presetVO
	}

	utils.OkWithData(c, result)
}

// @Summary 更新会话高级参数
// @Description 更新指定会话的模型参数（max_tokens、温度、采样参数等），不发送消息也可持久化，刷新页面后不丢失
// @Tags 聊天
// @Accept json
// @Produce json
// @Param id path int true "会话ID"
// @Param data body dto.UpdateConversationParamsReq true "要更新的参数（仅更新非空字段）"
// @Success 200 {object} utils.Response "成功"
// @Failure 400 {object} utils.Response "请求参数错误"
// @Failure 401 {object} utils.Response "未授权"
// @Failure 403 {object} utils.Response "无权限"
// @Router /api/chat/conversations/{id}/params [put]
func UpdateConversationParams(c *gin.Context) {
	userId := utils.GetUIDFromContext(c)

	conversationId, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorWithCode(c, global.CodeInvalidParams, err)
		return
	}

	var req dto.UpdateConversationParamsReq
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorWithCode(c, global.CodeInvalidParams, err)
		return
	}

	db := utils.GetDBFromContext[*gorm.DB](c)

	// 查询会话并校验归属
	var entity domain.Conversation
	if err := db.First(&entity, conversationId).Error; err != nil {
		log.Error("query conversation failed", zap.Error(err))
		utils.ErrorWithCode(c, global.CodeNotPermission, errors.New("conversation not found"))
		return
	}
	if entity.UserID != userId {
		utils.ErrorWithCode(c, global.CodeNotPermission, errors.New("no permission"))
		return
	}

	// 仅更新非空字段（GORM 列名与字段名蛇形对应）
	updates := map[string]interface{}{}
	if req.MaxTokens != nil {
		updates["max_tokens"] = *req.MaxTokens
	}
	if req.Temperature != nil {
		updates["temperature"] = *req.Temperature
	}
	if req.TopP != nil {
		updates["top_p"] = *req.TopP
	}
	if req.TopK != nil {
		updates["top_k"] = *req.TopK
	}
	if req.PresencePenalty != nil {
		updates["presence_penalty"] = *req.PresencePenalty
	}
	if req.FrequencyPenalty != nil {
		updates["frequency_penalty"] = *req.FrequencyPenalty
	}
	if req.RepetitionPenalty != nil {
		updates["repetition_penalty"] = *req.RepetitionPenalty
	}
	if req.EnableWeb != nil {
		updates["enable_web"] = *req.EnableWeb
	}

	if len(updates) == 0 {
		utils.Ok(c)
		return
	}

	if err := db.Model(&entity).Updates(updates).Error; err != nil {
		log.Error("update conversation params failed", zap.Error(err))
		utils.ErrorWithCode(c, global.CodeServerInternalError, err)
		return
	}

	utils.Ok(c)
}

// @Summary 批量删除会话
// @Description 批量删除指定的会话
// @Tags 聊天会话
// @Accept json
// @Produce json
// @Param data body dto.BatchDeleteRequest true "会话ID列表"
// @Success 200 {object} utils.Response "成功"
// @Failure 400 {object} utils.Response "请求参数错误"
// @Failure 401 {object} utils.Response "未授权"
// @Failure 500 {object} utils.Response "服务器内部错误"
// @Router /api/chat/conversations/deletebatch [post]
func BatchDeleteConversations(c *gin.Context) {
	// 获取当前用户ID
	userId := utils.GetUIDFromContext(c)

	// 解析请求参数
	var req dto.BatchDeleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorWithCode(c, global.CodeInvalidParams, err)
		return
	}

	if len(req.Ids) == 0 {
		utils.ErrorWithCode(c, global.CodeInvalidParams, nil)
		return
	}

	db := utils.GetDBFromContext[*gorm.DB](c)

	// 删除会话
	if err := db.Where("id IN ? AND user_id = ?", req.Ids, userId).Delete(&domain.Conversation{}).Error; err != nil {
		utils.ErrorWithCode(c, global.CodeServerInternalError, err)
		return
	}

	utils.Ok(c)
}
