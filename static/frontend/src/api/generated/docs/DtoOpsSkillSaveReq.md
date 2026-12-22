# TxingAiApi.DtoOpsSkillSaveReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**description** | **String** | 技能描述（&lt;&#x3D;512 字） | [optional] 
**enabled** | **Boolean** | 是否启用；创建时不传默认启用，编辑时不传保持原值 | [optional] 
**instructions** | **String** | 可复用工作流说明（Markdown，&lt;&#x3D;30000 字） | 
**name** | **String** | 技能名称（1-100 字） | 
**slug** | **String** | 唯一标识（小写字母/数字/短横线，2-64 位） | 
**tools** | **String** | 建议使用的工具名（逗号分隔，&lt;&#x3D;512 字） | [optional] 
**triggers** | **String** | 触发词/场景（逗号分隔，&lt;&#x3D;512 字） | [optional] 


