# TxingAiApi.DtoOpsInteractionRespondReq

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**answer** | **String** | 提问卡片的回答（单选/多选结果或自定义文本） | [optional] 
**confirmText** | **String** | 高风险操作要求的确认文本（须与卡片提示一致） | [optional] 
**decision** | **String** | 响应动作：answer（回答提问）/ confirm（确认执行）/ cancel（取消） | 
**values** | **{String: Object}** | 确认卡片表单字段值（例如 confirmDrafts、secret 字段） | [optional] 



## Enum: DecisionEnum


* `confirm` (value: `"confirm"`)

* `cancel` (value: `"cancel"`)

* `answer` (value: `"answer"`)




