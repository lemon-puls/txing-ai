# TxingAiApi.VoBlogArticleBriefVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**aiGenerated** | **Boolean** | AI 生成标记（技术热点日报等）：卡片显示「AI 生成」标签，列表分发接口已排除此类文章 | [optional] 
**coverUrl** | **String** |  | [optional] 
**featured** | **Boolean** |  | [optional] 
**id** | **Number** |  | [optional] 
**ingest** | [**VoBlogIngestStatusVO**](VoBlogIngestStatusVO.md) | Ingest 仅管理端列表填充；公开列表保持 nil（不序列化） | [optional] 
**matchField** | **String** | 搜索结果上下文：仅公开列表带 keyword 时填充 | [optional] 
**matchSnippet** | **String** | 命中正文时的上下文片段 | [optional] 
**publishedAt** | **String** |  | [optional] 
**readingMinutes** | **Number** |  | [optional] 
**series** | [**VoBlogSeriesBriefVO**](VoBlogSeriesBriefVO.md) |  | [optional] 
**slug** | **String** |  | [optional] 
**sourceType** | **String** |  | [optional] 
**status** | **String** |  | [optional] 
**summary** | **String** |  | [optional] 
**tags** | [**[VoBlogTagVO]**](VoBlogTagVO.md) |  | [optional] 
**themeKey** | **String** |  | [optional] 
**title** | **String** |  | [optional] 
**updateTime** | **String** |  | [optional] 
**views** | **Number** |  | [optional] 
**visibility** | **String** |  | [optional] 
**wordCount** | **Number** |  | [optional] 


