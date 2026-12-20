# TxingAiApi.VoMessageVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**appName** | **String** | 应用名称 | [optional] 
**artifacts** | **String** | 产物 JSON | [optional] 
**attachments** | [**[VoAttachmentVO]**](VoAttachmentVO.md) | 文件附件列表 | [optional] 
**content** | **String** | 消息内容 | [optional] 
**executionLogs** | **String** | 节点执行日志 JSON | [optional] 
**files** | **[String]** | 用户上传的文件名列表 | [optional] 
**generatedImages** | [**[GlobalGeneratedImage]**](GlobalGeneratedImage.md) | 生图相关字段（assistant 消息；读取时按 Key 现签 URL） | [optional] 
**images** | **[String]** | 多模态相关字段 | [optional] 
**name** | **String** | 消息名称 | [optional] 
**reasoningContent** | **String** | 思考过程内容 | [optional] 
**role** | **String** | 消息角色 | [optional] 
**workflowError** | **String** | 执行失败详情（原始错误，前端\&quot;查看详情\&quot;用） | [optional] 
**workflowStatus** | **String** | 工作流相关字段 | [optional] 


