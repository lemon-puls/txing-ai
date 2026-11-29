/**
 * WebSocket 消息类型
 */
export const MessageType = {
  CHAT: 'chat',    // 聊天消息
  IMAGE: 'image',  // 生图消息
  STOP: 'stop',    // 停止生成
  ERROR: 'error'   // 错误消息
}

/**
 * 创建聊天消息
 * @param {string} content - 消息内容
 * @param {object} options - 可选参数
 * @returns {object} 符合后端要求的消息对象
 */
export function createChatMessage(content, options = {}) {
  const {
    model,
    enableWeb = false,
    context = 1,
    maxTokens,
    temperature,
    topP,
    topK,
    presencePenalty,
    frequencyPenalty,
    repetitionPenalty,
    workflowId,
    files,
    images,
    attachments
  } = options;

  const message = {
    type: "chat",
    content: content,
    model: model || "gpt-3.5-turbo", // 默认模型
    context: context,
    enableWeb: enableWeb
  };

  // 工作流集成
  if (workflowId) message.workflowId = workflowId;
  if (files && files.length > 0) message.files = files;

  // 多模态支持
  if (images && images.length > 0) message.images = images;
  if (attachments && attachments.length > 0) message.attachments = attachments;

  // 添加可选参数
  if (maxTokens !== undefined) message.max_tokens = maxTokens;
  if (temperature !== undefined) message.temperature = temperature;
  if (topP !== undefined) message.top_p = topP;
  if (topK !== undefined) message.top_k = topK;
  if (presencePenalty !== undefined) message.presence_penalty = presencePenalty;
  if (frequencyPenalty !== undefined) message.frequency_penalty = frequencyPenalty;
  if (repetitionPenalty !== undefined) message.repetition_penalty = repetitionPenalty;

  return message;
}

/**
 * 创建生图消息
 * @param {string} content - 提示词
 * @param {object} options - 可选参数
 * @returns {object} 符合后端要求的生图消息对象
 */
export function createImageMessage(content, options = {}) {
  const {model, imageRatio = '1:1', regenerate = false} = options;

  const message = {
    type: MessageType.IMAGE,
    content,
    model,
    imageRatio
  };

  // 仅 regenerate 为 true 时下发，后端据此不新增用户消息/不改会话名
  if (regenerate) message.regenerate = true;

  return message;
}

/**
 * 创建停止生成消息
 * @returns {object} 停止生成消息对象
 */
export function createStopMessage() {
  return {
    type: "stop"
  };
}

/**
 * 创建错误消息
 * @param {string} error - 错误信息
 * @returns {object} 消息对象
 */
export function createErrorMessage(error) {
  return {
    type: MessageType.ERROR,
    data: {
      error
    }
  }
}
