# TxingAiApi.DtoOpsChatStreamReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**content** | **String** | 本次用户输入；continueInteractionId&gt;0 时可为空 | [optional] 
**context** | [**DtoOpsChatContext**](DtoOpsChatContext.md) | 页面上下文（可选），由前端各管理页注入 | [optional] 
**continueInteractionId** | **Number** | 统一交互完成后自动继续 Agent 执行（不追加用户消息，基于最新交互结果继续任务） | [optional] 
**sessionId** | **Number** | 会话ID，0 表示新建会话 | [optional] 


