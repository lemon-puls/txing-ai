# TxingAiApi.DefaultApi

All URIs are relative to *http://localhost:8080*

Method | HTTP request | Description
------------- | ------------- | -------------
[**apiAboutGet**](DefaultApi.md#apiAboutGet) | **GET** /api/about | 关于我页面聚合数据（公开）
[**apiAdminAboutContactGet**](DefaultApi.md#apiAdminAboutContactGet) | **GET** /api/admin/about/contact | 获取联系区配置
[**apiAdminAboutContactPut**](DefaultApi.md#apiAdminAboutContactPut) | **PUT** /api/admin/about/contact | 创建或更新联系区配置
[**apiAdminAboutFilmGet**](DefaultApi.md#apiAdminAboutFilmGet) | **GET** /api/admin/about/film | 获取自我介绍影片配置
[**apiAdminAboutFilmPut**](DefaultApi.md#apiAdminAboutFilmPut) | **PUT** /api/admin/about/film | 创建或更新自我介绍影片配置
[**apiAdminAboutFloatingIconIdDelete**](DefaultApi.md#apiAdminAboutFloatingIconIdDelete) | **DELETE** /api/admin/about/floating-icon/{id} | 删除浮动图标
[**apiAdminAboutFloatingIconIdPut**](DefaultApi.md#apiAdminAboutFloatingIconIdPut) | **PUT** /api/admin/about/floating-icon/{id} | 更新浮动图标
[**apiAdminAboutFloatingIconListGet**](DefaultApi.md#apiAdminAboutFloatingIconListGet) | **GET** /api/admin/about/floating-icon/list | 浮动图标列表
[**apiAdminAboutFloatingIconPost**](DefaultApi.md#apiAdminAboutFloatingIconPost) | **POST** /api/admin/about/floating-icon | 新增浮动图标
[**apiAdminAboutHeroGet**](DefaultApi.md#apiAdminAboutHeroGet) | **GET** /api/admin/about/hero | 获取 Hero 配置
[**apiAdminAboutHeroPut**](DefaultApi.md#apiAdminAboutHeroPut) | **PUT** /api/admin/about/hero | 创建或更新 Hero 配置
[**apiAdminAboutProjectIdDelete**](DefaultApi.md#apiAdminAboutProjectIdDelete) | **DELETE** /api/admin/about/project/{id} | 
[**apiAdminAboutProjectIdGet**](DefaultApi.md#apiAdminAboutProjectIdGet) | **GET** /api/admin/about/project/{id} | 
[**apiAdminAboutProjectIdPut**](DefaultApi.md#apiAdminAboutProjectIdPut) | **PUT** /api/admin/about/project/{id} | 
[**apiAdminAboutProjectListGet**](DefaultApi.md#apiAdminAboutProjectListGet) | **GET** /api/admin/about/project/list | 精选作品列表
[**apiAdminAboutProjectPost**](DefaultApi.md#apiAdminAboutProjectPost) | **POST** /api/admin/about/project | 
[**apiAdminAboutReasonIdDelete**](DefaultApi.md#apiAdminAboutReasonIdDelete) | **DELETE** /api/admin/about/reason/{id} | 
[**apiAdminAboutReasonIdPut**](DefaultApi.md#apiAdminAboutReasonIdPut) | **PUT** /api/admin/about/reason/{id} | 
[**apiAdminAboutReasonListGet**](DefaultApi.md#apiAdminAboutReasonListGet) | **GET** /api/admin/about/reason/list | \&quot;为什么选择我\&quot;列表
[**apiAdminAboutReasonPost**](DefaultApi.md#apiAdminAboutReasonPost) | **POST** /api/admin/about/reason | 
[**apiAdminAboutSkillIdDelete**](DefaultApi.md#apiAdminAboutSkillIdDelete) | **DELETE** /api/admin/about/skill/{id} | 
[**apiAdminAboutSkillIdPut**](DefaultApi.md#apiAdminAboutSkillIdPut) | **PUT** /api/admin/about/skill/{id} | 
[**apiAdminAboutSkillListGet**](DefaultApi.md#apiAdminAboutSkillListGet) | **GET** /api/admin/about/skill/list | 核心能力列表
[**apiAdminAboutSkillPost**](DefaultApi.md#apiAdminAboutSkillPost) | **POST** /api/admin/about/skill | 
[**apiAdminAboutTimelineIdDelete**](DefaultApi.md#apiAdminAboutTimelineIdDelete) | **DELETE** /api/admin/about/timeline/{id} | 
[**apiAdminAboutTimelineIdPut**](DefaultApi.md#apiAdminAboutTimelineIdPut) | **PUT** /api/admin/about/timeline/{id} | 
[**apiAdminAboutTimelineListGet**](DefaultApi.md#apiAdminAboutTimelineListGet) | **GET** /api/admin/about/timeline/list | 成长轨迹列表
[**apiAdminAboutTimelinePost**](DefaultApi.md#apiAdminAboutTimelinePost) | **POST** /api/admin/about/timeline | 
[**apiAdminBlogAiDraftFromWikiPost**](DefaultApi.md#apiAdminBlogAiDraftFromWikiPost) | **POST** /api/admin/blog/ai/draft-from-wiki | 从知识库生成博客初稿（管理端）
[**apiAdminBlogAiImageGeneratePost**](DefaultApi.md#apiAdminBlogAiImageGeneratePost) | **POST** /api/admin/blog/ai/image/generate | AI 配图生成（管理端）
[**apiAdminBlogAiImagePlanPost**](DefaultApi.md#apiAdminBlogAiImagePlanPost) | **POST** /api/admin/blog/ai/image/plan | AI 配图计划（管理端）
[**apiAdminBlogAiImageQuotaGet**](DefaultApi.md#apiAdminBlogAiImageQuotaGet) | **GET** /api/admin/blog/ai/image/quota | AI 配图额度（管理端）
[**apiAdminBlogAiImagesGet**](DefaultApi.md#apiAdminBlogAiImagesGet) | **GET** /api/admin/blog/ai/images | AI 配图记录（管理端）
[**apiAdminBlogAiImagesIdRegeneratePost**](DefaultApi.md#apiAdminBlogAiImagesIdRegeneratePost) | **POST** /api/admin/blog/ai/images/{id}/regenerate | AI 配图重生成（管理端）
[**apiAdminBlogAiPolishPost**](DefaultApi.md#apiAdminBlogAiPolishPost) | **POST** /api/admin/blog/ai/polish | 润色文本（管理端）
[**apiAdminBlogAiProofreadPost**](DefaultApi.md#apiAdminBlogAiProofreadPost) | **POST** /api/admin/blog/ai/proofread | AI 校对：检查错别字/语病/标点/用词（管理端）
[**apiAdminBlogAiRewritePost**](DefaultApi.md#apiAdminBlogAiRewritePost) | **POST** /api/admin/blog/ai/rewrite | 改写选中文本（管理端）
[**apiAdminBlogAiSummaryPost**](DefaultApi.md#apiAdminBlogAiSummaryPost) | **POST** /api/admin/blog/ai/summary | 生成文章摘要（管理端）
[**apiAdminBlogAiTagsPost**](DefaultApi.md#apiAdminBlogAiTagsPost) | **POST** /api/admin/blog/ai/tags | 生成文章标签（管理端）
[**apiAdminBlogAiTitlesPost**](DefaultApi.md#apiAdminBlogAiTitlesPost) | **POST** /api/admin/blog/ai/titles | 生成文章标题候选（管理端）
[**apiAdminBlogArticlesGet**](DefaultApi.md#apiAdminBlogArticlesGet) | **GET** /api/admin/blog/articles | 文章列表（管理端）
[**apiAdminBlogArticlesIdDelete**](DefaultApi.md#apiAdminBlogArticlesIdDelete) | **DELETE** /api/admin/blog/articles/{id} | 删除文章（管理端）
[**apiAdminBlogArticlesIdGet**](DefaultApi.md#apiAdminBlogArticlesIdGet) | **GET** /api/admin/blog/articles/{id} | 文章详情（管理端）
[**apiAdminBlogArticlesIdIngestWikiPost**](DefaultApi.md#apiAdminBlogArticlesIdIngestWikiPost) | **POST** /api/admin/blog/articles/{id}/ingest-wiki | 汇入知识库（管理端）
[**apiAdminBlogArticlesIdPublishPost**](DefaultApi.md#apiAdminBlogArticlesIdPublishPost) | **POST** /api/admin/blog/articles/{id}/publish | 发布文章（管理端）
[**apiAdminBlogArticlesIdPut**](DefaultApi.md#apiAdminBlogArticlesIdPut) | **PUT** /api/admin/blog/articles/{id} | 更新文章（管理端）
[**apiAdminBlogArticlesIdUnpublishPost**](DefaultApi.md#apiAdminBlogArticlesIdUnpublishPost) | **POST** /api/admin/blog/articles/{id}/unpublish | 下线文章（管理端）
[**apiAdminBlogArticlesIdVersionsGet**](DefaultApi.md#apiAdminBlogArticlesIdVersionsGet) | **GET** /api/admin/blog/articles/{id}/versions | 文章发布快照列表（管理端）
[**apiAdminBlogArticlesIdVersionsVersionIdGet**](DefaultApi.md#apiAdminBlogArticlesIdVersionsVersionIdGet) | **GET** /api/admin/blog/articles/{id}/versions/{versionId} | 文章发布快照详情（管理端）
[**apiAdminBlogArticlesIdVersionsVersionIdRestorePost**](DefaultApi.md#apiAdminBlogArticlesIdVersionsVersionIdRestorePost) | **POST** /api/admin/blog/articles/{id}/versions/{versionId}/restore | 恢复文章快照（管理端）
[**apiAdminBlogArticlesPost**](DefaultApi.md#apiAdminBlogArticlesPost) | **POST** /api/admin/blog/articles | 新建文章（管理端）
[**apiAdminBlogByWikiSlugGet**](DefaultApi.md#apiAdminBlogByWikiSlugGet) | **GET** /api/admin/blog/by-wiki/{slug} | 知识页相关文章（管理端）
[**apiAdminBlogHotspotItemsGet**](DefaultApi.md#apiAdminBlogHotspotItemsGet) | **GET** /api/admin/blog/hotspot/items | 热点条目（管理端）
[**apiAdminBlogHotspotRunPost**](DefaultApi.md#apiAdminBlogHotspotRunPost) | **POST** /api/admin/blog/hotspot/run | 立即生成今日热点日报（管理端）
[**apiAdminBlogHotspotRunsGet**](DefaultApi.md#apiAdminBlogHotspotRunsGet) | **GET** /api/admin/blog/hotspot/runs | 热点运行记录（管理端）
[**apiAdminBlogHotspotSettingsGet**](DefaultApi.md#apiAdminBlogHotspotSettingsGet) | **GET** /api/admin/blog/hotspot/settings | 热点采集设置（管理端）
[**apiAdminBlogHotspotSettingsPut**](DefaultApi.md#apiAdminBlogHotspotSettingsPut) | **PUT** /api/admin/blog/hotspot/settings | 保存热点采集设置（管理端）
[**apiAdminBlogHotspotStatusGet**](DefaultApi.md#apiAdminBlogHotspotStatusGet) | **GET** /api/admin/blog/hotspot/status | 热点运行状态（管理端）
[**apiAdminBlogMediaGet**](DefaultApi.md#apiAdminBlogMediaGet) | **GET** /api/admin/blog/media | 图片库列表（管理端）
[**apiAdminBlogQuestionsDraftPost**](DefaultApi.md#apiAdminBlogQuestionsDraftPost) | **POST** /api/admin/blog/questions/draft | 提问转知识页草稿（管理端）
[**apiAdminBlogQuestionsGet**](DefaultApi.md#apiAdminBlogQuestionsGet) | **GET** /api/admin/blog/questions | 读者高频提问（管理端）
[**apiAdminBlogSeriesGet**](DefaultApi.md#apiAdminBlogSeriesGet) | **GET** /api/admin/blog/series | 系列列表（管理端）
[**apiAdminBlogSeriesIdArticlesGet**](DefaultApi.md#apiAdminBlogSeriesIdArticlesGet) | **GET** /api/admin/blog/series/{id}/articles | 系列内文章（管理端）
[**apiAdminBlogSeriesIdDelete**](DefaultApi.md#apiAdminBlogSeriesIdDelete) | **DELETE** /api/admin/blog/series/{id} | 删除系列（管理端）
[**apiAdminBlogSeriesIdOrderPut**](DefaultApi.md#apiAdminBlogSeriesIdOrderPut) | **PUT** /api/admin/blog/series/{id}/order | 系列内排序（管理端）
[**apiAdminBlogSeriesIdPut**](DefaultApi.md#apiAdminBlogSeriesIdPut) | **PUT** /api/admin/blog/series/{id} | 更新系列（管理端）
[**apiAdminBlogSeriesPost**](DefaultApi.md#apiAdminBlogSeriesPost) | **POST** /api/admin/blog/series | 新建系列（管理端）
[**apiAdminBlogStatsArticlesGet**](DefaultApi.md#apiAdminBlogStatsArticlesGet) | **GET** /api/admin/blog/stats/articles | 文章阅读排行（管理端）
[**apiAdminBlogStatsOverviewGet**](DefaultApi.md#apiAdminBlogStatsOverviewGet) | **GET** /api/admin/blog/stats/overview | 博客总览统计（管理端）
[**apiAdminBlogStatsViewsTrendGet**](DefaultApi.md#apiAdminBlogStatsViewsTrendGet) | **GET** /api/admin/blog/stats/views-trend | 每日阅读趋势（管理端）
[**apiAdminBlogSyncAgentTokensGet**](DefaultApi.md#apiAdminBlogSyncAgentTokensGet) | **GET** /api/admin/blog/sync/agent-tokens | 扩展接入令牌列表（管理端）
[**apiAdminBlogSyncAgentTokensIdDelete**](DefaultApi.md#apiAdminBlogSyncAgentTokensIdDelete) | **DELETE** /api/admin/blog/sync/agent-tokens/{id} | 吊销扩展接入令牌（管理端）
[**apiAdminBlogSyncAgentTokensPost**](DefaultApi.md#apiAdminBlogSyncAgentTokensPost) | **POST** /api/admin/blog/sync/agent-tokens | 生成浏览器扩展接入令牌（管理端）
[**apiAdminBlogSyncArticlesBulkPost**](DefaultApi.md#apiAdminBlogSyncArticlesBulkPost) | **POST** /api/admin/blog/sync/articles/bulk | 批量推送文章到第三方平台（管理端）
[**apiAdminBlogSyncArticlesIdGet**](DefaultApi.md#apiAdminBlogSyncArticlesIdGet) | **GET** /api/admin/blog/sync/articles/{id} | 文章同步记录（管理端）
[**apiAdminBlogSyncArticlesIdPlatformPost**](DefaultApi.md#apiAdminBlogSyncArticlesIdPlatformPost) | **POST** /api/admin/blog/sync/articles/{id}/{platform} | 推送文章到同步平台（管理端）
[**apiAdminBlogSyncArticlesMetricsPost**](DefaultApi.md#apiAdminBlogSyncArticlesMetricsPost) | **POST** /api/admin/blog/sync/articles/metrics | 文章的平台同步状态与数据（管理端）
[**apiAdminBlogSyncPlatformsGet**](DefaultApi.md#apiAdminBlogSyncPlatformsGet) | **GET** /api/admin/blog/sync/platforms | 同步平台列表（管理端）
[**apiAdminBlogSyncPlatformsPlatformArticlesGet**](DefaultApi.md#apiAdminBlogSyncPlatformsPlatformArticlesGet) | **GET** /api/admin/blog/sync/platforms/{platform}/articles | 列出第三方平台我的文章（管理端）
[**apiAdminBlogSyncPlatformsPlatformCredentialDelete**](DefaultApi.md#apiAdminBlogSyncPlatformsPlatformCredentialDelete) | **DELETE** /api/admin/blog/sync/platforms/{platform}/credential | 移除同步平台凭据（管理端）
[**apiAdminBlogSyncPlatformsPlatformCredentialPut**](DefaultApi.md#apiAdminBlogSyncPlatformsPlatformCredentialPut) | **PUT** /api/admin/blog/sync/platforms/{platform}/credential | 保存同步平台凭据（管理端）
[**apiAdminBlogSyncPlatformsPlatformDashboardGet**](DefaultApi.md#apiAdminBlogSyncPlatformsPlatformDashboardGet) | **GET** /api/admin/blog/sync/platforms/{platform}/dashboard | 第三方平台数据看板（管理端）
[**apiAdminBlogSyncPlatformsPlatformImportPost**](DefaultApi.md#apiAdminBlogSyncPlatformsPlatformImportPost) | **POST** /api/admin/blog/sync/platforms/{platform}/import | 从第三方平台导入文章（管理端）
[**apiAdminBlogSyncPlatformsPlatformTagsGet**](DefaultApi.md#apiAdminBlogSyncPlatformsPlatformTagsGet) | **GET** /api/admin/blog/sync/platforms/{platform}/tags | 搜索第三方平台标签（管理端）
[**apiAdminBlogSyncPlatformsPlatformTaxonomyGet**](DefaultApi.md#apiAdminBlogSyncPlatformsPlatformTaxonomyGet) | **GET** /api/admin/blog/sync/platforms/{platform}/taxonomy | 平台分类与标签（管理端）
[**apiAdminBlogSyncPlatformsPlatformVerifyPost**](DefaultApi.md#apiAdminBlogSyncPlatformsPlatformVerifyPost) | **POST** /api/admin/blog/sync/platforms/{platform}/verify | 验证同步平台凭据（管理端）
[**apiAdminBlogThemesAiPost**](DefaultApi.md#apiAdminBlogThemesAiPost) | **POST** /api/admin/blog/themes/ai | AI 生成自定义主题（管理端）
[**apiAdminBlogThemesGet**](DefaultApi.md#apiAdminBlogThemesGet) | **GET** /api/admin/blog/themes | 自定义主题列表（管理端）
[**apiAdminBlogThemesIdDelete**](DefaultApi.md#apiAdminBlogThemesIdDelete) | **DELETE** /api/admin/blog/themes/{id} | 删除自定义主题（管理端）
[**apiAdminBlogThemesIdPut**](DefaultApi.md#apiAdminBlogThemesIdPut) | **PUT** /api/admin/blog/themes/{id} | 更新自定义主题（管理端）
[**apiAdminBlogThemesPost**](DefaultApi.md#apiAdminBlogThemesPost) | **POST** /api/admin/blog/themes | 新建自定义主题（管理端）
[**apiAdminChannelIdDelete**](DefaultApi.md#apiAdminChannelIdDelete) | **DELETE** /api/admin/channel/{id} | 删除渠道
[**apiAdminChannelIdGet**](DefaultApi.md#apiAdminChannelIdGet) | **GET** /api/admin/channel/{id} | 获取渠道详情
[**apiAdminChannelIdPut**](DefaultApi.md#apiAdminChannelIdPut) | **PUT** /api/admin/channel/{id} | 更新渠道
[**apiAdminChannelListGet**](DefaultApi.md#apiAdminChannelListGet) | **GET** /api/admin/channel/list | 获取渠道列表
[**apiAdminChannelPost**](DefaultApi.md#apiAdminChannelPost) | **POST** /api/admin/channel | 创建渠道
[**apiAdminDashboardActivitiesGet**](DefaultApi.md#apiAdminDashboardActivitiesGet) | **GET** /api/admin/dashboard/activities | 最近活动
[**apiAdminDashboardAssistantUsageGet**](DefaultApi.md#apiAdminDashboardAssistantUsageGet) | **GET** /api/admin/dashboard/assistant-usage | 助手使用排行
[**apiAdminDashboardChannelUsageGet**](DefaultApi.md#apiAdminDashboardChannelUsageGet) | **GET** /api/admin/dashboard/channel-usage | LLM 渠道用量
[**apiAdminDashboardModelUsageGet**](DefaultApi.md#apiAdminDashboardModelUsageGet) | **GET** /api/admin/dashboard/model-usage | 模型使用占比
[**apiAdminDashboardOverviewGet**](DefaultApi.md#apiAdminDashboardOverviewGet) | **GET** /api/admin/dashboard/overview | 控制台总览
[**apiAdminDashboardTimeseriesGet**](DefaultApi.md#apiAdminDashboardTimeseriesGet) | **GET** /api/admin/dashboard/timeseries | 运行时监控时序
[**apiAdminDashboardTrendsGet**](DefaultApi.md#apiAdminDashboardTrendsGet) | **GET** /api/admin/dashboard/trends | 对话趋势
[**apiAdminModelIdDelete**](DefaultApi.md#apiAdminModelIdDelete) | **DELETE** /api/admin/model/{id} | 删除模型
[**apiAdminModelIdPut**](DefaultApi.md#apiAdminModelIdPut) | **PUT** /api/admin/model/{id} | 更新模型
[**apiAdminModelPost**](DefaultApi.md#apiAdminModelPost) | **POST** /api/admin/model | 创建模型
[**apiAdminOpsAgentInteractionsIdRespondPost**](DefaultApi.md#apiAdminOpsAgentInteractionsIdRespondPost) | **POST** /api/admin/ops/agent/interactions/{id}/respond | 响应运营 Agent 统一交互
[**apiAdminOpsBlogPublishIngestConfirmDraftsPost**](DefaultApi.md#apiAdminOpsBlogPublishIngestConfirmDraftsPost) | **POST** /api/admin/ops/blog/publish-ingest/confirm-drafts | 运营助手：确认文章汇入生成的知识页草稿
[**apiAdminOpsBlogPublishIngestPost**](DefaultApi.md#apiAdminOpsBlogPublishIngestPost) | **POST** /api/admin/ops/blog/publish-ingest | 运营助手：批量发布文章并汇入知识库
[**apiAdminOpsBlogPublishIngestStatusPost**](DefaultApi.md#apiAdminOpsBlogPublishIngestStatusPost) | **POST** /api/admin/ops/blog/publish-ingest/status | 运营助手：查询文章汇入知识库状态
[**apiAdminOpsChatSessionsIdAppendPost**](DefaultApi.md#apiAdminOpsChatSessionsIdAppendPost) | **POST** /api/admin/ops/chat/sessions/{id}/append | 追加运营助手会话消息
[**apiAdminOpsChatSessionsIdDelete**](DefaultApi.md#apiAdminOpsChatSessionsIdDelete) | **DELETE** /api/admin/ops/chat/sessions/{id} | 删除运营助手会话
[**apiAdminOpsChatSessionsIdGet**](DefaultApi.md#apiAdminOpsChatSessionsIdGet) | **GET** /api/admin/ops/chat/sessions/{id} | 运营助手会话详情
[**apiAdminOpsChatSessionsListPost**](DefaultApi.md#apiAdminOpsChatSessionsListPost) | **POST** /api/admin/ops/chat/sessions/list | 运营助手会话列表
[**apiAdminOpsChatStreamPost**](DefaultApi.md#apiAdminOpsChatStreamPost) | **POST** /api/admin/ops/chat/stream | 运营助手流式对话
[**apiAdminOpsSkillsIdDelete**](DefaultApi.md#apiAdminOpsSkillsIdDelete) | **DELETE** /api/admin/ops/skills/{id} | 删除自定义 Skill
[**apiAdminOpsSkillsIdGet**](DefaultApi.md#apiAdminOpsSkillsIdGet) | **GET** /api/admin/ops/skills/{id} | 运营 Agent Skill 详情
[**apiAdminOpsSkillsIdPut**](DefaultApi.md#apiAdminOpsSkillsIdPut) | **PUT** /api/admin/ops/skills/{id} | 编辑自定义 Skill
[**apiAdminOpsSkillsIdStatusPut**](DefaultApi.md#apiAdminOpsSkillsIdStatusPut) | **PUT** /api/admin/ops/skills/{id}/status | 启用/禁用 Skill
[**apiAdminOpsSkillsListGet**](DefaultApi.md#apiAdminOpsSkillsListGet) | **GET** /api/admin/ops/skills/list | 运营 Agent Skill 列表
[**apiAdminOpsSkillsPost**](DefaultApi.md#apiAdminOpsSkillsPost) | **POST** /api/admin/ops/skills | 新建自定义 Skill
[**apiAdminSiteFeaturesGet**](DefaultApi.md#apiAdminSiteFeaturesGet) | **GET** /api/admin/site/features | 获取客户端功能开关（管理端）
[**apiAdminSiteFeaturesPut**](DefaultApi.md#apiAdminSiteFeaturesPut) | **PUT** /api/admin/site/features | 更新客户端功能开关（管理端）
[**apiAdminUserListGet**](DefaultApi.md#apiAdminUserListGet) | **GET** /api/admin/user/list | 获取用户列表
[**apiAdminUserStatusIdPut**](DefaultApi.md#apiAdminUserStatusIdPut) | **PUT** /api/admin/user/status/{id} | 切换用户状态
[**apiAdminWebsitesFaviconPost**](DefaultApi.md#apiAdminWebsitesFaviconPost) | **POST** /api/admin/websites/favicon | 获取网站图标
[**apiAdminWebsitesIdDelete**](DefaultApi.md#apiAdminWebsitesIdDelete) | **DELETE** /api/admin/websites/{id} | 删除网站
[**apiAdminWebsitesIdGet**](DefaultApi.md#apiAdminWebsitesIdGet) | **GET** /api/admin/websites/{id} | 获取网站详情
[**apiAdminWebsitesIdPut**](DefaultApi.md#apiAdminWebsitesIdPut) | **PUT** /api/admin/websites/{id} | 更新网站
[**apiAdminWebsitesListGet**](DefaultApi.md#apiAdminWebsitesListGet) | **GET** /api/admin/websites/list | 获取网站列表
[**apiAdminWebsitesPost**](DefaultApi.md#apiAdminWebsitesPost) | **POST** /api/admin/websites | 创建网站
[**apiAdminWikiDraftsConfirmAllPost**](DefaultApi.md#apiAdminWikiDraftsConfirmAllPost) | **POST** /api/admin/wiki/drafts/confirm_all | 一键确认全部草稿
[**apiAdminWikiDraftsIdConfirmPost**](DefaultApi.md#apiAdminWikiDraftsIdConfirmPost) | **POST** /api/admin/wiki/drafts/{id}/confirm | 确认草稿为已发布（同 slug 已有发布页则合并更新）
[**apiAdminWikiDraftsIdDelete**](DefaultApi.md#apiAdminWikiDraftsIdDelete) | **DELETE** /api/admin/wiki/drafts/{id} | 丢弃草稿
[**apiAdminWikiDraftsIdPut**](DefaultApi.md#apiAdminWikiDraftsIdPut) | **PUT** /api/admin/wiki/drafts/{id} | 编辑草稿（可改标题/类型/别名/摘要/正文）
[**apiAdminWikiDraftsListGet**](DefaultApi.md#apiAdminWikiDraftsListGet) | **GET** /api/admin/wiki/drafts/list | 分页列出待审核草稿
[**apiAdminWikiExportGet**](DefaultApi.md#apiAdminWikiExportGet) | **GET** /api/admin/wiki/export | 导出全部已发布页为 md 压缩包（含 index.md）
[**apiAdminWikiGraphGet**](DefaultApi.md#apiAdminWikiGraphGet) | **GET** /api/admin/wiki/graph | 获取已发布页知识图谱（节点&#x3D;页面，边&#x3D;[[slug]] 互链，含悬空目标）
[**apiAdminWikiKbsGet**](DefaultApi.md#apiAdminWikiKbsGet) | **GET** /api/admin/wiki/kbs | 知识库列表（管理端）
[**apiAdminWikiKbsIdPut**](DefaultApi.md#apiAdminWikiKbsIdPut) | **PUT** /api/admin/wiki/kbs/{id} | 更新知识库（管理端）
[**apiAdminWikiKbsPost**](DefaultApi.md#apiAdminWikiKbsPost) | **POST** /api/admin/wiki/kbs | 新建知识库（管理端）
[**apiAdminWikiPagesIdGet**](DefaultApi.md#apiAdminWikiPagesIdGet) | **GET** /api/admin/wiki/pages/{id} | 获取单个已发布页
[**apiAdminWikiPagesIdOfflinePost**](DefaultApi.md#apiAdminWikiPagesIdOfflinePost) | **POST** /api/admin/wiki/pages/{id}/offline | 下线已发布页
[**apiAdminWikiPagesIdPut**](DefaultApi.md#apiAdminWikiPagesIdPut) | **PUT** /api/admin/wiki/pages/{id} | 编辑已发布页（version+1 并重建出入链与 index）
[**apiAdminWikiPagesListGet**](DefaultApi.md#apiAdminWikiPagesListGet) | **GET** /api/admin/wiki/pages/list | 分页列出已发布页面
[**apiAdminWikiSourcesIdDelete**](DefaultApi.md#apiAdminWikiSourcesIdDelete) | **DELETE** /api/admin/wiki/sources/{id} | 删除知识库源
[**apiAdminWikiSourcesIdIngestPost**](DefaultApi.md#apiAdminWikiSourcesIdIngestPost) | **POST** /api/admin/wiki/sources/{id}/ingest | 触发源的 ingest 编译
[**apiAdminWikiSourcesListGet**](DefaultApi.md#apiAdminWikiSourcesListGet) | **GET** /api/admin/wiki/sources/list | 分页列出知识库源
[**apiAdminWikiSourcesMdPost**](DefaultApi.md#apiAdminWikiSourcesMdPost) | **POST** /api/admin/wiki/sources/md | 新建 markdown 源
[**apiAdminWikiSourcesUrlPost**](DefaultApi.md#apiAdminWikiSourcesUrlPost) | **POST** /api/admin/wiki/sources/url | 新建网页 URL 源
[**apiAuthBindingsGet**](DefaultApi.md#apiAuthBindingsGet) | **GET** /api/auth/bindings | 第三方账号绑定列表
[**apiAuthBindingsProviderDelete**](DefaultApi.md#apiAuthBindingsProviderDelete) | **DELETE** /api/auth/bindings/{provider} | 解绑第三方账号
[**apiAuthExchangePost**](DefaultApi.md#apiAuthExchangePost) | **POST** /api/auth/exchange | 换取登录令牌
[**apiAuthGithubBindPost**](DefaultApi.md#apiAuthGithubBindPost) | **POST** /api/auth/github/bind | 发起 GitHub 绑定
[**apiAuthGithubCallbackGet**](DefaultApi.md#apiAuthGithubCallbackGet) | **GET** /api/auth/github/callback | GitHub 授权回调
[**apiAuthGithubLoginGet**](DefaultApi.md#apiAuthGithubLoginGet) | **GET** /api/auth/github/login | 发起 GitHub 登录
[**apiAuthProvidersGet**](DefaultApi.md#apiAuthProvidersGet) | **GET** /api/auth/providers | 第三方登录可用性
[**apiBlogArchiveGet**](DefaultApi.md#apiBlogArchiveGet) | **GET** /api/blog/archive | 博客归档（公开）
[**apiBlogArticlesGet**](DefaultApi.md#apiBlogArticlesGet) | **GET** /api/blog/articles | 博客文章列表（公开）
[**apiBlogArticlesSlugAccessPost**](DefaultApi.md#apiBlogArticlesSlugAccessPost) | **POST** /api/blog/articles/{slug}/access | 密码文章访问校验
[**apiBlogArticlesSlugGet**](DefaultApi.md#apiBlogArticlesSlugGet) | **GET** /api/blog/articles/{slug} | 博客文章详情（公开）
[**apiBlogArticlesSlugQaPost**](DefaultApi.md#apiBlogArticlesSlugQaPost) | **POST** /api/blog/articles/{slug}/qa | 文章 AI 阅读伴侣
[**apiBlogArticlesSlugViewPost**](DefaultApi.md#apiBlogArticlesSlugViewPost) | **POST** /api/blog/articles/{slug}/view | 记录文章阅读
[**apiBlogAskPost**](DefaultApi.md#apiBlogAskPost) | **POST** /api/blog/ask | 博客与知识库联合问答（公开）
[**apiBlogHotspotGet**](DefaultApi.md#apiBlogHotspotGet) | **GET** /api/blog/hotspot | 技术热点列表（公开）
[**apiBlogHotspotMetaGet**](DefaultApi.md#apiBlogHotspotMetaGet) | **GET** /api/blog/hotspot/meta | 热点领域列表（公开）
[**apiBlogRecommendationsGet**](DefaultApi.md#apiBlogRecommendationsGet) | **GET** /api/blog/recommendations | 博客推荐阅读（公开）
[**apiBlogRssXmlGet**](DefaultApi.md#apiBlogRssXmlGet) | **GET** /api/blog/rss.xml | 博客 RSS（公开）
[**apiBlogSeriesGet**](DefaultApi.md#apiBlogSeriesGet) | **GET** /api/blog/series | 博客系列列表（公开）
[**apiBlogSyncAgentCredentialPost**](DefaultApi.md#apiBlogSyncAgentCredentialPost) | **POST** /api/blog/sync/agent/credential | 浏览器扩展同步平台凭据（公开接口 + 接入令牌）
[**apiBlogTagsGet**](DefaultApi.md#apiBlogTagsGet) | **GET** /api/blog/tags | 博客标签列表（公开）
[**apiBlogThemesGet**](DefaultApi.md#apiBlogThemesGet) | **GET** /api/blog/themes | 博客自定义主题（公开）
[**apiCaptchaGet**](DefaultApi.md#apiCaptchaGet) | **GET** /api/captcha | 生成验证码
[**apiChatConversationListPost**](DefaultApi.md#apiChatConversationListPost) | **POST** /api/chat/conversation/list | 获取会话列表
[**apiChatConversationsDeletebatchPost**](DefaultApi.md#apiChatConversationsDeletebatchPost) | **POST** /api/chat/conversations/deletebatch | 批量删除会话
[**apiChatConversationsIdGet**](DefaultApi.md#apiChatConversationsIdGet) | **GET** /api/chat/conversations/{id} | 获取会话详情
[**apiChatConversationsIdParamsPut**](DefaultApi.md#apiChatConversationsIdParamsPut) | **PUT** /api/chat/conversations/{id}/params | 更新会话高级参数
[**apiChatImageOptimizePost**](DefaultApi.md#apiChatImageOptimizePost) | **POST** /api/chat/image/optimize | 优化生图提示词
[**apiChatImageQuotaGet**](DefaultApi.md#apiChatImageQuotaGet) | **GET** /api/chat/image/quota | 获取今日生图额度
[**apiChatWsGet**](DefaultApi.md#apiChatWsGet) | **GET** /api/chat/ws | 建立聊天 WebSocket 连接
[**apiCosPresignedUrlPost**](DefaultApi.md#apiCosPresignedUrlPost) | **POST** /api/cos/presigned-url | 获取预签名URL
[**apiFileDownloadGet**](DefaultApi.md#apiFileDownloadGet) | **GET** /api/file/download | 下载文件
[**apiFileUploadPost**](DefaultApi.md#apiFileUploadPost) | **POST** /api/file/upload | 上传文件
[**apiModelIdGet**](DefaultApi.md#apiModelIdGet) | **GET** /api/model/{id} | 获取模型详情
[**apiModelListGet**](DefaultApi.md#apiModelListGet) | **GET** /api/model/list | 获取模型列表
[**apiPresetIdDelete**](DefaultApi.md#apiPresetIdDelete) | **DELETE** /api/preset/{id} | 删除预设
[**apiPresetIdGet**](DefaultApi.md#apiPresetIdGet) | **GET** /api/preset/{id} | 获取预设详情
[**apiPresetIdPut**](DefaultApi.md#apiPresetIdPut) | **PUT** /api/preset/{id} | 更新预设
[**apiPresetListGet**](DefaultApi.md#apiPresetListGet) | **GET** /api/preset/list | 获取预设列表
[**apiPresetPost**](DefaultApi.md#apiPresetPost) | **POST** /api/preset | 创建预设
[**apiSiteFeaturesGet**](DefaultApi.md#apiSiteFeaturesGet) | **GET** /api/site/features | 客户端功能开关（公开）
[**apiUserForgotPasswordPost**](DefaultApi.md#apiUserForgotPasswordPost) | **POST** /api/user/forgot-password | 发送重置密码验证码
[**apiUserInfoGet**](DefaultApi.md#apiUserInfoGet) | **GET** /api/user/info | 获取当前用户信息
[**apiUserLoginPost**](DefaultApi.md#apiUserLoginPost) | **POST** /api/user/login | 用户登录
[**apiUserLogoutPost**](DefaultApi.md#apiUserLogoutPost) | **POST** /api/user/logout | 退出登录
[**apiUserPasswordPut**](DefaultApi.md#apiUserPasswordPut) | **PUT** /api/user/password | 修改密码
[**apiUserProfilePut**](DefaultApi.md#apiUserProfilePut) | **PUT** /api/user/profile | 更新个人信息
[**apiUserRefreshPost**](DefaultApi.md#apiUserRefreshPost) | **POST** /api/user/refresh | 刷新访问令牌
[**apiUserRegisterPost**](DefaultApi.md#apiUserRegisterPost) | **POST** /api/user/register | 用户注册
[**apiUserResetPasswordPost**](DefaultApi.md#apiUserResetPasswordPost) | **POST** /api/user/reset-password | 重置密码
[**apiWebsitesListGet**](DefaultApi.md#apiWebsitesListGet) | **GET** /api/websites/list | 用户端获取网站列表
[**apiWikiAskPost**](DefaultApi.md#apiWikiAskPost) | **POST** /api/wiki/ask | 知识库问答（公开）
[**apiWikiGraphGet**](DefaultApi.md#apiWikiGraphGet) | **GET** /api/wiki/graph | 公开知识图谱
[**apiWikiKbsGet**](DefaultApi.md#apiWikiKbsGet) | **GET** /api/wiki/kbs | 公开知识库列表
[**apiWikiPagesGet**](DefaultApi.md#apiWikiPagesGet) | **GET** /api/wiki/pages | 公开知识页列表
[**apiWikiPagesSlugGet**](DefaultApi.md#apiWikiPagesSlugGet) | **GET** /api/wiki/pages/{slug} | 公开知识页详情
[**apiWorkflowGet**](DefaultApi.md#apiWorkflowGet) | **GET** /api/workflow | 获取工作流列表
[**apiWorkflowIdDelete**](DefaultApi.md#apiWorkflowIdDelete) | **DELETE** /api/workflow/{id} | 删除工作流
[**apiWorkflowIdGet**](DefaultApi.md#apiWorkflowIdGet) | **GET** /api/workflow/{id} | 获取单个工作流
[**apiWorkflowIdPut**](DefaultApi.md#apiWorkflowIdPut) | **PUT** /api/workflow/{id} | 更新工作流
[**apiWorkflowIdRunPost**](DefaultApi.md#apiWorkflowIdRunPost) | **POST** /api/workflow/{id}/run | 执行工作流
[**apiWorkflowIdStatusPut**](DefaultApi.md#apiWorkflowIdStatusPut) | **PUT** /api/workflow/{id}/status | 更新工作流状态
[**apiWorkflowIdValidatePost**](DefaultApi.md#apiWorkflowIdValidatePost) | **POST** /api/workflow/{id}/validate | 校验已保存的工作流
[**apiWorkflowIdVersionsGet**](DefaultApi.md#apiWorkflowIdVersionsGet) | **GET** /api/workflow/{id}/versions | 获取版本列表
[**apiWorkflowIdVersionsPost**](DefaultApi.md#apiWorkflowIdVersionsPost) | **POST** /api/workflow/{id}/versions | 创建工作流版本
[**apiWorkflowIdVersionsPublishPost**](DefaultApi.md#apiWorkflowIdVersionsPublishPost) | **POST** /api/workflow/{id}/versions/publish | 发布版本
[**apiWorkflowIdVersionsVersionGet**](DefaultApi.md#apiWorkflowIdVersionsVersionGet) | **GET** /api/workflow/{id}/versions/{version} | 获取指定版本
[**apiWorkflowIdVersionsVersionRollbackPost**](DefaultApi.md#apiWorkflowIdVersionsVersionRollbackPost) | **POST** /api/workflow/{id}/versions/{version}/rollback | 回滚版本
[**apiWorkflowModelsGet**](DefaultApi.md#apiWorkflowModelsGet) | **GET** /api/workflow/models | 获取可用模型列表
[**apiWorkflowPost**](DefaultApi.md#apiWorkflowPost) | **POST** /api/workflow | 创建工作流
[**apiWorkflowPublicGet**](DefaultApi.md#apiWorkflowPublicGet) | **GET** /api/workflow/public | 获取已发布工作流列表
[**apiWorkflowPublicIdGet**](DefaultApi.md#apiWorkflowPublicIdGet) | **GET** /api/workflow/public/{id} | 获取已发布工作流详情
[**apiWorkflowTemplatesClonePost**](DefaultApi.md#apiWorkflowTemplatesClonePost) | **POST** /api/workflow/templates/clone | 克隆模板
[**apiWorkflowTemplatesGet**](DefaultApi.md#apiWorkflowTemplatesGet) | **GET** /api/workflow/templates | 获取模板列表
[**apiWorkflowTemplatesPost**](DefaultApi.md#apiWorkflowTemplatesPost) | **POST** /api/workflow/templates | 创建模板
[**apiWorkflowToolsGet**](DefaultApi.md#apiWorkflowToolsGet) | **GET** /api/workflow/tools | 获取可用工具列表
[**apiWorkflowValidatePost**](DefaultApi.md#apiWorkflowValidatePost) | **POST** /api/workflow/validate | 校验工作流拓扑
[**robotsTxtGet**](DefaultApi.md#robotsTxtGet) | **GET** /robots.txt | 站点爬虫协议（公开）
[**robotsTxtGet_0**](DefaultApi.md#robotsTxtGet_0) | **GET** /robots.txt | 站点爬虫协议（公开）
[**sitemapXmlGet**](DefaultApi.md#sitemapXmlGet) | **GET** /sitemap.xml | 站点爬虫协议（公开）
[**sitemapXmlGet_0**](DefaultApi.md#sitemapXmlGet_0) | **GET** /sitemap.xml | 站点爬虫协议（公开）



## apiAboutGet

> ApiAboutGet200Response apiAboutGet()

关于我页面聚合数据（公开）

返回 Hero/Reasons/Skills/Projects/Timeline/Contact 完整数据，无需鉴权

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.apiAboutGet().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

[**ApiAboutGet200Response**](ApiAboutGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminAboutContactGet

> ApiAdminAboutContactGet200Response apiAdminAboutContactGet()

获取联系区配置

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.apiAdminAboutContactGet().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

[**ApiAdminAboutContactGet200Response**](ApiAdminAboutContactGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminAboutContactPut

> ApiAdminAboutContactGet200Response apiAdminAboutContactPut(data)

创建或更新联系区配置

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoUpdateAboutMeContactReq(); // DtoUpdateAboutMeContactReq | 联系区配置
apiInstance.apiAdminAboutContactPut(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoUpdateAboutMeContactReq**](DtoUpdateAboutMeContactReq.md)| 联系区配置 | 

### Return type

[**ApiAdminAboutContactGet200Response**](ApiAdminAboutContactGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminAboutFilmGet

> ApiAdminAboutFilmGet200Response apiAdminAboutFilmGet()

获取自我介绍影片配置

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.apiAdminAboutFilmGet().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

[**ApiAdminAboutFilmGet200Response**](ApiAdminAboutFilmGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminAboutFilmPut

> ApiAdminAboutFilmGet200Response apiAdminAboutFilmPut(data)

创建或更新自我介绍影片配置

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoUpdateAboutMeFilmReq(); // DtoUpdateAboutMeFilmReq | 影片配置
apiInstance.apiAdminAboutFilmPut(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoUpdateAboutMeFilmReq**](DtoUpdateAboutMeFilmReq.md)| 影片配置 | 

### Return type

[**ApiAdminAboutFilmGet200Response**](ApiAdminAboutFilmGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminAboutFloatingIconIdDelete

> UtilsResponse apiAdminAboutFloatingIconIdDelete(id)

删除浮动图标

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | ID
apiInstance.apiAdminAboutFloatingIconIdDelete(id).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| ID | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*


## apiAdminAboutFloatingIconIdPut

> ApiAdminAboutFloatingIconPost200Response apiAdminAboutFloatingIconIdPut(id, data)

更新浮动图标

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | ID
let data = new TxingAiApi.DtoUpdateAboutMeFloatingIconReq(); // DtoUpdateAboutMeFloatingIconReq | 浮动图标
apiInstance.apiAdminAboutFloatingIconIdPut(id, data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| ID | 
 **data** | [**DtoUpdateAboutMeFloatingIconReq**](DtoUpdateAboutMeFloatingIconReq.md)| 浮动图标 | 

### Return type

[**ApiAdminAboutFloatingIconPost200Response**](ApiAdminAboutFloatingIconPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminAboutFloatingIconListGet

> UtilsResponse apiAdminAboutFloatingIconListGet(page, limit, opts)

浮动图标列表

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let page = 56; // Number | 页码
let limit = 56; // Number | 每页数量
let opts = {
  'orderBy': "orderBy_example", // String | 排序字段
  'order': "order_example" // String | 排序方式
};
apiInstance.apiAdminAboutFloatingIconListGet(page, limit, opts).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **page** | **Number**| 页码 | 
 **limit** | **Number**| 每页数量 | 
 **orderBy** | **String**| 排序字段 | [optional] 
 **order** | **String**| 排序方式 | [optional] 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminAboutFloatingIconPost

> ApiAdminAboutFloatingIconPost200Response apiAdminAboutFloatingIconPost(data)

新增浮动图标

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoCreateAboutMeFloatingIconReq(); // DtoCreateAboutMeFloatingIconReq | 浮动图标
apiInstance.apiAdminAboutFloatingIconPost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoCreateAboutMeFloatingIconReq**](DtoCreateAboutMeFloatingIconReq.md)| 浮动图标 | 

### Return type

[**ApiAdminAboutFloatingIconPost200Response**](ApiAdminAboutFloatingIconPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminAboutHeroGet

> ApiAdminAboutHeroGet200Response apiAdminAboutHeroGet()

获取 Hero 配置

获取关于我页面 Hero 区配置

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.apiAdminAboutHeroGet().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

[**ApiAdminAboutHeroGet200Response**](ApiAdminAboutHeroGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminAboutHeroPut

> ApiAdminAboutHeroGet200Response apiAdminAboutHeroPut(data)

创建或更新 Hero 配置

不存在则创建，存在则更新

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoUpdateAboutMeHeroReq(); // DtoUpdateAboutMeHeroReq | Hero 配置
apiInstance.apiAdminAboutHeroPut(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoUpdateAboutMeHeroReq**](DtoUpdateAboutMeHeroReq.md)| Hero 配置 | 

### Return type

[**ApiAdminAboutHeroGet200Response**](ApiAdminAboutHeroGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminAboutProjectIdDelete

> UtilsResponse apiAdminAboutProjectIdDelete(id)



### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | ID
apiInstance.apiAdminAboutProjectIdDelete(id).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| ID | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*


## apiAdminAboutProjectIdGet

> ApiAdminAboutProjectPost200Response apiAdminAboutProjectIdGet(id)



### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | ID
apiInstance.apiAdminAboutProjectIdGet(id).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| ID | 

### Return type

[**ApiAdminAboutProjectPost200Response**](ApiAdminAboutProjectPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*


## apiAdminAboutProjectIdPut

> ApiAdminAboutProjectPost200Response apiAdminAboutProjectIdPut(id, data)



### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | ID
let data = new TxingAiApi.DtoUpdateAboutMeProjectReq(); // DtoUpdateAboutMeProjectReq | 项目
apiInstance.apiAdminAboutProjectIdPut(id, data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| ID | 
 **data** | [**DtoUpdateAboutMeProjectReq**](DtoUpdateAboutMeProjectReq.md)| 项目 | 

### Return type

[**ApiAdminAboutProjectPost200Response**](ApiAdminAboutProjectPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminAboutProjectListGet

> UtilsResponse apiAdminAboutProjectListGet(page, limit, opts)

精选作品列表

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let page = 56; // Number | 页码
let limit = 56; // Number | 每页数量
let opts = {
  'orderBy': "orderBy_example", // String | 排序字段
  'order': "order_example" // String | 排序方式
};
apiInstance.apiAdminAboutProjectListGet(page, limit, opts).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **page** | **Number**| 页码 | 
 **limit** | **Number**| 每页数量 | 
 **orderBy** | **String**| 排序字段 | [optional] 
 **order** | **String**| 排序方式 | [optional] 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminAboutProjectPost

> ApiAdminAboutProjectPost200Response apiAdminAboutProjectPost(data)



### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoCreateAboutMeProjectReq(); // DtoCreateAboutMeProjectReq | 项目
apiInstance.apiAdminAboutProjectPost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoCreateAboutMeProjectReq**](DtoCreateAboutMeProjectReq.md)| 项目 | 

### Return type

[**ApiAdminAboutProjectPost200Response**](ApiAdminAboutProjectPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminAboutReasonIdDelete

> UtilsResponse apiAdminAboutReasonIdDelete(id)



### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | ID
apiInstance.apiAdminAboutReasonIdDelete(id).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| ID | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*


## apiAdminAboutReasonIdPut

> ApiAdminAboutReasonPost200Response apiAdminAboutReasonIdPut(id, data)



### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | ID
let data = new TxingAiApi.DtoUpdateAboutMeReasonReq(); // DtoUpdateAboutMeReasonReq | 卡片内容
apiInstance.apiAdminAboutReasonIdPut(id, data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| ID | 
 **data** | [**DtoUpdateAboutMeReasonReq**](DtoUpdateAboutMeReasonReq.md)| 卡片内容 | 

### Return type

[**ApiAdminAboutReasonPost200Response**](ApiAdminAboutReasonPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminAboutReasonListGet

> UtilsResponse apiAdminAboutReasonListGet(page, limit, opts)

\&quot;为什么选择我\&quot;列表

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let page = 56; // Number | 页码
let limit = 56; // Number | 每页数量
let opts = {
  'orderBy': "orderBy_example", // String | 排序字段
  'order': "order_example" // String | 排序方式
};
apiInstance.apiAdminAboutReasonListGet(page, limit, opts).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **page** | **Number**| 页码 | 
 **limit** | **Number**| 每页数量 | 
 **orderBy** | **String**| 排序字段 | [optional] 
 **order** | **String**| 排序方式 | [optional] 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminAboutReasonPost

> ApiAdminAboutReasonPost200Response apiAdminAboutReasonPost(data)



### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoCreateAboutMeReasonReq(); // DtoCreateAboutMeReasonReq | 卡片内容
apiInstance.apiAdminAboutReasonPost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoCreateAboutMeReasonReq**](DtoCreateAboutMeReasonReq.md)| 卡片内容 | 

### Return type

[**ApiAdminAboutReasonPost200Response**](ApiAdminAboutReasonPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminAboutSkillIdDelete

> UtilsResponse apiAdminAboutSkillIdDelete(id)



### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | ID
apiInstance.apiAdminAboutSkillIdDelete(id).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| ID | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*


## apiAdminAboutSkillIdPut

> ApiAdminAboutSkillPost200Response apiAdminAboutSkillIdPut(id, data)



### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | ID
let data = new TxingAiApi.DtoUpdateAboutMeSkillReq(); // DtoUpdateAboutMeSkillReq | 技能
apiInstance.apiAdminAboutSkillIdPut(id, data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| ID | 
 **data** | [**DtoUpdateAboutMeSkillReq**](DtoUpdateAboutMeSkillReq.md)| 技能 | 

### Return type

[**ApiAdminAboutSkillPost200Response**](ApiAdminAboutSkillPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminAboutSkillListGet

> UtilsResponse apiAdminAboutSkillListGet(page, limit, opts)

核心能力列表

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let page = 56; // Number | 页码
let limit = 56; // Number | 每页数量
let opts = {
  'orderBy': "orderBy_example", // String | 排序字段
  'order': "order_example" // String | 排序方式
};
apiInstance.apiAdminAboutSkillListGet(page, limit, opts).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **page** | **Number**| 页码 | 
 **limit** | **Number**| 每页数量 | 
 **orderBy** | **String**| 排序字段 | [optional] 
 **order** | **String**| 排序方式 | [optional] 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminAboutSkillPost

> ApiAdminAboutSkillPost200Response apiAdminAboutSkillPost(data)



### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoCreateAboutMeSkillReq(); // DtoCreateAboutMeSkillReq | 技能
apiInstance.apiAdminAboutSkillPost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoCreateAboutMeSkillReq**](DtoCreateAboutMeSkillReq.md)| 技能 | 

### Return type

[**ApiAdminAboutSkillPost200Response**](ApiAdminAboutSkillPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminAboutTimelineIdDelete

> UtilsResponse apiAdminAboutTimelineIdDelete(id)



### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | ID
apiInstance.apiAdminAboutTimelineIdDelete(id).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| ID | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*


## apiAdminAboutTimelineIdPut

> ApiAdminAboutTimelinePost200Response apiAdminAboutTimelineIdPut(id, data)



### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | ID
let data = new TxingAiApi.DtoUpdateAboutMeTimelineReq(); // DtoUpdateAboutMeTimelineReq | 时间线
apiInstance.apiAdminAboutTimelineIdPut(id, data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| ID | 
 **data** | [**DtoUpdateAboutMeTimelineReq**](DtoUpdateAboutMeTimelineReq.md)| 时间线 | 

### Return type

[**ApiAdminAboutTimelinePost200Response**](ApiAdminAboutTimelinePost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminAboutTimelineListGet

> UtilsResponse apiAdminAboutTimelineListGet(page, limit, opts)

成长轨迹列表

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let page = 56; // Number | 页码
let limit = 56; // Number | 每页数量
let opts = {
  'orderBy': "orderBy_example", // String | 排序字段
  'order': "order_example" // String | 排序方式
};
apiInstance.apiAdminAboutTimelineListGet(page, limit, opts).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **page** | **Number**| 页码 | 
 **limit** | **Number**| 每页数量 | 
 **orderBy** | **String**| 排序字段 | [optional] 
 **order** | **String**| 排序方式 | [optional] 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminAboutTimelinePost

> ApiAdminAboutTimelinePost200Response apiAdminAboutTimelinePost(data)



### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoCreateAboutMeTimelineReq(); // DtoCreateAboutMeTimelineReq | 时间线
apiInstance.apiAdminAboutTimelinePost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoCreateAboutMeTimelineReq**](DtoCreateAboutMeTimelineReq.md)| 时间线 | 

### Return type

[**ApiAdminAboutTimelinePost200Response**](ApiAdminAboutTimelinePost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminBlogAiDraftFromWikiPost

> UtilsResponse apiAdminBlogAiDraftFromWikiPost(data)

从知识库生成博客初稿（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoBlogAIDraftReq(); // DtoBlogAIDraftReq | 知识库页面 ID
apiInstance.apiAdminBlogAiDraftFromWikiPost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoBlogAIDraftReq**](DtoBlogAIDraftReq.md)| 知识库页面 ID | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminBlogAiImageGeneratePost

> ApiAdminBlogAiImageGeneratePost200Response apiAdminBlogAiImageGeneratePost()

AI 配图生成（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.apiAdminBlogAiImageGeneratePost().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

[**ApiAdminBlogAiImageGeneratePost200Response**](ApiAdminBlogAiImageGeneratePost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminBlogAiImagePlanPost

> ApiAdminBlogAiImagePlanPost200Response apiAdminBlogAiImagePlanPost()

AI 配图计划（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.apiAdminBlogAiImagePlanPost().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

[**ApiAdminBlogAiImagePlanPost200Response**](ApiAdminBlogAiImagePlanPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminBlogAiImageQuotaGet

> ApiAdminBlogAiImageQuotaGet200Response apiAdminBlogAiImageQuotaGet()

AI 配图额度（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.apiAdminBlogAiImageQuotaGet().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

[**ApiAdminBlogAiImageQuotaGet200Response**](ApiAdminBlogAiImageQuotaGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminBlogAiImagesGet

> ApiAdminBlogAiImagesGet200Response apiAdminBlogAiImagesGet()

AI 配图记录（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.apiAdminBlogAiImagesGet().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

[**ApiAdminBlogAiImagesGet200Response**](ApiAdminBlogAiImagesGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminBlogAiImagesIdRegeneratePost

> ApiAdminBlogAiImageGeneratePost200Response apiAdminBlogAiImagesIdRegeneratePost(id)

AI 配图重生成（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 图片 ID
apiInstance.apiAdminBlogAiImagesIdRegeneratePost(id).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 图片 ID | 

### Return type

[**ApiAdminBlogAiImageGeneratePost200Response**](ApiAdminBlogAiImageGeneratePost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminBlogAiPolishPost

> UtilsResponse apiAdminBlogAiPolishPost(data)

润色文本（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoBlogAIPolishReq(); // DtoBlogAIPolishReq | 待润色文本
apiInstance.apiAdminBlogAiPolishPost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoBlogAIPolishReq**](DtoBlogAIPolishReq.md)| 待润色文本 | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminBlogAiProofreadPost

> ApiAdminBlogAiProofreadPost200Response apiAdminBlogAiProofreadPost(data)

AI 校对：检查错别字/语病/标点/用词（管理端）

返回以「原文逐字片段」为锚点的建议列表，前端定位后进入行内 diff 审阅；长文按段落分块逐块送检

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoBlogAIWritingReq(); // DtoBlogAIWritingReq | 标题与正文
apiInstance.apiAdminBlogAiProofreadPost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoBlogAIWritingReq**](DtoBlogAIWritingReq.md)| 标题与正文 | 

### Return type

[**ApiAdminBlogAiProofreadPost200Response**](ApiAdminBlogAiProofreadPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminBlogAiRewritePost

> UtilsResponse apiAdminBlogAiRewritePost(data)

改写选中文本（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoBlogAIRewriteReq(); // DtoBlogAIRewriteReq | 选中文本与修改要求
apiInstance.apiAdminBlogAiRewritePost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoBlogAIRewriteReq**](DtoBlogAIRewriteReq.md)| 选中文本与修改要求 | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminBlogAiSummaryPost

> UtilsResponse apiAdminBlogAiSummaryPost(data)

生成文章摘要（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoBlogAIWritingReq(); // DtoBlogAIWritingReq | 标题与正文
apiInstance.apiAdminBlogAiSummaryPost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoBlogAIWritingReq**](DtoBlogAIWritingReq.md)| 标题与正文 | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminBlogAiTagsPost

> UtilsResponse apiAdminBlogAiTagsPost(data)

生成文章标签（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoBlogAIWritingReq(); // DtoBlogAIWritingReq | 标题与正文
apiInstance.apiAdminBlogAiTagsPost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoBlogAIWritingReq**](DtoBlogAIWritingReq.md)| 标题与正文 | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminBlogAiTitlesPost

> UtilsResponse apiAdminBlogAiTitlesPost(data)

生成文章标题候选（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoBlogAIWritingReq(); // DtoBlogAIWritingReq | 正文
apiInstance.apiAdminBlogAiTitlesPost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoBlogAIWritingReq**](DtoBlogAIWritingReq.md)| 正文 | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminBlogArticlesGet

> UtilsResponse apiAdminBlogArticlesGet(opts)

文章列表（管理端）

每条记录额外返回 ingest（知识库汇入状态，由 wiki_sources/wiki_pages 推导）；公开列表不返回该字段

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let opts = {
  'page': 56, // Number | 页码
  'pageSize': 56, // Number | 每页数量
  'status': "status_example", // String | draft/published/archived
  'keyword': "keyword_example" // String | 标题或 slug 关键词
};
apiInstance.apiAdminBlogArticlesGet(opts).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **page** | **Number**| 页码 | [optional] 
 **pageSize** | **Number**| 每页数量 | [optional] 
 **status** | **String**| draft/published/archived | [optional] 
 **keyword** | **String**| 标题或 slug 关键词 | [optional] 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminBlogArticlesIdDelete

> UtilsResponse apiAdminBlogArticlesIdDelete(id)

删除文章（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 文章 ID
apiInstance.apiAdminBlogArticlesIdDelete(id).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 文章 ID | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminBlogArticlesIdGet

> ApiAdminBlogArticlesPost200Response apiAdminBlogArticlesIdGet(id)

文章详情（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 文章 ID
apiInstance.apiAdminBlogArticlesIdGet(id).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 文章 ID | 

### Return type

[**ApiAdminBlogArticlesPost200Response**](ApiAdminBlogArticlesPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminBlogArticlesIdIngestWikiPost

> UtilsResponse apiAdminBlogArticlesIdIngestWikiPost(id)

汇入知识库（管理端）

仅已发布、公开且开启 allowIngest 的文章可汇入；内容未变化时跳过

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 文章 ID
apiInstance.apiAdminBlogArticlesIdIngestWikiPost(id).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 文章 ID | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminBlogArticlesIdPublishPost

> ApiAdminBlogArticlesPost200Response apiAdminBlogArticlesIdPublishPost(id)

发布文章（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 文章 ID
apiInstance.apiAdminBlogArticlesIdPublishPost(id).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 文章 ID | 

### Return type

[**ApiAdminBlogArticlesPost200Response**](ApiAdminBlogArticlesPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminBlogArticlesIdPut

> ApiAdminBlogArticlesPost200Response apiAdminBlogArticlesIdPut(id, data)

更新文章（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 文章 ID
let data = new TxingAiApi.DtoBlogSaveReq(); // DtoBlogSaveReq | 文章内容
apiInstance.apiAdminBlogArticlesIdPut(id, data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 文章 ID | 
 **data** | [**DtoBlogSaveReq**](DtoBlogSaveReq.md)| 文章内容 | 

### Return type

[**ApiAdminBlogArticlesPost200Response**](ApiAdminBlogArticlesPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminBlogArticlesIdUnpublishPost

> ApiAdminBlogArticlesPost200Response apiAdminBlogArticlesIdUnpublishPost(id)

下线文章（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 文章 ID
apiInstance.apiAdminBlogArticlesIdUnpublishPost(id).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 文章 ID | 

### Return type

[**ApiAdminBlogArticlesPost200Response**](ApiAdminBlogArticlesPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminBlogArticlesIdVersionsGet

> ApiAdminBlogArticlesIdVersionsGet200Response apiAdminBlogArticlesIdVersionsGet(id)

文章发布快照列表（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 文章 ID
apiInstance.apiAdminBlogArticlesIdVersionsGet(id).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 文章 ID | 

### Return type

[**ApiAdminBlogArticlesIdVersionsGet200Response**](ApiAdminBlogArticlesIdVersionsGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminBlogArticlesIdVersionsVersionIdGet

> ApiAdminBlogArticlesIdVersionsVersionIdGet200Response apiAdminBlogArticlesIdVersionsVersionIdGet(id, versionId)

文章发布快照详情（管理端）

返回指定快照的标题、摘要与正文；versionId 必须属于该文章

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 文章 ID
let versionId = 56; // Number | 快照 ID
apiInstance.apiAdminBlogArticlesIdVersionsVersionIdGet(id, versionId).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 文章 ID | 
 **versionId** | **Number**| 快照 ID | 

### Return type

[**ApiAdminBlogArticlesIdVersionsVersionIdGet200Response**](ApiAdminBlogArticlesIdVersionsVersionIdGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminBlogArticlesIdVersionsVersionIdRestorePost

> ApiAdminBlogArticlesPost200Response apiAdminBlogArticlesIdVersionsVersionIdRestorePost(id, versionId)

恢复文章快照（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 文章 ID
let versionId = 56; // Number | 快照 ID
apiInstance.apiAdminBlogArticlesIdVersionsVersionIdRestorePost(id, versionId).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 文章 ID | 
 **versionId** | **Number**| 快照 ID | 

### Return type

[**ApiAdminBlogArticlesPost200Response**](ApiAdminBlogArticlesPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminBlogArticlesPost

> ApiAdminBlogArticlesPost200Response apiAdminBlogArticlesPost(data)

新建文章（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoBlogSaveReq(); // DtoBlogSaveReq | 文章内容
apiInstance.apiAdminBlogArticlesPost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoBlogSaveReq**](DtoBlogSaveReq.md)| 文章内容 | 

### Return type

[**ApiAdminBlogArticlesPost200Response**](ApiAdminBlogArticlesPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminBlogByWikiSlugGet

> UtilsResponse apiAdminBlogByWikiSlugGet(slug)

知识页相关文章（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let slug = "slug_example"; // String | 知识页 slug
apiInstance.apiAdminBlogByWikiSlugGet(slug).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **slug** | **String**| 知识页 slug | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminBlogHotspotItemsGet

> UtilsResponse apiAdminBlogHotspotItemsGet(opts)

热点条目（管理端）

含已归档条目，data 为 page.PageVo[vo.HotspotItemVO]；支持领域/类型/状态筛选

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let opts = {
  'page': 56, // Number | 页码
  'pageSize': 56, // Number | 每页数量
  'domain': "domain_example", // String | 领域 key
  'kind': "kind_example", // String | news/project
  'status': "status_example" // String | active/archived
};
apiInstance.apiAdminBlogHotspotItemsGet(opts).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **page** | **Number**| 页码 | [optional] 
 **pageSize** | **Number**| 每页数量 | [optional] 
 **domain** | **String**| 领域 key | [optional] 
 **kind** | **String**| news/project | [optional] 
 **status** | **String**| active/archived | [optional] 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminBlogHotspotRunPost

> ApiAdminBlogHotspotRunPost200Response apiAdminBlogHotspotRunPost()

立即生成今日热点日报（管理端）

异步执行并返回 runId，前端轮询 runs 接口刷新；已有任务在运行时报错

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.apiAdminBlogHotspotRunPost().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

[**ApiAdminBlogHotspotRunPost200Response**](ApiAdminBlogHotspotRunPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminBlogHotspotRunsGet

> UtilsResponse apiAdminBlogHotspotRunsGet(opts)

热点运行记录（管理端）

按日期倒序，data 为 page.PageVo[vo.HotspotRunVO]；estCostYuan 为字符串展示值（元）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let opts = {
  'page': 56, // Number | 页码
  'pageSize': 56 // Number | 每页数量
};
apiInstance.apiAdminBlogHotspotRunsGet(opts).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **page** | **Number**| 页码 | [optional] 
 **pageSize** | **Number**| 每页数量 | [optional] 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminBlogHotspotSettingsGet

> ApiAdminBlogHotspotSettingsGet200Response apiAdminBlogHotspotSettingsGet()

热点采集设置（管理端）

单行配置；已配置过 API Key 时 providerKeySet&#x3D;true，接口绝不回传 Key 原文

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.apiAdminBlogHotspotSettingsGet().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

[**ApiAdminBlogHotspotSettingsGet200Response**](ApiAdminBlogHotspotSettingsGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminBlogHotspotSettingsPut

> ApiAdminBlogHotspotSettingsGet200Response apiAdminBlogHotspotSettingsPut(data)

保存热点采集设置（管理端）

providerKey 非空才更新密钥；执行时间须为 HH:MM；provider&#x3D;deepseek 时必须已配置 Key

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoHotspotSettingsReq(); // DtoHotspotSettingsReq | 采集设置
apiInstance.apiAdminBlogHotspotSettingsPut(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoHotspotSettingsReq**](DtoHotspotSettingsReq.md)| 采集设置 | 

### Return type

[**ApiAdminBlogHotspotSettingsGet200Response**](ApiAdminBlogHotspotSettingsGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminBlogHotspotStatusGet

> ApiAdminBlogHotspotStatusGet200Response apiAdminBlogHotspotStatusGet()

热点运行状态（管理端）

返回 todayStatus/lastStatus/running，菜单红点用

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.apiAdminBlogHotspotStatusGet().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

[**ApiAdminBlogHotspotStatusGet200Response**](ApiAdminBlogHotspotStatusGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminBlogMediaGet

> ApiAdminBlogMediaGet200Response apiAdminBlogMediaGet(opts)

图片库列表（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let opts = {
  'prefix': "prefix_example", // String | 目录前缀：blog/ media/ image/
  'marker': "marker_example", // String | 续页游标
  'limit': 56 // Number | 数量，默认 48，最大 96
};
apiInstance.apiAdminBlogMediaGet(opts).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **prefix** | **String**| 目录前缀：blog/ media/ image/ | [optional] 
 **marker** | **String**| 续页游标 | [optional] 
 **limit** | **Number**| 数量，默认 48，最大 96 | [optional] 

### Return type

[**ApiAdminBlogMediaGet200Response**](ApiAdminBlogMediaGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminBlogQuestionsDraftPost

> ApiAdminBlogQuestionsDraftPost200Response apiAdminBlogQuestionsDraftPost()

提问转知识页草稿（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.apiAdminBlogQuestionsDraftPost().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

[**ApiAdminBlogQuestionsDraftPost200Response**](ApiAdminBlogQuestionsDraftPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminBlogQuestionsGet

> ApiAdminBlogQuestionsGet200Response apiAdminBlogQuestionsGet(opts)

读者高频提问（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let opts = {
  'days': 56, // Number | 统计天数，默认 90
  'limit': 56 // Number | 返回数量，默认 20
};
apiInstance.apiAdminBlogQuestionsGet(opts).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **days** | **Number**| 统计天数，默认 90 | [optional] 
 **limit** | **Number**| 返回数量，默认 20 | [optional] 

### Return type

[**ApiAdminBlogQuestionsGet200Response**](ApiAdminBlogQuestionsGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminBlogSeriesGet

> ApiAdminBlogSeriesGet200Response apiAdminBlogSeriesGet()

系列列表（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.apiAdminBlogSeriesGet().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

[**ApiAdminBlogSeriesGet200Response**](ApiAdminBlogSeriesGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminBlogSeriesIdArticlesGet

> ApiAdminBlogSeriesIdArticlesGet200Response apiAdminBlogSeriesIdArticlesGet(id)

系列内文章（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 系列 ID
apiInstance.apiAdminBlogSeriesIdArticlesGet(id).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 系列 ID | 

### Return type

[**ApiAdminBlogSeriesIdArticlesGet200Response**](ApiAdminBlogSeriesIdArticlesGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminBlogSeriesIdDelete

> UtilsResponse apiAdminBlogSeriesIdDelete(id)

删除系列（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 系列 ID
apiInstance.apiAdminBlogSeriesIdDelete(id).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 系列 ID | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminBlogSeriesIdOrderPut

> UtilsResponse apiAdminBlogSeriesIdOrderPut(id, data)

系列内排序（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 系列 ID
let data = new TxingAiApi.DtoBlogSeriesOrderReq(); // DtoBlogSeriesOrderReq | 文章排序
apiInstance.apiAdminBlogSeriesIdOrderPut(id, data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 系列 ID | 
 **data** | [**DtoBlogSeriesOrderReq**](DtoBlogSeriesOrderReq.md)| 文章排序 | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminBlogSeriesIdPut

> ApiAdminBlogSeriesPost200Response apiAdminBlogSeriesIdPut(id, data)

更新系列（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 系列 ID
let data = new TxingAiApi.DtoBlogSeriesSaveReq(); // DtoBlogSeriesSaveReq | 系列信息
apiInstance.apiAdminBlogSeriesIdPut(id, data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 系列 ID | 
 **data** | [**DtoBlogSeriesSaveReq**](DtoBlogSeriesSaveReq.md)| 系列信息 | 

### Return type

[**ApiAdminBlogSeriesPost200Response**](ApiAdminBlogSeriesPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminBlogSeriesPost

> ApiAdminBlogSeriesPost200Response apiAdminBlogSeriesPost(data)

新建系列（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoBlogSeriesSaveReq(); // DtoBlogSeriesSaveReq | 系列信息
apiInstance.apiAdminBlogSeriesPost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoBlogSeriesSaveReq**](DtoBlogSeriesSaveReq.md)| 系列信息 | 

### Return type

[**ApiAdminBlogSeriesPost200Response**](ApiAdminBlogSeriesPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminBlogStatsArticlesGet

> ApiAdminBlogStatsArticlesGet200Response apiAdminBlogStatsArticlesGet(opts)

文章阅读排行（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let opts = {
  'limit': 56 // Number | 数量，默认 10
};
apiInstance.apiAdminBlogStatsArticlesGet(opts).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **limit** | **Number**| 数量，默认 10 | [optional] 

### Return type

[**ApiAdminBlogStatsArticlesGet200Response**](ApiAdminBlogStatsArticlesGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminBlogStatsOverviewGet

> ApiAdminBlogStatsOverviewGet200Response apiAdminBlogStatsOverviewGet()

博客总览统计（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.apiAdminBlogStatsOverviewGet().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

[**ApiAdminBlogStatsOverviewGet200Response**](ApiAdminBlogStatsOverviewGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminBlogStatsViewsTrendGet

> ApiAdminBlogStatsViewsTrendGet200Response apiAdminBlogStatsViewsTrendGet(opts)

每日阅读趋势（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let opts = {
  'days': 56 // Number | 天数，默认 30，最大 180
};
apiInstance.apiAdminBlogStatsViewsTrendGet(opts).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **days** | **Number**| 天数，默认 30，最大 180 | [optional] 

### Return type

[**ApiAdminBlogStatsViewsTrendGet200Response**](ApiAdminBlogStatsViewsTrendGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminBlogSyncAgentTokensGet

> ApiAdminBlogSyncAgentTokensGet200Response apiAdminBlogSyncAgentTokensGet()

扩展接入令牌列表（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.apiAdminBlogSyncAgentTokensGet().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

[**ApiAdminBlogSyncAgentTokensGet200Response**](ApiAdminBlogSyncAgentTokensGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminBlogSyncAgentTokensIdDelete

> UtilsResponse apiAdminBlogSyncAgentTokensIdDelete(id)

吊销扩展接入令牌（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 令牌ID
apiInstance.apiAdminBlogSyncAgentTokensIdDelete(id).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 令牌ID | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminBlogSyncAgentTokensPost

> ApiAdminBlogSyncAgentTokensPost200Response apiAdminBlogSyncAgentTokensPost(opts)

生成浏览器扩展接入令牌（管理端）

令牌只允许写入平台凭据，可随时吊销；明文仅返回一次

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let opts = {
  'data': new TxingAiApi.DtoSyncAgentTokenReq() // DtoSyncAgentTokenReq | 备注
};
apiInstance.apiAdminBlogSyncAgentTokensPost(opts).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoSyncAgentTokenReq**](DtoSyncAgentTokenReq.md)| 备注 | [optional] 

### Return type

[**ApiAdminBlogSyncAgentTokensPost200Response**](ApiAdminBlogSyncAgentTokensPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminBlogSyncArticlesBulkPost

> ApiAdminBlogSyncArticlesBulkPost200Response apiAdminBlogSyncArticlesBulkPost(data)

批量推送文章到第三方平台（管理端）

逐篇推送（默认草稿），单篇失败不影响其它；已推送过的更新同一草稿

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoArticleIDsReq(); // DtoArticleIDsReq | 文章 ID 列表与平台
apiInstance.apiAdminBlogSyncArticlesBulkPost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoArticleIDsReq**](DtoArticleIDsReq.md)| 文章 ID 列表与平台 | 

### Return type

[**ApiAdminBlogSyncArticlesBulkPost200Response**](ApiAdminBlogSyncArticlesBulkPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminBlogSyncArticlesIdGet

> ApiAdminBlogSyncArticlesIdGet200Response apiAdminBlogSyncArticlesIdGet(id)

文章同步记录（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 文章ID
apiInstance.apiAdminBlogSyncArticlesIdGet(id).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 文章ID | 

### Return type

[**ApiAdminBlogSyncArticlesIdGet200Response**](ApiAdminBlogSyncArticlesIdGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminBlogSyncArticlesIdPlatformPost

> ApiAdminBlogSyncArticlesIdPlatformPost200Response apiAdminBlogSyncArticlesIdPlatformPost(id, platform, opts)

推送文章到同步平台（管理端）

默认推送为平台草稿（mode&#x3D;draft）；重复推送更新同一篇平台草稿，不产生重复文章

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 文章ID
let platform = "platform_example"; // String | 平台标识
let opts = {
  'data': new TxingAiApi.DtoSyncPushReq() // DtoSyncPushReq | 推送选项
};
apiInstance.apiAdminBlogSyncArticlesIdPlatformPost(id, platform, opts).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 文章ID | 
 **platform** | **String**| 平台标识 | 
 **data** | [**DtoSyncPushReq**](DtoSyncPushReq.md)| 推送选项 | [optional] 

### Return type

[**ApiAdminBlogSyncArticlesIdPlatformPost200Response**](ApiAdminBlogSyncArticlesIdPlatformPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminBlogSyncArticlesMetricsPost

> ApiAdminBlogSyncArticlesMetricsPost200Response apiAdminBlogSyncArticlesMetricsPost(data)

文章的平台同步状态与数据（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoArticleIDsReq(); // DtoArticleIDsReq | 文章 ID 列表与平台
apiInstance.apiAdminBlogSyncArticlesMetricsPost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoArticleIDsReq**](DtoArticleIDsReq.md)| 文章 ID 列表与平台 | 

### Return type

[**ApiAdminBlogSyncArticlesMetricsPost200Response**](ApiAdminBlogSyncArticlesMetricsPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminBlogSyncPlatformsGet

> ApiAdminBlogSyncPlatformsGet200Response apiAdminBlogSyncPlatformsGet()

同步平台列表（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.apiAdminBlogSyncPlatformsGet().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

[**ApiAdminBlogSyncPlatformsGet200Response**](ApiAdminBlogSyncPlatformsGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminBlogSyncPlatformsPlatformArticlesGet

> ApiAdminBlogSyncPlatformsPlatformArticlesGet200Response apiAdminBlogSyncPlatformsPlatformArticlesGet(platform, opts)

列出第三方平台我的文章（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let platform = "platform_example"; // String | 平台标识
let opts = {
  'cursor': "cursor_example", // String | 分页游标
  'limit': 56 // Number | 每页数量（≤50）
};
apiInstance.apiAdminBlogSyncPlatformsPlatformArticlesGet(platform, opts).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **platform** | **String**| 平台标识 | 
 **cursor** | **String**| 分页游标 | [optional] 
 **limit** | **Number**| 每页数量（≤50） | [optional] 

### Return type

[**ApiAdminBlogSyncPlatformsPlatformArticlesGet200Response**](ApiAdminBlogSyncPlatformsPlatformArticlesGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminBlogSyncPlatformsPlatformCredentialDelete

> UtilsResponse apiAdminBlogSyncPlatformsPlatformCredentialDelete(platform)

移除同步平台凭据（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let platform = "platform_example"; // String | 平台标识
apiInstance.apiAdminBlogSyncPlatformsPlatformCredentialDelete(platform).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **platform** | **String**| 平台标识 | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminBlogSyncPlatformsPlatformCredentialPut

> ApiAdminBlogSyncPlatformsPlatformCredentialPut200Response apiAdminBlogSyncPlatformsPlatformCredentialPut(platform, data)

保存同步平台凭据（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let platform = "platform_example"; // String | 平台标识
let data = new TxingAiApi.DtoSyncCredentialReq(); // DtoSyncCredentialReq | 凭据原文（掘金为整串 Cookie）
apiInstance.apiAdminBlogSyncPlatformsPlatformCredentialPut(platform, data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **platform** | **String**| 平台标识 | 
 **data** | [**DtoSyncCredentialReq**](DtoSyncCredentialReq.md)| 凭据原文（掘金为整串 Cookie） | 

### Return type

[**ApiAdminBlogSyncPlatformsPlatformCredentialPut200Response**](ApiAdminBlogSyncPlatformsPlatformCredentialPut200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminBlogSyncPlatformsPlatformDashboardGet

> ApiAdminBlogSyncPlatformsPlatformDashboardGet200Response apiAdminBlogSyncPlatformsPlatformDashboardGet(platform, opts)

第三方平台数据看板（管理端）

平台文章总数、总阅读/点赞/评论/收藏、Top10、同步覆盖率与每日趋势（每日快照）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let platform = "platform_example"; // String | 平台标识
let opts = {
  'days': 56, // Number | 趋势天数（默认30）
  'refresh': 56 // Number | 1=强制刷新平台数据
};
apiInstance.apiAdminBlogSyncPlatformsPlatformDashboardGet(platform, opts).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **platform** | **String**| 平台标识 | 
 **days** | **Number**| 趋势天数（默认30） | [optional] 
 **refresh** | **Number**| 1&#x3D;强制刷新平台数据 | [optional] 

### Return type

[**ApiAdminBlogSyncPlatformsPlatformDashboardGet200Response**](ApiAdminBlogSyncPlatformsPlatformDashboardGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminBlogSyncPlatformsPlatformImportPost

> ApiAdminBlogSyncPlatformsPlatformImportPost200Response apiAdminBlogSyncPlatformsPlatformImportPost(platform, data)

从第三方平台导入文章（管理端）

勾选导入（articleIds）或全量导入（all&#x3D;true）；按平台文章 ID 去重，已存在自动跳过

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let platform = "platform_example"; // String | 平台标识
let data = new TxingAiApi.DtoSyncImportReq(); // DtoSyncImportReq | 导入选项
apiInstance.apiAdminBlogSyncPlatformsPlatformImportPost(platform, data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **platform** | **String**| 平台标识 | 
 **data** | [**DtoSyncImportReq**](DtoSyncImportReq.md)| 导入选项 | 

### Return type

[**ApiAdminBlogSyncPlatformsPlatformImportPost200Response**](ApiAdminBlogSyncPlatformsPlatformImportPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminBlogSyncPlatformsPlatformTagsGet

> UtilsResponse apiAdminBlogSyncPlatformsPlatformTagsGet(platform, opts)

搜索第三方平台标签（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let platform = "platform_example"; // String | 平台标识
let opts = {
  'keyword': "keyword_example" // String | 关键词
};
apiInstance.apiAdminBlogSyncPlatformsPlatformTagsGet(platform, opts).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **platform** | **String**| 平台标识 | 
 **keyword** | **String**| 关键词 | [optional] 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminBlogSyncPlatformsPlatformTaxonomyGet

> UtilsResponse apiAdminBlogSyncPlatformsPlatformTaxonomyGet(platform)

平台分类与标签（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let platform = "platform_example"; // String | 平台标识
apiInstance.apiAdminBlogSyncPlatformsPlatformTaxonomyGet(platform).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **platform** | **String**| 平台标识 | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminBlogSyncPlatformsPlatformVerifyPost

> UtilsResponse apiAdminBlogSyncPlatformsPlatformVerifyPost(platform, opts)

验证同步平台凭据（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let platform = "platform_example"; // String | 平台标识
let opts = {
  'data': new TxingAiApi.DtoSyncCredentialReq() // DtoSyncCredentialReq | 可选：待验证的凭据
};
apiInstance.apiAdminBlogSyncPlatformsPlatformVerifyPost(platform, opts).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **platform** | **String**| 平台标识 | 
 **data** | [**DtoSyncCredentialReq**](DtoSyncCredentialReq.md)| 可选：待验证的凭据 | [optional] 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminBlogThemesAiPost

> ApiAdminBlogThemesAiPost200Response apiAdminBlogThemesAiPost()

AI 生成自定义主题（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.apiAdminBlogThemesAiPost().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

[**ApiAdminBlogThemesAiPost200Response**](ApiAdminBlogThemesAiPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminBlogThemesGet

> ApiAdminBlogThemesGet200Response apiAdminBlogThemesGet()

自定义主题列表（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.apiAdminBlogThemesGet().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

[**ApiAdminBlogThemesGet200Response**](ApiAdminBlogThemesGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminBlogThemesIdDelete

> UtilsResponse apiAdminBlogThemesIdDelete(id)

删除自定义主题（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 主题 ID
apiInstance.apiAdminBlogThemesIdDelete(id).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 主题 ID | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminBlogThemesIdPut

> ApiAdminBlogThemesPost200Response apiAdminBlogThemesIdPut(id, data)

更新自定义主题（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 主题 ID
let data = new TxingAiApi.DtoBlogThemeSaveReq(); // DtoBlogThemeSaveReq | 主题信息
apiInstance.apiAdminBlogThemesIdPut(id, data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 主题 ID | 
 **data** | [**DtoBlogThemeSaveReq**](DtoBlogThemeSaveReq.md)| 主题信息 | 

### Return type

[**ApiAdminBlogThemesPost200Response**](ApiAdminBlogThemesPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminBlogThemesPost

> ApiAdminBlogThemesPost200Response apiAdminBlogThemesPost(data)

新建自定义主题（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoBlogThemeSaveReq(); // DtoBlogThemeSaveReq | 主题信息
apiInstance.apiAdminBlogThemesPost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoBlogThemeSaveReq**](DtoBlogThemeSaveReq.md)| 主题信息 | 

### Return type

[**ApiAdminBlogThemesPost200Response**](ApiAdminBlogThemesPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminChannelIdDelete

> UtilsResponse apiAdminChannelIdDelete(id)

删除渠道

删除指定渠道

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 渠道ID
apiInstance.apiAdminChannelIdDelete(id).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 渠道ID | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminChannelIdGet

> ApiAdminChannelPost200Response apiAdminChannelIdGet(id)

获取渠道详情

获取指定渠道的详细信息

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 渠道ID
apiInstance.apiAdminChannelIdGet(id).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 渠道ID | 

### Return type

[**ApiAdminChannelPost200Response**](ApiAdminChannelPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminChannelIdPut

> ApiAdminChannelPost200Response apiAdminChannelIdPut(id, data)

更新渠道

更新渠道信息

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 渠道ID
let data = new TxingAiApi.DtoUpdateChannelReq(); // DtoUpdateChannelReq | 渠道信息
apiInstance.apiAdminChannelIdPut(id, data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 渠道ID | 
 **data** | [**DtoUpdateChannelReq**](DtoUpdateChannelReq.md)| 渠道信息 | 

### Return type

[**ApiAdminChannelPost200Response**](ApiAdminChannelPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminChannelListGet

> UtilsResponse apiAdminChannelListGet(page, limit, opts)

获取渠道列表

获取渠道列表，支持分页

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let page = 56; // Number | 页码
let limit = 56; // Number | 每页数量
let opts = {
  'orderBy': "orderBy_example", // String | 排序字段
  'order': "order_example", // String | 排序方式(asc/desc)
  'type': "type_example", // String | 渠道类型
  'status': true, // Boolean | 状态
  'name': "name_example" // String | 渠道名称
};
apiInstance.apiAdminChannelListGet(page, limit, opts).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **page** | **Number**| 页码 | 
 **limit** | **Number**| 每页数量 | 
 **orderBy** | **String**| 排序字段 | [optional] 
 **order** | **String**| 排序方式(asc/desc) | [optional] 
 **type** | **String**| 渠道类型 | [optional] 
 **status** | **Boolean**| 状态 | [optional] 
 **name** | **String**| 渠道名称 | [optional] 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminChannelPost

> ApiAdminChannelPost200Response apiAdminChannelPost(data)

创建渠道

创建新的渠道

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoCreateChannelReq(); // DtoCreateChannelReq | 渠道信息
apiInstance.apiAdminChannelPost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoCreateChannelReq**](DtoCreateChannelReq.md)| 渠道信息 | 

### Return type

[**ApiAdminChannelPost200Response**](ApiAdminChannelPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminDashboardActivitiesGet

> ApiAdminDashboardActivitiesGet200Response apiAdminDashboardActivitiesGet(opts)

最近活动

最近的会话创建与工作流执行（按时间倒序）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let opts = {
  'limit': 20 // Number | 返回条数（默认 20）
};
apiInstance.apiAdminDashboardActivitiesGet(opts).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **limit** | **Number**| 返回条数（默认 20） | [optional] [default to 20]

### Return type

[**ApiAdminDashboardActivitiesGet200Response**](ApiAdminDashboardActivitiesGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminDashboardAssistantUsageGet

> ApiAdminDashboardAssistantUsageGet200Response apiAdminDashboardAssistantUsageGet(opts)

助手使用排行

近 N 天预设（助手）会话数 TOP N

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let opts = {
  'days': 30, // Number | 统计天数（默认 30）
  'limit': 10 // Number | 返回条数（默认 10）
};
apiInstance.apiAdminDashboardAssistantUsageGet(opts).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **days** | **Number**| 统计天数（默认 30） | [optional] [default to 30]
 **limit** | **Number**| 返回条数（默认 10） | [optional] [default to 10]

### Return type

[**ApiAdminDashboardAssistantUsageGet200Response**](ApiAdminDashboardAssistantUsageGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminDashboardChannelUsageGet

> ApiAdminDashboardChannelUsageGet200Response apiAdminDashboardChannelUsageGet()

LLM 渠道用量

按渠道聚合的 LLM 请求数/错误率/延迟（进程内口径，自启动起）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.apiAdminDashboardChannelUsageGet().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

[**ApiAdminDashboardChannelUsageGet200Response**](ApiAdminDashboardChannelUsageGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminDashboardModelUsageGet

> ApiAdminDashboardAssistantUsageGet200Response apiAdminDashboardModelUsageGet(opts)

模型使用占比

近 N 天按模型聚合的会话数占比

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let opts = {
  'days': 30 // Number | 统计天数（默认 30）
};
apiInstance.apiAdminDashboardModelUsageGet(opts).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **days** | **Number**| 统计天数（默认 30） | [optional] [default to 30]

### Return type

[**ApiAdminDashboardAssistantUsageGet200Response**](ApiAdminDashboardAssistantUsageGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminDashboardOverviewGet

> ApiAdminDashboardOverviewGet200Response apiAdminDashboardOverviewGet()

控制台总览

统计卡片：今日对话数/今日活跃用户（DB 口径，对比昨日同期）+ LLM 平均响应/Token 消耗（进程内运行时指标口径）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.apiAdminDashboardOverviewGet().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

[**ApiAdminDashboardOverviewGet200Response**](ApiAdminDashboardOverviewGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminDashboardTimeseriesGet

> ApiAdminDashboardTimeseriesGet200Response apiAdminDashboardTimeseriesGet(opts)

运行时监控时序

进程内运行时指标时序：metric&#x3D;http（QPM/时延）| runtime（协程/内存）| llm（QPM/时延/TTFT/Token）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let opts = {
  'metric': "'http'", // String | http | runtime | llm（默认 http）
  'window': "'1h'" // String | 1h | 6h | 24h（默认 1h）
};
apiInstance.apiAdminDashboardTimeseriesGet(opts).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **metric** | **String**| http | runtime | llm（默认 http） | [optional] [default to &#39;http&#39;]
 **window** | **String**| 1h | 6h | 24h（默认 1h） | [optional] [default to &#39;1h&#39;]

### Return type

[**ApiAdminDashboardTimeseriesGet200Response**](ApiAdminDashboardTimeseriesGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminDashboardTrendsGet

> ApiAdminDashboardTrendsGet200Response apiAdminDashboardTrendsGet(opts)

对话趋势

按日（range&#x3D;365 时按月）聚合的对话数与活跃用户数

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let opts = {
  'range': 7 // Number | 天数：7/30/365（默认 7）
};
apiInstance.apiAdminDashboardTrendsGet(opts).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **range** | **Number**| 天数：7/30/365（默认 7） | [optional] [default to 7]

### Return type

[**ApiAdminDashboardTrendsGet200Response**](ApiAdminDashboardTrendsGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminModelIdDelete

> UtilsResponse apiAdminModelIdDelete(id)

删除模型

删除指定模型

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 模型ID
apiInstance.apiAdminModelIdDelete(id).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 模型ID | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminModelIdPut

> ApiAdminModelPost200Response apiAdminModelIdPut(id, data)

更新模型

更新模型信息

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 模型ID
let data = new TxingAiApi.DtoUpdateModelReq(); // DtoUpdateModelReq | 模型信息
apiInstance.apiAdminModelIdPut(id, data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 模型ID | 
 **data** | [**DtoUpdateModelReq**](DtoUpdateModelReq.md)| 模型信息 | 

### Return type

[**ApiAdminModelPost200Response**](ApiAdminModelPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminModelPost

> ApiAdminModelPost200Response apiAdminModelPost(data)

创建模型

创建新的模型

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoCreateModelReq(); // DtoCreateModelReq | 模型信息
apiInstance.apiAdminModelPost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoCreateModelReq**](DtoCreateModelReq.md)| 模型信息 | 

### Return type

[**ApiAdminModelPost200Response**](ApiAdminModelPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminOpsAgentInteractionsIdRespondPost

> UtilsResponse apiAdminOpsAgentInteractionsIdRespondPost(id, data)

响应运营 Agent 统一交互

处理 Agent 生成的统一提问或确认卡片：answer 回答提问；cancel 取消；confirm 由服务端校验风险策略后执行已注册写操作。 写操作只有通过此接口并由用户确认后才会执行，模型无法绕过确认直接写库。

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 交互ID
let data = new TxingAiApi.DtoOpsInteractionRespondReq(); // DtoOpsInteractionRespondReq | 响应内容
apiInstance.apiAdminOpsAgentInteractionsIdRespondPost(id, data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 交互ID | 
 **data** | [**DtoOpsInteractionRespondReq**](DtoOpsInteractionRespondReq.md)| 响应内容 | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminOpsBlogPublishIngestConfirmDraftsPost

> ApiAdminOpsBlogPublishIngestConfirmDraftsPost200Response apiAdminOpsBlogPublishIngestConfirmDraftsPost(data)

运营助手：确认文章汇入生成的知识页草稿

仅确认这些文章最新 wiki source 产出的草稿（source_refs 包含该 sourceId），不会触碰知识库内其他草稿

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = {key: null}; // Object | 目标文章 ID
apiInstance.apiAdminOpsBlogPublishIngestConfirmDraftsPost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | **Object**| 目标文章 ID | 

### Return type

[**ApiAdminOpsBlogPublishIngestConfirmDraftsPost200Response**](ApiAdminOpsBlogPublishIngestConfirmDraftsPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminOpsBlogPublishIngestPost

> ApiAdminOpsBlogPublishIngestPost200Response apiAdminOpsBlogPublishIngestPost(data)

运营助手：批量发布文章并汇入知识库

管理员在确认卡片确认后调用：逐篇开启 allow_ingest、发布未发布文章、登记 wiki source 并触发异步编译。编译完成后由前端轮询状态接口，需要时再调用确认草稿接口

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = {key: null}; // Object | 目标文章 ID
apiInstance.apiAdminOpsBlogPublishIngestPost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | **Object**| 目标文章 ID | 

### Return type

[**ApiAdminOpsBlogPublishIngestPost200Response**](ApiAdminOpsBlogPublishIngestPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminOpsBlogPublishIngestStatusPost

> ApiAdminOpsBlogPublishIngestStatusPost200Response apiAdminOpsBlogPublishIngestStatusPost(data)

运营助手：查询文章汇入知识库状态

返回每篇文章的最新 wiki source 状态、草稿数与已发布知识页数，供确认卡片轮询编译进度

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = {key: null}; // Object | 目标文章 ID
apiInstance.apiAdminOpsBlogPublishIngestStatusPost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | **Object**| 目标文章 ID | 

### Return type

[**ApiAdminOpsBlogPublishIngestStatusPost200Response**](ApiAdminOpsBlogPublishIngestStatusPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminOpsChatSessionsIdAppendPost

> UtilsResponse apiAdminOpsChatSessionsIdAppendPost(id, data)

追加运营助手会话消息

持久化前端本地产生的消息（如提案确认提示）；markProposalConfirmed 时将未确认提案置为已确认；rewindLastRound 时回退最后一轮问答（重新生成/失败重试用）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 会话ID
let data = new TxingAiApi.DtoOpsChatAppendReq(); // DtoOpsChatAppendReq | 追加的消息
apiInstance.apiAdminOpsChatSessionsIdAppendPost(id, data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 会话ID | 
 **data** | [**DtoOpsChatAppendReq**](DtoOpsChatAppendReq.md)| 追加的消息 | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminOpsChatSessionsIdDelete

> UtilsResponse apiAdminOpsChatSessionsIdDelete(id)

删除运营助手会话

软删除指定的会话（仅限本人会话）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 会话ID
apiInstance.apiAdminOpsChatSessionsIdDelete(id).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 会话ID | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminOpsChatSessionsIdGet

> ApiAdminOpsChatSessionsIdGet200Response apiAdminOpsChatSessionsIdGet(id)

运营助手会话详情

获取指定会话的完整消息列表，用于刷新后回放

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 会话ID
apiInstance.apiAdminOpsChatSessionsIdGet(id).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 会话ID | 

### Return type

[**ApiAdminOpsChatSessionsIdGet200Response**](ApiAdminOpsChatSessionsIdGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminOpsChatSessionsListPost

> UtilsResponse apiAdminOpsChatSessionsListPost(data)

运营助手会话列表

游标分页获取当前管理员的运营助手会话列表（按更新时间倒序）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoOpsChatSessionListReq(); // DtoOpsChatSessionListReq | 游标分页参数
apiInstance.apiAdminOpsChatSessionsListPost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoOpsChatSessionListReq**](DtoOpsChatSessionListReq.md)| 游标分页参数 | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminOpsChatStreamPost

> String apiAdminOpsChatStreamPost(data)

运营助手流式对话

管理后台运营助手，基于 SSE 流式返回内容、工具调用进度与统一交互（提问/写操作确认）。遇到写操作或提问工具会强制挂起 Run 并持久化检查点，用户处理后从同一 Run 恢复执行

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoOpsChatStreamReq(); // DtoOpsChatStreamReq | 会话ID与本次输入
apiInstance.apiAdminOpsChatStreamPost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoOpsChatStreamReq**](DtoOpsChatStreamReq.md)| 会话ID与本次输入 | 

### Return type

**String**

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: text/event-stream


## apiAdminOpsSkillsIdDelete

> UtilsResponse apiAdminOpsSkillsIdDelete(id)

删除自定义 Skill

删除自定义 Skill（硬删除，释放 slug）；内置 Skill 禁止删除

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | Skill ID
apiInstance.apiAdminOpsSkillsIdDelete(id).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| Skill ID | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminOpsSkillsIdGet

> ApiAdminOpsSkillsPost200Response apiAdminOpsSkillsIdGet(id)

运营 Agent Skill 详情

获取指定 Skill 完整信息（含 instructions）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | Skill ID
apiInstance.apiAdminOpsSkillsIdGet(id).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| Skill ID | 

### Return type

[**ApiAdminOpsSkillsPost200Response**](ApiAdminOpsSkillsPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminOpsSkillsIdPut

> ApiAdminOpsSkillsPost200Response apiAdminOpsSkillsIdPut(id, data)

编辑自定义 Skill

更新自定义 Skill 内容（内置 Skill 只读，不支持编辑）；同步更新版本号并立即生效

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | Skill ID
let data = new TxingAiApi.DtoOpsSkillSaveReq(); // DtoOpsSkillSaveReq | Skill 内容
apiInstance.apiAdminOpsSkillsIdPut(id, data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| Skill ID | 
 **data** | [**DtoOpsSkillSaveReq**](DtoOpsSkillSaveReq.md)| Skill 内容 | 

### Return type

[**ApiAdminOpsSkillsPost200Response**](ApiAdminOpsSkillsPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminOpsSkillsIdStatusPut

> ApiAdminOpsSkillsPost200Response apiAdminOpsSkillsIdStatusPut(id, data)

启用/禁用 Skill

切换 Skill 启用状态；禁用后不会出现在运营 Agent 的可用 Skill 目录中，也无法被 skill_read 加载

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | Skill ID
let data = new TxingAiApi.DtoOpsSkillStatusReq(); // DtoOpsSkillStatusReq | 启用状态
apiInstance.apiAdminOpsSkillsIdStatusPut(id, data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| Skill ID | 
 **data** | [**DtoOpsSkillStatusReq**](DtoOpsSkillStatusReq.md)| 启用状态 | 

### Return type

[**ApiAdminOpsSkillsPost200Response**](ApiAdminOpsSkillsPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminOpsSkillsListGet

> ApiAdminOpsSkillsListGet200Response apiAdminOpsSkillsListGet(opts)

运营 Agent Skill 列表

分页查询内置与自定义 Skill，支持关键词、是否内置、是否启用筛选；返回可用工具名供表单选择

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let opts = {
  'page': 56, // Number | 页码
  'pageSize': 56, // Number | 每页数量（最大 100）
  'keyword': "keyword_example", // String | 关键词（匹配 slug/名称/描述/触发词）
  'builtin': true, // Boolean | 是否内置
  'enabled': true // Boolean | 是否启用
};
apiInstance.apiAdminOpsSkillsListGet(opts).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **page** | **Number**| 页码 | [optional] 
 **pageSize** | **Number**| 每页数量（最大 100） | [optional] 
 **keyword** | **String**| 关键词（匹配 slug/名称/描述/触发词） | [optional] 
 **builtin** | **Boolean**| 是否内置 | [optional] 
 **enabled** | **Boolean**| 是否启用 | [optional] 

### Return type

[**ApiAdminOpsSkillsListGet200Response**](ApiAdminOpsSkillsListGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminOpsSkillsPost

> ApiAdminOpsSkillsPost200Response apiAdminOpsSkillsPost(data)

新建自定义 Skill

创建自定义运营 Skill（slug 唯一）；保存后立即可被运营 Agent 使用

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoOpsSkillSaveReq(); // DtoOpsSkillSaveReq | Skill 内容
apiInstance.apiAdminOpsSkillsPost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoOpsSkillSaveReq**](DtoOpsSkillSaveReq.md)| Skill 内容 | 

### Return type

[**ApiAdminOpsSkillsPost200Response**](ApiAdminOpsSkillsPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminSiteFeaturesGet

> ApiAdminSiteFeaturesGet200Response apiAdminSiteFeaturesGet()

获取客户端功能开关（管理端）

返回全部客户端功能开关

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.apiAdminSiteFeaturesGet().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

[**ApiAdminSiteFeaturesGet200Response**](ApiAdminSiteFeaturesGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminSiteFeaturesPut

> ApiAdminSiteFeaturesGet200Response apiAdminSiteFeaturesPut(data)

更新客户端功能开关（管理端）

仅更新传入的已知功能键，省略的键保持原值；未知键返回参数错误

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoUpdateSiteFeaturesReq(); // DtoUpdateSiteFeaturesReq | 功能开关
apiInstance.apiAdminSiteFeaturesPut(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoUpdateSiteFeaturesReq**](DtoUpdateSiteFeaturesReq.md)| 功能开关 | 

### Return type

[**ApiAdminSiteFeaturesGet200Response**](ApiAdminSiteFeaturesGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminUserListGet

> UtilsResponse apiAdminUserListGet(page, limit, opts)

获取用户列表

获取用户列表，支持分页

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let page = 56; // Number | 页码
let limit = 56; // Number | 每页数量
let opts = {
  'orderBy': "orderBy_example", // String | 排序字段
  'order': "order_example", // String | 排序方式(asc/desc)
  'username': "username_example", // String | 用户名
  'status': 56 // Number | 状态(0:启用, 1:禁用)
};
apiInstance.apiAdminUserListGet(page, limit, opts).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **page** | **Number**| 页码 | 
 **limit** | **Number**| 每页数量 | 
 **orderBy** | **String**| 排序字段 | [optional] 
 **order** | **String**| 排序方式(asc/desc) | [optional] 
 **username** | **String**| 用户名 | [optional] 
 **status** | **Number**| 状态(0:启用, 1:禁用) | [optional] 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminUserStatusIdPut

> UtilsResponse apiAdminUserStatusIdPut(id)

切换用户状态

启用或禁用指定用户

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 用户ID
apiInstance.apiAdminUserStatusIdPut(id).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 用户ID | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminWebsitesFaviconPost

> ApiAdminWebsitesFaviconPost200Response apiAdminWebsitesFaviconPost(data)

获取网站图标

自动获取网站的favicon图标

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoGetFaviconReq(); // DtoGetFaviconReq | 网站地址
apiInstance.apiAdminWebsitesFaviconPost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoGetFaviconReq**](DtoGetFaviconReq.md)| 网站地址 | 

### Return type

[**ApiAdminWebsitesFaviconPost200Response**](ApiAdminWebsitesFaviconPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminWebsitesIdDelete

> UtilsResponse apiAdminWebsitesIdDelete(id)

删除网站

删除网站

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 网站ID
apiInstance.apiAdminWebsitesIdDelete(id).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 网站ID | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminWebsitesIdGet

> ApiAdminWebsitesPost200Response apiAdminWebsitesIdGet(id)

获取网站详情

根据ID获取网站详情

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 网站ID
apiInstance.apiAdminWebsitesIdGet(id).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 网站ID | 

### Return type

[**ApiAdminWebsitesPost200Response**](ApiAdminWebsitesPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminWebsitesIdPut

> ApiAdminWebsitesPost200Response apiAdminWebsitesIdPut(id, data)

更新网站

更新网站信息

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 网站ID
let data = new TxingAiApi.DtoUpdateWebsiteReq(); // DtoUpdateWebsiteReq | 网站信息
apiInstance.apiAdminWebsitesIdPut(id, data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 网站ID | 
 **data** | [**DtoUpdateWebsiteReq**](DtoUpdateWebsiteReq.md)| 网站信息 | 

### Return type

[**ApiAdminWebsitesPost200Response**](ApiAdminWebsitesPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminWebsitesListGet

> UtilsResponse apiAdminWebsitesListGet(page, limit, opts)

获取网站列表

获取网站列表，支持分页和搜索

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let page = 56; // Number | 页码
let limit = 56; // Number | 每页数量
let opts = {
  'orderBy': "orderBy_example", // String | 排序字段
  'order': "order_example", // String | 排序方式(asc/desc)
  'name': "name_example", // String | 网站名称
  'tag': "tag_example", // String | 标签
  'status': 56 // Number | 状态
};
apiInstance.apiAdminWebsitesListGet(page, limit, opts).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **page** | **Number**| 页码 | 
 **limit** | **Number**| 每页数量 | 
 **orderBy** | **String**| 排序字段 | [optional] 
 **order** | **String**| 排序方式(asc/desc) | [optional] 
 **name** | **String**| 网站名称 | [optional] 
 **tag** | **String**| 标签 | [optional] 
 **status** | **Number**| 状态 | [optional] 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminWebsitesPost

> ApiAdminWebsitesPost200Response apiAdminWebsitesPost(data)

创建网站

创建新的网站

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoCreateWebsiteReq(); // DtoCreateWebsiteReq | 网站信息
apiInstance.apiAdminWebsitesPost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoCreateWebsiteReq**](DtoCreateWebsiteReq.md)| 网站信息 | 

### Return type

[**ApiAdminWebsitesPost200Response**](ApiAdminWebsitesPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminWikiDraftsConfirmAllPost

> {String: Object} apiAdminWikiDraftsConfirmAllPost()

一键确认全部草稿

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.apiAdminWikiDraftsConfirmAllPost().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

**{String: Object}**

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminWikiDraftsIdConfirmPost

> String apiAdminWikiDraftsIdConfirmPost(id)

确认草稿为已发布（同 slug 已有发布页则合并更新）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 草稿ID
apiInstance.apiAdminWikiDraftsIdConfirmPost(id).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 草稿ID | 

### Return type

**String**

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminWikiDraftsIdDelete

> String apiAdminWikiDraftsIdDelete(id)

丢弃草稿

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 草稿ID
apiInstance.apiAdminWikiDraftsIdDelete(id).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 草稿ID | 

### Return type

**String**

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminWikiDraftsIdPut

> String apiAdminWikiDraftsIdPut(id, data)

编辑草稿（可改标题/类型/别名/摘要/正文）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 草稿ID
let data = new TxingAiApi.DtoWikiUpdateDraftReq(); // DtoWikiUpdateDraftReq | 更新字段（只更新传入项）
apiInstance.apiAdminWikiDraftsIdPut(id, data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 草稿ID | 
 **data** | [**DtoWikiUpdateDraftReq**](DtoWikiUpdateDraftReq.md)| 更新字段（只更新传入项） | 

### Return type

**String**

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminWikiDraftsListGet

> {String: Object} apiAdminWikiDraftsListGet(opts)

分页列出待审核草稿

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let opts = {
  'page': 1, // Number | 页码
  'pageSize': 20, // Number | 每页数量
  'keyword': "keyword_example", // String | 关键词（标题/slug/摘要）
  'pageType': "pageType_example", // String | 页面类型 summary/entity/concept
  'kbId': 56, // Number | 知识库ID（不传则用默认个人知识库）
  'sourceId': 56 // Number | 来源ID：只看 source_refs 包含该来源的草稿（在当前 kbId 内生效）
};
apiInstance.apiAdminWikiDraftsListGet(opts).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **page** | **Number**| 页码 | [optional] [default to 1]
 **pageSize** | **Number**| 每页数量 | [optional] [default to 20]
 **keyword** | **String**| 关键词（标题/slug/摘要） | [optional] 
 **pageType** | **String**| 页面类型 summary/entity/concept | [optional] 
 **kbId** | **Number**| 知识库ID（不传则用默认个人知识库） | [optional] 
 **sourceId** | **Number**| 来源ID：只看 source_refs 包含该来源的草稿（在当前 kbId 内生效） | [optional] 

### Return type

**{String: Object}**

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminWikiExportGet

> File apiAdminWikiExportGet()

导出全部已发布页为 md 压缩包（含 index.md）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.apiAdminWikiExportGet().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

**File**

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/zip


## apiAdminWikiGraphGet

> WikiGraphData apiAdminWikiGraphGet()

获取已发布页知识图谱（节点&#x3D;页面，边&#x3D;[[slug]] 互链，含悬空目标）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.apiAdminWikiGraphGet().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

[**WikiGraphData**](WikiGraphData.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminWikiKbsGet

> UtilsResponse apiAdminWikiKbsGet()

知识库列表（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.apiAdminWikiKbsGet().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminWikiKbsIdPut

> UtilsResponse apiAdminWikiKbsIdPut(id, data)

更新知识库（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 知识库 ID
let data = new TxingAiApi.DtoWikiKBSaveReq(); // DtoWikiKBSaveReq | 知识库信息
apiInstance.apiAdminWikiKbsIdPut(id, data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 知识库 ID | 
 **data** | [**DtoWikiKBSaveReq**](DtoWikiKBSaveReq.md)| 知识库信息 | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminWikiKbsPost

> UtilsResponse apiAdminWikiKbsPost(data)

新建知识库（管理端）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoWikiKBSaveReq(); // DtoWikiKBSaveReq | 知识库信息
apiInstance.apiAdminWikiKbsPost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoWikiKBSaveReq**](DtoWikiKBSaveReq.md)| 知识库信息 | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminWikiPagesIdGet

> DomainWikiPage apiAdminWikiPagesIdGet(id)

获取单个已发布页

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 页面ID
apiInstance.apiAdminWikiPagesIdGet(id).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 页面ID | 

### Return type

[**DomainWikiPage**](DomainWikiPage.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminWikiPagesIdOfflinePost

> String apiAdminWikiPagesIdOfflinePost(id)

下线已发布页

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 页面ID
apiInstance.apiAdminWikiPagesIdOfflinePost(id).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 页面ID | 

### Return type

**String**

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminWikiPagesIdPut

> String apiAdminWikiPagesIdPut(id, data)

编辑已发布页（version+1 并重建出入链与 index）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 页面ID
let data = new TxingAiApi.DtoWikiUpdateDraftReq(); // DtoWikiUpdateDraftReq | 更新字段（只更新传入项）
apiInstance.apiAdminWikiPagesIdPut(id, data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 页面ID | 
 **data** | [**DtoWikiUpdateDraftReq**](DtoWikiUpdateDraftReq.md)| 更新字段（只更新传入项） | 

### Return type

**String**

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminWikiPagesListGet

> {String: Object} apiAdminWikiPagesListGet(opts)

分页列出已发布页面

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let opts = {
  'page': 1, // Number | 页码
  'pageSize': 20, // Number | 每页数量
  'keyword': "keyword_example", // String | 关键词（标题/slug/摘要）
  'pageType': "pageType_example" // String | 页面类型 summary/entity/concept
};
apiInstance.apiAdminWikiPagesListGet(opts).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **page** | **Number**| 页码 | [optional] [default to 1]
 **pageSize** | **Number**| 每页数量 | [optional] [default to 20]
 **keyword** | **String**| 关键词（标题/slug/摘要） | [optional] 
 **pageType** | **String**| 页面类型 summary/entity/concept | [optional] 

### Return type

**{String: Object}**

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminWikiSourcesIdDelete

> String apiAdminWikiSourcesIdDelete(id)

删除知识库源

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 源ID
apiInstance.apiAdminWikiSourcesIdDelete(id).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 源ID | 

### Return type

**String**

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminWikiSourcesIdIngestPost

> String apiAdminWikiSourcesIdIngestPost(id)

触发源的 ingest 编译

异步执行：抓取/拉取正文 → agent 编译为草稿；通过源列表的 status 轮询进度

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 源ID
apiInstance.apiAdminWikiSourcesIdIngestPost(id).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 源ID | 

### Return type

**String**

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminWikiSourcesListGet

> {String: Object} apiAdminWikiSourcesListGet(opts)

分页列出知识库源

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let opts = {
  'page': 1, // Number | 页码
  'pageSize': 20 // Number | 每页数量
};
apiInstance.apiAdminWikiSourcesListGet(opts).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **page** | **Number**| 页码 | [optional] [default to 1]
 **pageSize** | **Number**| 每页数量 | [optional] [default to 20]

### Return type

**{String: Object}**

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiAdminWikiSourcesMdPost

> DomainWikiSource apiAdminWikiSourcesMdPost(data)

新建 markdown 源

上传 markdown 原文创建 Raw 源（服务端转存 COS，只存 key）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoWikiMDSourceReq(); // DtoWikiMDSourceReq | 标题与正文
apiInstance.apiAdminWikiSourcesMdPost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoWikiMDSourceReq**](DtoWikiMDSourceReq.md)| 标题与正文 | 

### Return type

[**DomainWikiSource**](DomainWikiSource.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAdminWikiSourcesUrlPost

> DomainWikiSource apiAdminWikiSourcesUrlPost(data)

新建网页 URL 源

登记网页地址，ingest 时由服务端抓取正文

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoWikiURLSourceReq(); // DtoWikiURLSourceReq | 标题与地址
apiInstance.apiAdminWikiSourcesUrlPost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoWikiURLSourceReq**](DtoWikiURLSourceReq.md)| 标题与地址 | 

### Return type

[**DomainWikiSource**](DomainWikiSource.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAuthBindingsGet

> UtilsResponse apiAuthBindingsGet()

第三方账号绑定列表

返回当前用户已绑定的第三方平台账号

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.apiAuthBindingsGet().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*


## apiAuthBindingsProviderDelete

> UtilsResponse apiAuthBindingsProviderDelete(provider)

解绑第三方账号

解绑前必须已有登录密码，避免账号被锁死

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let provider = "provider_example"; // String | 平台标识
apiInstance.apiAuthBindingsProviderDelete(provider).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **provider** | **String**| 平台标识 | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*


## apiAuthExchangePost

> ApiAuthExchangePost200Response apiAuthExchangePost(data)

换取登录令牌

回调完成后前端用 ticket 换取 access/refresh token

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoOAuthExchangeReq(); // DtoOAuthExchangeReq | ticket
apiInstance.apiAuthExchangePost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoOAuthExchangeReq**](DtoOAuthExchangeReq.md)| ticket | 

### Return type

[**ApiAuthExchangePost200Response**](ApiAuthExchangePost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiAuthGithubBindPost

> ApiAdminBlogThemesAiPost200Response apiAuthGithubBindPost()

发起 GitHub 绑定

已登录用户绑定 GitHub；前端拿到 url 后整页跳转（整页跳转带不了 Authorization 头，故先换 url）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.apiAuthGithubBindPost().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

[**ApiAdminBlogThemesAiPost200Response**](ApiAdminBlogThemesAiPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: */*


## apiAuthGithubCallbackGet

> apiAuthGithubCallbackGet(opts)

GitHub 授权回调

校验 state、交换令牌、完成登录/绑定/建号，然后带一次性 ticket 跳回前端

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let opts = {
  'code': "code_example", // String | GitHub 授权码
  'state': "state_example", // String | OAuth state
  'error': "error_example" // String | GitHub 返回的错误码
};
apiInstance.apiAuthGithubCallbackGet(opts).then(() => {
  console.log('API called successfully.');
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **code** | **String**| GitHub 授权码 | [optional] 
 **state** | **String**| OAuth state | [optional] 
 **error** | **String**| GitHub 返回的错误码 | [optional] 

### Return type

null (empty response body)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: text/html


## apiAuthGithubLoginGet

> apiAuthGithubLoginGet(opts)

发起 GitHub 登录

生成 state 并 302 跳转 GitHub 授权页

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let opts = {
  'redirect': "redirect_example" // String | 登录成功后跳回的前端路径
};
apiInstance.apiAuthGithubLoginGet(opts).then(() => {
  console.log('API called successfully.');
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **redirect** | **String**| 登录成功后跳回的前端路径 | [optional] 

### Return type

null (empty response body)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: text/html


## apiAuthProvidersGet

> ApiAuthProvidersGet200Response apiAuthProvidersGet()

第三方登录可用性

返回各第三方登录是否可用，前端据此决定是否展示入口

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.apiAuthProvidersGet().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

[**ApiAuthProvidersGet200Response**](ApiAuthProvidersGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiBlogArchiveGet

> ApiBlogArchiveGet200Response apiBlogArchiveGet()

博客归档（公开）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.apiBlogArchiveGet().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

[**ApiBlogArchiveGet200Response**](ApiBlogArchiveGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiBlogArticlesGet

> UtilsResponse apiBlogArticlesGet(opts)

博客文章列表（公开）

匿名可读，仅返回已发布且公开的文章；支持标签/系列/年份/关键词筛选

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let opts = {
  'page': 56, // Number | 页码
  'pageSize': 56, // Number | 每页数量
  'tag': "tag_example", // String | 标签 slug
  'series': "series_example", // String | 系列 slug
  'year': 56, // Number | 年份
  'keyword': "keyword_example", // String | 关键词
  'featured': 56 // Number | 传 1 仅返回精选文章
};
apiInstance.apiBlogArticlesGet(opts).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **page** | **Number**| 页码 | [optional] 
 **pageSize** | **Number**| 每页数量 | [optional] 
 **tag** | **String**| 标签 slug | [optional] 
 **series** | **String**| 系列 slug | [optional] 
 **year** | **Number**| 年份 | [optional] 
 **keyword** | **String**| 关键词 | [optional] 
 **featured** | **Number**| 传 1 仅返回精选文章 | [optional] 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiBlogArticlesSlugAccessPost

> UtilsResponse apiBlogArticlesSlugAccessPost(slug, data)

密码文章访问校验

校验成功后返回短期访问令牌，后续请求放在 X-Blog-Access 头

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let slug = "slug_example"; // String | 文章 slug
let data = new TxingAiApi.DtoBlogPasswordReq(); // DtoBlogPasswordReq | 访问密码
apiInstance.apiBlogArticlesSlugAccessPost(slug, data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **slug** | **String**| 文章 slug | 
 **data** | [**DtoBlogPasswordReq**](DtoBlogPasswordReq.md)| 访问密码 | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiBlogArticlesSlugGet

> ApiAdminBlogArticlesPost200Response apiBlogArticlesSlugGet(slug)

博客文章详情（公开）

匿名可读；仅 public + published 的正文可访问

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let slug = "slug_example"; // String | 文章 slug
apiInstance.apiBlogArticlesSlugGet(slug).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **slug** | **String**| 文章 slug | 

### Return type

[**ApiAdminBlogArticlesPost200Response**](ApiAdminBlogArticlesPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiBlogArticlesSlugQaPost

> String apiBlogArticlesSlugQaPost(slug, data)

文章 AI 阅读伴侣

基于当前文章全文与相关知识页摘要回答；SSE 流式；匿名限流；密码文章需先通过访问校验

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let slug = "slug_example"; // String | 文章 slug
let data = new TxingAiApi.DtoBlogQAReq(); // DtoBlogQAReq | 问题与历史
apiInstance.apiBlogArticlesSlugQaPost(slug, data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **slug** | **String**| 文章 slug | 
 **data** | [**DtoBlogQAReq**](DtoBlogQAReq.md)| 问题与历史 | 

### Return type

**String**

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: text/event-stream


## apiBlogArticlesSlugViewPost

> UtilsResponse apiBlogArticlesSlugViewPost(slug)

记录文章阅读

按 IP + 日期去重，公开文章有效

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let slug = "slug_example"; // String | 文章 slug
apiInstance.apiBlogArticlesSlugViewPost(slug).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **slug** | **String**| 文章 slug | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiBlogAskPost

> String apiBlogAskPost(data)

博客与知识库联合问答（公开）

在全站已发布公开文章与知识库页面中检索并回答；SSE 流式；匿名限流

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoBlogQAReq(); // DtoBlogQAReq | 问题与历史
apiInstance.apiBlogAskPost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoBlogQAReq**](DtoBlogQAReq.md)| 问题与历史 | 

### Return type

**String**

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: text/event-stream


## apiBlogHotspotGet

> ApiBlogHotspotGet200Response apiBlogHotspotGet(opts)

技术热点列表（公开）

仅返回 active 且在保留期内的条目，按发现日期倒序+热度倒序；cursor 为日期（翻页取更早日期）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let opts = {
  'tab': "tab_example", // String | news（默认）/project
  'domain': "domain_example", // String | 领域 key
  'keyword': "keyword_example", // String | 标题/介绍关键词
  'cursor': "cursor_example", // String | 游标日期 YYYY-MM-DD
  'limit': 56 // Number | 每页数量，默认 30，上限 100
};
apiInstance.apiBlogHotspotGet(opts).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **tab** | **String**| news（默认）/project | [optional] 
 **domain** | **String**| 领域 key | [optional] 
 **keyword** | **String**| 标题/介绍关键词 | [optional] 
 **cursor** | **String**| 游标日期 YYYY-MM-DD | [optional] 
 **limit** | **Number**| 每页数量，默认 30，上限 100 | [optional] 

### Return type

[**ApiBlogHotspotGet200Response**](ApiBlogHotspotGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiBlogHotspotMetaGet

> ApiBlogHotspotMetaGet200Response apiBlogHotspotMetaGet()

热点领域列表（公开）

返回启用领域（key/name），领域筛选 chips 用

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.apiBlogHotspotMetaGet().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

[**ApiBlogHotspotMetaGet200Response**](ApiBlogHotspotMetaGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiBlogRecommendationsGet

> ApiBlogRecommendationsGet200Response apiBlogRecommendationsGet(opts)

博客推荐阅读（公开）

仅返回已发布且公开的文章；排序优先级：精选 → 与 exclude 共享标签/同系列 → 其余最新

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let opts = {
  'exclude': "exclude_example", // String | 排除的文章 slug（当前文章），可空
  'limit': 56 // Number | 返回数量，默认 3，上限 10
};
apiInstance.apiBlogRecommendationsGet(opts).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **exclude** | **String**| 排除的文章 slug（当前文章），可空 | [optional] 
 **limit** | **Number**| 返回数量，默认 3，上限 10 | [optional] 

### Return type

[**ApiBlogRecommendationsGet200Response**](ApiBlogRecommendationsGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiBlogRssXmlGet

> String apiBlogRssXmlGet()

博客 RSS（公开）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.apiBlogRssXmlGet().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

**String**

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/rss+xml


## apiBlogSeriesGet

> ApiAdminBlogSeriesGet200Response apiBlogSeriesGet()

博客系列列表（公开）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.apiBlogSeriesGet().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

[**ApiAdminBlogSeriesGet200Response**](ApiAdminBlogSeriesGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiBlogSyncAgentCredentialPost

> ApiAdminBlogSyncPlatformsPlatformCredentialPut200Response apiBlogSyncAgentCredentialPost(data)

浏览器扩展同步平台凭据（公开接口 + 接入令牌）

请求头 X-Sync-Token 携带接入令牌；只允许写入凭据

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoSyncAgentCredentialReq(); // DtoSyncAgentCredentialReq | 平台与 Cookie
apiInstance.apiBlogSyncAgentCredentialPost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoSyncAgentCredentialReq**](DtoSyncAgentCredentialReq.md)| 平台与 Cookie | 

### Return type

[**ApiAdminBlogSyncPlatformsPlatformCredentialPut200Response**](ApiAdminBlogSyncPlatformsPlatformCredentialPut200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiBlogTagsGet

> ApiBlogTagsGet200Response apiBlogTagsGet()

博客标签列表（公开）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.apiBlogTagsGet().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

[**ApiBlogTagsGet200Response**](ApiBlogTagsGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiBlogThemesGet

> ApiAdminBlogThemesGet200Response apiBlogThemesGet()

博客自定义主题（公开）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.apiBlogThemesGet().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

[**ApiAdminBlogThemesGet200Response**](ApiAdminBlogThemesGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiCaptchaGet

> UtilsResponse apiCaptchaGet()

生成验证码

生成图片验证码

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.apiCaptchaGet().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiChatConversationListPost

> UtilsResponse apiChatConversationListPost(data)

获取会话列表

获取用户的会话列表

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoConversationListRequest(); // DtoConversationListRequest | 请求参数
apiInstance.apiChatConversationListPost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoConversationListRequest**](DtoConversationListRequest.md)| 请求参数 | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiChatConversationsDeletebatchPost

> UtilsResponse apiChatConversationsDeletebatchPost(data)

批量删除会话

批量删除指定的会话

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoBatchDeleteRequest(); // DtoBatchDeleteRequest | 会话ID列表
apiInstance.apiChatConversationsDeletebatchPost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoBatchDeleteRequest**](DtoBatchDeleteRequest.md)| 会话ID列表 | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiChatConversationsIdGet

> ApiChatConversationsIdGet200Response apiChatConversationsIdGet(id)

获取会话详情

获取指定会话的详细信息，包括基本信息和消息列表

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 会话ID
apiInstance.apiChatConversationsIdGet(id).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 会话ID | 

### Return type

[**ApiChatConversationsIdGet200Response**](ApiChatConversationsIdGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiChatConversationsIdParamsPut

> UtilsResponse apiChatConversationsIdParamsPut(id, data)

更新会话高级参数

更新指定会话的模型参数（max_tokens、温度、采样参数等），不发送消息也可持久化，刷新页面后不丢失

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 会话ID
let data = new TxingAiApi.DtoUpdateConversationParamsReq(); // DtoUpdateConversationParamsReq | 要更新的参数（仅更新非空字段）
apiInstance.apiChatConversationsIdParamsPut(id, data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 会话ID | 
 **data** | [**DtoUpdateConversationParamsReq**](DtoUpdateConversationParamsReq.md)| 要更新的参数（仅更新非空字段） | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiChatImageOptimizePost

> ApiChatImageOptimizePost200Response apiChatImageOptimizePost(data)

优化生图提示词

用默认文本模型把用户描述扩写为 80-160 字中文生图提示词（不占用生图额度）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoImageOptimizeReq(); // DtoImageOptimizeReq | 提示词与比例
apiInstance.apiChatImageOptimizePost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoImageOptimizeReq**](DtoImageOptimizeReq.md)| 提示词与比例 | 

### Return type

[**ApiChatImageOptimizePost200Response**](ApiChatImageOptimizePost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiChatImageQuotaGet

> ApiChatImageQuotaGet200Response apiChatImageQuotaGet()

获取今日生图额度

返回普通用户今日已用/剩余生图张数与生图模型是否已配置；管理员 unlimited&#x3D;true

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.apiChatImageQuotaGet().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

[**ApiChatImageQuotaGet200Response**](ApiChatImageQuotaGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiChatWsGet

> apiChatWsGet(id, opts)

建立聊天 WebSocket 连接

建立用于实时聊天的 WebSocket 连接，支持发送聊天消息和停止生成。连接建立后，客户端可以发送聊天消息和停止指令，服务器会以流式响应的方式返回 AI 回复

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 会话ID
let opts = {
  'token': "token_example" // String | 用户令牌
};
apiInstance.apiChatWsGet(id, opts).then(() => {
  console.log('API called successfully.');
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 会话ID | 
 **token** | **String**| 用户令牌 | [optional] 

### Return type

null (empty response body)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiCosPresignedUrlPost

> ApiCosPresignedUrlPost200Response apiCosPresignedUrlPost(data)

获取预签名URL

获取文件上传或下载的预签名URL

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoGetPresignedURLReq(); // DtoGetPresignedURLReq | 请求参数
apiInstance.apiCosPresignedUrlPost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoGetPresignedURLReq**](DtoGetPresignedURLReq.md)| 请求参数 | 

### Return type

[**ApiCosPresignedUrlPost200Response**](ApiCosPresignedUrlPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiFileDownloadGet

> File apiFileDownloadGet(filePath)

下载文件

从服务器下载文件

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let filePath = "filePath_example"; // String | 文件相对路径（文件名或 用户ID/日期/文件名）
apiInstance.apiFileDownloadGet(filePath).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **filePath** | **String**| 文件相对路径（文件名或 用户ID/日期/文件名） | 

### Return type

**File**

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/octet-stream


## apiFileUploadPost

> ApiFileUploadPost200Response apiFileUploadPost(authorization, file)

上传文件

上传文件到服务器本地

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let authorization = "authorization_example"; // String | 用户令牌
let file = "/path/to/file"; // File | 文件
apiInstance.apiFileUploadPost(authorization, file).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **authorization** | **String**| 用户令牌 | 
 **file** | **File**| 文件 | 

### Return type

[**ApiFileUploadPost200Response**](ApiFileUploadPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: multipart/form-data
- **Accept**: application/json


## apiModelIdGet

> ApiAdminModelPost200Response apiModelIdGet(id)

获取模型详情

获取指定模型的详细信息

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 模型ID
apiInstance.apiModelIdGet(id).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 模型ID | 

### Return type

[**ApiAdminModelPost200Response**](ApiAdminModelPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiModelListGet

> UtilsResponse apiModelListGet(page, limit, opts)

获取模型列表

获取模型列表，支持分页

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let page = 56; // Number | 页码
let limit = 56; // Number | 每页数量
let opts = {
  'orderBy': "orderBy_example", // String | 排序字段
  'order': "order_example", // String | 排序方式(asc/desc)
  'tag': "tag_example", // String | 标签
  '_default': true, // Boolean | 是否默认
  'name': "name_example" // String | 模型名称
};
apiInstance.apiModelListGet(page, limit, opts).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **page** | **Number**| 页码 | 
 **limit** | **Number**| 每页数量 | 
 **orderBy** | **String**| 排序字段 | [optional] 
 **order** | **String**| 排序方式(asc/desc) | [optional] 
 **tag** | **String**| 标签 | [optional] 
 **_default** | **Boolean**| 是否默认 | [optional] 
 **name** | **String**| 模型名称 | [optional] 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiPresetIdDelete

> UtilsResponse apiPresetIdDelete(id)

删除预设

删除指定预设

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 预设ID
apiInstance.apiPresetIdDelete(id).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 预设ID | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiPresetIdGet

> ApiPresetPost200Response apiPresetIdGet(id)

获取预设详情

获取指定预设的详细信息

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 预设ID
apiInstance.apiPresetIdGet(id).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 预设ID | 

### Return type

[**ApiPresetPost200Response**](ApiPresetPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiPresetIdPut

> ApiPresetPost200Response apiPresetIdPut(id, data)

更新预设

更新预设信息

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 预设ID
let data = new TxingAiApi.DtoUpdatePresetReq(); // DtoUpdatePresetReq | 预设信息
apiInstance.apiPresetIdPut(id, data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 预设ID | 
 **data** | [**DtoUpdatePresetReq**](DtoUpdatePresetReq.md)| 预设信息 | 

### Return type

[**ApiPresetPost200Response**](ApiPresetPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiPresetListGet

> UtilsResponse apiPresetListGet(page, limit, opts)

获取预设列表

获取预设列表，支持分页

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let page = 56; // Number | 页码
let limit = 56; // Number | 每页数量
let opts = {
  'orderBy': "orderBy_example", // String | 排序字段
  'order': "order_example", // String | 排序方式(asc/desc)
  'official': true, // Boolean | 是否官方预设
  'userId': 56, // Number | 用户ID
  'name': "name_example", // String | 预设名称
  'tags': "tags_example" // String | 预设标签
};
apiInstance.apiPresetListGet(page, limit, opts).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **page** | **Number**| 页码 | 
 **limit** | **Number**| 每页数量 | 
 **orderBy** | **String**| 排序字段 | [optional] 
 **order** | **String**| 排序方式(asc/desc) | [optional] 
 **official** | **Boolean**| 是否官方预设 | [optional] 
 **userId** | **Number**| 用户ID | [optional] 
 **name** | **String**| 预设名称 | [optional] 
 **tags** | **String**| 预设标签 | [optional] 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiPresetPost

> ApiPresetPost200Response apiPresetPost(data)

创建预设

创建新的预设

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoCreatePresetReq(); // DtoCreatePresetReq | 预设信息
apiInstance.apiPresetPost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoCreatePresetReq**](DtoCreatePresetReq.md)| 预设信息 | 

### Return type

[**ApiPresetPost200Response**](ApiPresetPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiSiteFeaturesGet

> ApiAdminSiteFeaturesGet200Response apiSiteFeaturesGet()

客户端功能开关（公开）

返回客户端各页面功能是否开放，前端用于隐藏导航与拦截路由

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.apiSiteFeaturesGet().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

[**ApiAdminSiteFeaturesGet200Response**](ApiAdminSiteFeaturesGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiUserForgotPasswordPost

> UtilsResponse apiUserForgotPasswordPost(data)

发送重置密码验证码

向注册邮箱发送 6 位重置密码验证码（10 分钟有效），需通过图形验证码校验

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoForgotPasswordReq(); // DtoForgotPasswordReq | 邮箱与图形验证码
apiInstance.apiUserForgotPasswordPost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoForgotPasswordReq**](DtoForgotPasswordReq.md)| 邮箱与图形验证码 | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiUserInfoGet

> ApiUserInfoGet200Response apiUserInfoGet()

获取当前用户信息

获取当前登录用户的详细信息

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.apiUserInfoGet().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

[**ApiUserInfoGet200Response**](ApiUserInfoGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiUserLoginPost

> ApiUserLoginPost200Response apiUserLoginPost(data)

用户登录

用户登录并返回token

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoLoginReq(); // DtoLoginReq | 登录信息
apiInstance.apiUserLoginPost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoLoginReq**](DtoLoginReq.md)| 登录信息 | 

### Return type

[**ApiUserLoginPost200Response**](ApiUserLoginPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiUserLogoutPost

> UtilsResponse apiUserLogoutPost(opts)

退出登录

拉黑当前访问令牌；如请求体携带 refreshToken 则一并拉黑，使其无法再换取新令牌

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let opts = {
  'data': new TxingAiApi.DtoLogoutReq() // DtoLogoutReq | 可选：携带刷新令牌一并失效
};
apiInstance.apiUserLogoutPost(opts).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoLogoutReq**](DtoLogoutReq.md)| 可选：携带刷新令牌一并失效 | [optional] 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiUserPasswordPut

> UtilsResponse apiUserPasswordPut(data)

修改密码

修改当前登录用户的密码

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoUpdatePasswordReq(); // DtoUpdatePasswordReq | 密码信息
apiInstance.apiUserPasswordPut(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoUpdatePasswordReq**](DtoUpdatePasswordReq.md)| 密码信息 | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiUserProfilePut

> ApiUserInfoGet200Response apiUserProfilePut(data)

更新个人信息

更新当前登录用户的个人信息

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoUpdateProfileReq(); // DtoUpdateProfileReq | 个人信息
apiInstance.apiUserProfilePut(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoUpdateProfileReq**](DtoUpdateProfileReq.md)| 个人信息 | 

### Return type

[**ApiUserInfoGet200Response**](ApiUserInfoGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiUserRefreshPost

> ApiUserRefreshPost200Response apiUserRefreshPost(authorization)

刷新访问令牌

使用刷新令牌获取新的访问令牌

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let authorization = "authorization_example"; // String | Bearer 刷新令牌
apiInstance.apiUserRefreshPost(authorization).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **authorization** | **String**| Bearer 刷新令牌 | 

### Return type

[**ApiUserRefreshPost200Response**](ApiUserRefreshPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiUserRegisterPost

> ApiUserInfoGet200Response apiUserRegisterPost(data)

用户注册

新用户注册

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoRegisterReq(); // DtoRegisterReq | 注册信息
apiInstance.apiUserRegisterPost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoRegisterReq**](DtoRegisterReq.md)| 注册信息 | 

### Return type

[**ApiUserInfoGet200Response**](ApiUserInfoGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiUserResetPasswordPost

> UtilsResponse apiUserResetPasswordPost(data)

重置密码

通过邮箱验证码重置密码，成功后使该用户所有已签发令牌失效

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoResetPasswordReq(); // DtoResetPasswordReq | 重置密码信息
apiInstance.apiUserResetPasswordPost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoResetPasswordReq**](DtoResetPasswordReq.md)| 重置密码信息 | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiWebsitesListGet

> UtilsResponse apiWebsitesListGet(opts)

用户端获取网站列表

用户端获取启用状态的网站列表，支持搜索和过滤

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let opts = {
  'page': 1, // Number | 页码
  'limit': 20, // Number | 每页数量
  'name': "name_example", // String | 网站名称
  'tag': "tag_example" // String | 标签
};
apiInstance.apiWebsitesListGet(opts).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **page** | **Number**| 页码 | [optional] [default to 1]
 **limit** | **Number**| 每页数量 | [optional] [default to 20]
 **name** | **String**| 网站名称 | [optional] 
 **tag** | **String**| 标签 | [optional] 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiWikiAskPost

> String apiWikiAskPost(data)

知识库问答（公开）

面试官/访客匿名向知识库 AI 提问；SSE 流式返回内容与工具调用进度。多轮上下文由前端携带；IP 限流 + 全站日配额；问答会被记录（前端须展示\&quot;对话将被记录\&quot;声明）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoWikiAskReq(); // DtoWikiAskReq | 会话标识与提问
apiInstance.apiWikiAskPost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoWikiAskReq**](DtoWikiAskReq.md)| 会话标识与提问 | 

### Return type

**String**

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: text/event-stream


## apiWikiGraphGet

> ApiWikiGraphGet200Response apiWikiGraphGet()

公开知识图谱

节点为公开知识库已发布页，边为互链；不返回悬空节点与个人知识库数据

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.apiWikiGraphGet().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

[**ApiWikiGraphGet200Response**](ApiWikiGraphGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiWikiKbsGet

> UtilsResponse apiWikiKbsGet()

公开知识库列表

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.apiWikiKbsGet().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiWikiPagesGet

> UtilsResponse apiWikiPagesGet(opts)

公开知识页列表

仅返回已发布页面，不包含正文

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let opts = {
  'page': 56, // Number | 页码
  'pageSize': 56, // Number | 每页数量
  'keyword': "keyword_example", // String | 关键词（标题/slug/摘要）
  'pageType': "pageType_example" // String | 页面类型 summary/entity/concept
};
apiInstance.apiWikiPagesGet(opts).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **page** | **Number**| 页码 | [optional] 
 **pageSize** | **Number**| 每页数量 | [optional] 
 **keyword** | **String**| 关键词（标题/slug/摘要） | [optional] 
 **pageType** | **String**| 页面类型 summary/entity/concept | [optional] 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiWikiPagesSlugGet

> ApiWikiPagesSlugGet200Response apiWikiPagesSlugGet(slug)

公开知识页详情

仅返回已发布页面

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let slug = "slug_example"; // String | 页面 slug
apiInstance.apiWikiPagesSlugGet(slug).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **slug** | **String**| 页面 slug | 

### Return type

[**ApiWikiPagesSlugGet200Response**](ApiWikiPagesSlugGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiWorkflowGet

> UtilsResponse apiWorkflowGet(page, limit, opts)

获取工作流列表

获取工作流分页列表

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let page = 56; // Number | 页码
let limit = 56; // Number | 每页数量
let opts = {
  'name': "name_example" // String | 工作流名称
};
apiInstance.apiWorkflowGet(page, limit, opts).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **page** | **Number**| 页码 | 
 **limit** | **Number**| 每页数量 | 
 **name** | **String**| 工作流名称 | [optional] 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiWorkflowIdDelete

> UtilsResponse apiWorkflowIdDelete(id)

删除工作流

删除现有的 AgentFlow 工作流

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 工作流ID
apiInstance.apiWorkflowIdDelete(id).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 工作流ID | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiWorkflowIdGet

> ApiWorkflowIdGet200Response apiWorkflowIdGet(id)

获取单个工作流

获取工作流详情

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 工作流ID
apiInstance.apiWorkflowIdGet(id).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 工作流ID | 

### Return type

[**ApiWorkflowIdGet200Response**](ApiWorkflowIdGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiWorkflowIdPut

> UtilsResponse apiWorkflowIdPut(id, data)

更新工作流

更新现有的 AgentFlow 工作流

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 工作流ID
let data = new TxingAiApi.DtoUpdateAgentFlowReq(); // DtoUpdateAgentFlowReq | 更新信息
apiInstance.apiWorkflowIdPut(id, data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 工作流ID | 
 **data** | [**DtoUpdateAgentFlowReq**](DtoUpdateAgentFlowReq.md)| 更新信息 | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiWorkflowIdRunPost

> String apiWorkflowIdRunPost(id, opts)

执行工作流

动态执行工作流，支持流式输出和文件上传

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 工作流ID
let opts = {
  'content': "content_example", // String | 请求内容
  'file': "/path/to/file" // File | 上传文件（支持 PDF、TXT、MD）
};
apiInstance.apiWorkflowIdRunPost(id, opts).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 工作流ID | 
 **content** | **String**| 请求内容 | [optional] 
 **file** | **File**| 上传文件（支持 PDF、TXT、MD） | [optional] 

### Return type

**String**

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: multipart/form-data
- **Accept**: text/event-stream


## apiWorkflowIdStatusPut

> UtilsResponse apiWorkflowIdStatusPut(id, data)

更新工作流状态

更新工作流状态（draft/published）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 工作流ID
let data = new TxingAiApi.DtoUpdateWorkflowStatusReq(); // DtoUpdateWorkflowStatusReq | 状态信息
apiInstance.apiWorkflowIdStatusPut(id, data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 工作流ID | 
 **data** | [**DtoUpdateWorkflowStatusReq**](DtoUpdateWorkflowStatusReq.md)| 状态信息 | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiWorkflowIdValidatePost

> ApiWorkflowValidatePost200Response apiWorkflowIdValidatePost(id, data)

校验已保存的工作流

校验指定 ID 的工作流，可选启用 LLM 语义校验

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 工作流ID
let data = new TxingAiApi.DtoValidateWorkflowReq(); // DtoValidateWorkflowReq | 校验选项
apiInstance.apiWorkflowIdValidatePost(id, data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 工作流ID | 
 **data** | [**DtoValidateWorkflowReq**](DtoValidateWorkflowReq.md)| 校验选项 | 

### Return type

[**ApiWorkflowValidatePost200Response**](ApiWorkflowValidatePost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiWorkflowIdVersionsGet

> UtilsResponse apiWorkflowIdVersionsGet(id, page, limit)

获取版本列表

获取工作流的版本历史

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 工作流ID
let page = 56; // Number | 页码
let limit = 56; // Number | 每页数量
apiInstance.apiWorkflowIdVersionsGet(id, page, limit).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 工作流ID | 
 **page** | **Number**| 页码 | 
 **limit** | **Number**| 每页数量 | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiWorkflowIdVersionsPost

> ApiWorkflowIdVersionsPost200Response apiWorkflowIdVersionsPost(id, data)

创建工作流版本

为指定工作流创建新版本

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 工作流ID
let data = new TxingAiApi.DtoCreateVersionReq(); // DtoCreateVersionReq | 版本信息
apiInstance.apiWorkflowIdVersionsPost(id, data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 工作流ID | 
 **data** | [**DtoCreateVersionReq**](DtoCreateVersionReq.md)| 版本信息 | 

### Return type

[**ApiWorkflowIdVersionsPost200Response**](ApiWorkflowIdVersionsPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiWorkflowIdVersionsPublishPost

> UtilsResponse apiWorkflowIdVersionsPublishPost(id, data)

发布版本

发布工作流的指定版本

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 工作流ID
let data = new TxingAiApi.DtoPublishVersionReq(); // DtoPublishVersionReq | 发布信息
apiInstance.apiWorkflowIdVersionsPublishPost(id, data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 工作流ID | 
 **data** | [**DtoPublishVersionReq**](DtoPublishVersionReq.md)| 发布信息 | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiWorkflowIdVersionsVersionGet

> ApiWorkflowIdVersionsPost200Response apiWorkflowIdVersionsVersionGet(id, version)

获取指定版本

获取工作流的指定版本详情

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 工作流ID
let version = 56; // Number | 版本号
apiInstance.apiWorkflowIdVersionsVersionGet(id, version).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 工作流ID | 
 **version** | **Number**| 版本号 | 

### Return type

[**ApiWorkflowIdVersionsPost200Response**](ApiWorkflowIdVersionsPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiWorkflowIdVersionsVersionRollbackPost

> UtilsResponse apiWorkflowIdVersionsVersionRollbackPost(id, version)

回滚版本

回滚工作流到指定版本

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 工作流ID
let version = 56; // Number | 版本号
apiInstance.apiWorkflowIdVersionsVersionRollbackPost(id, version).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 工作流ID | 
 **version** | **Number**| 版本号 | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiWorkflowModelsGet

> UtilsResponse apiWorkflowModelsGet()

获取可用模型列表

获取工作流可用的模型列表

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.apiWorkflowModelsGet().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiWorkflowPost

> UtilsResponse apiWorkflowPost(data)

创建工作流

创建一个新的 AgentFlow 工作流

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoCreateAgentFlowReq(); // DtoCreateAgentFlowReq | 创建信息
apiInstance.apiWorkflowPost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoCreateAgentFlowReq**](DtoCreateAgentFlowReq.md)| 创建信息 | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiWorkflowPublicGet

> UtilsResponse apiWorkflowPublicGet(page, limit, opts)

获取已发布工作流列表

获取状态为 published 的工作流列表，供客户端浏览

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let page = 56; // Number | 页码
let limit = 56; // Number | 每页数量
let opts = {
  'name': "name_example", // String | 工作流名称
  'category': "category_example" // String | 分类
};
apiInstance.apiWorkflowPublicGet(page, limit, opts).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **page** | **Number**| 页码 | 
 **limit** | **Number**| 每页数量 | 
 **name** | **String**| 工作流名称 | [optional] 
 **category** | **String**| 分类 | [optional] 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiWorkflowPublicIdGet

> ApiWorkflowPublicIdGet200Response apiWorkflowPublicIdGet(id)

获取已发布工作流详情

获取已发布工作流详情，包含拓扑数据用于解析 inputSchema

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let id = 56; // Number | 工作流ID
apiInstance.apiWorkflowPublicIdGet(id).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **id** | **Number**| 工作流ID | 

### Return type

[**ApiWorkflowPublicIdGet200Response**](ApiWorkflowPublicIdGet200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiWorkflowTemplatesClonePost

> UtilsResponse apiWorkflowTemplatesClonePost(data)

克隆模板

从模板创建工作流

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoCloneTemplateReq(); // DtoCloneTemplateReq | 克隆信息
apiInstance.apiWorkflowTemplatesClonePost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoCloneTemplateReq**](DtoCloneTemplateReq.md)| 克隆信息 | 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiWorkflowTemplatesGet

> UtilsResponse apiWorkflowTemplatesGet(page, limit, opts)

获取模板列表

获取工作流模板市场

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let page = 56; // Number | 页码
let limit = 56; // Number | 每页数量
let opts = {
  'category': "category_example", // String | 模板分类
  'name': "name_example" // String | 模板名称
};
apiInstance.apiWorkflowTemplatesGet(page, limit, opts).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **page** | **Number**| 页码 | 
 **limit** | **Number**| 每页数量 | 
 **category** | **String**| 模板分类 | [optional] 
 **name** | **String**| 模板名称 | [optional] 

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiWorkflowTemplatesPost

> ApiWorkflowTemplatesPost200Response apiWorkflowTemplatesPost(data)

创建模板

从工作流创建模板

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoCreateTemplateReq(); // DtoCreateTemplateReq | 模板信息
apiInstance.apiWorkflowTemplatesPost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoCreateTemplateReq**](DtoCreateTemplateReq.md)| 模板信息 | 

### Return type

[**ApiWorkflowTemplatesPost200Response**](ApiWorkflowTemplatesPost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## apiWorkflowToolsGet

> UtilsResponse apiWorkflowToolsGet()

获取可用工具列表

获取工作流可用的工具列表

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.apiWorkflowToolsGet().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

[**UtilsResponse**](UtilsResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json


## apiWorkflowValidatePost

> ApiWorkflowValidatePost200Response apiWorkflowValidatePost(data)

校验工作流拓扑

对传入的工作流拓扑 JSON 进行结构合法性校验

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
let data = new TxingAiApi.DtoValidateWorkflowReq(); // DtoValidateWorkflowReq | 拓扑数据
apiInstance.apiWorkflowValidatePost(data).then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **data** | [**DtoValidateWorkflowReq**](DtoValidateWorkflowReq.md)| 拓扑数据 | 

### Return type

[**ApiWorkflowValidatePost200Response**](ApiWorkflowValidatePost200Response.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json


## robotsTxtGet

> String robotsTxtGet()

站点爬虫协议（公开）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.robotsTxtGet().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

**String**

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/xml, text/plain


## robotsTxtGet_0

> String robotsTxtGet_0()

站点爬虫协议（公开）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.robotsTxtGet_0().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

**String**

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/xml, text/plain


## sitemapXmlGet

> String sitemapXmlGet()

站点爬虫协议（公开）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.sitemapXmlGet().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

**String**

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/xml, text/plain


## sitemapXmlGet_0

> String sitemapXmlGet_0()

站点爬虫协议（公开）

### Example

```javascript
import TxingAiApi from 'txing_ai_api';

let apiInstance = new TxingAiApi.DefaultApi();
apiInstance.sitemapXmlGet_0().then((data) => {
  console.log('API called successfully. Returned data: ' + data);
}, (error) => {
  console.error(error);
});

```

### Parameters

This endpoint does not need any parameter.

### Return type

**String**

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/xml, text/plain

