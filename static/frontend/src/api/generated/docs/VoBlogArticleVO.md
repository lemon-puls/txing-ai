# TxingAiApi.VoBlogArticleVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**aiGenerated** | **Boolean** | AI 生成标记（技术热点日报等）：卡片显示「AI 生成」标签，列表分发接口已排除此类文章 | [optional] 
**aiImageStyle** | **String** |  | [optional] 
**allowIngest** | **Boolean** |  | [optional] 
**backlinks** | [**[VoBlogRelatedPostVO]**](VoBlogRelatedPostVO.md) | Backlinks 引用了本文的其他公开文章（入链） | [optional] 
**canEdit** | **Boolean** | CanEdit 当前访问者能否在后台编辑本文（公开接口按可选登录态计算） | [optional] 
**codeTheme** | **String** |  | [optional] 
**contentMd** | **String** |  | [optional] 
**coverUrl** | **String** |  | [optional] 
**createTime** | **String** |  | [optional] 
**featured** | **Boolean** |  | [optional] 
**id** | **Number** |  | [optional] 
**ingest** | [**VoBlogIngestStatusVO**](VoBlogIngestStatusVO.md) | Ingest 仅管理端列表填充；公开列表保持 nil（不序列化） | [optional] 
**matchField** | **String** | 搜索结果上下文：仅公开列表带 keyword 时填充 | [optional] 
**matchSnippet** | **String** | 命中正文时的上下文片段 | [optional] 
**publishedAt** | **String** |  | [optional] 
**readingMinutes** | **Number** |  | [optional] 
**relatedPosts** | [**[VoBlogRelatedPostVO]**](VoBlogRelatedPostVO.md) |  | [optional] 
**relatedWiki** | [**[VoBlogRelatedWikiVO]**](VoBlogRelatedWikiVO.md) |  | [optional] 
**series** | [**VoBlogSeriesBriefVO**](VoBlogSeriesBriefVO.md) |  | [optional] 
**seriesId** | **Number** |  | [optional] 
**seriesOrder** | **Number** |  | [optional] 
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


