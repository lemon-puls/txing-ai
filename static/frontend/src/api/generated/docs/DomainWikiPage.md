# TxingAiApi.DomainWikiPage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**aliases** | **[String]** |  | [optional] 
**archiveReason** | **String** | 下线原因：空&#x3D;人工下线（OfflinePage，不参与自动恢复）；source_withdrawn&#x3D;来源删除/下线联动 自动下线（文章重新发布时 RestoreArchivedPagesForArticle 可自动恢复） | [optional] 
**content** | **String** |  | [optional] 
**createTime** | **String** |  | [optional] 
**id** | **Number** |  | [optional] 
**kbId** | **Number** |  | [optional] 
**pageType** | **String** |  | [optional] 
**slug** | **String** |  | [optional] 
**sourceRefs** | [**[DomainWikiSourceRef]**](DomainWikiSourceRef.md) |  | [optional] 
**status** | **String** |  | [optional] 
**summary** | **String** |  | [optional] 
**targetPageId** | **Number** | 草稿更新已有页时指向目标页（同一 slug 的 draft 与 published 可并存） | [optional] 
**title** | **String** |  | [optional] 
**updateTime** | **String** |  | [optional] 
**version** | **Number** |  | [optional] 


