package vo

// OpsBlogExecuteItemVO 运营助手批量发布并汇入知识库：单篇文章执行结果
type OpsBlogExecuteItemVO struct {
	ArticleId     int64  `json:"articleId"`
	Title         string `json:"title,omitempty"`
	ArticleStatus string `json:"articleStatus,omitempty"`
	AllowIngest   bool   `json:"allowIngest"`
	PublishedNow  bool   `json:"publishedNow"`
	SourceId      int64  `json:"sourceId,omitempty"`
	SourceStatus  string `json:"sourceStatus,omitempty"`
	Skipped       bool   `json:"skipped,omitempty"`
	Error         string `json:"error,omitempty"`
}

// OpsBlogExecuteVO 运营助手批量发布并汇入知识库：执行接口响应
type OpsBlogExecuteVO struct {
	Results   []OpsBlogExecuteItemVO `json:"results"`
	Succeeded int                    `json:"succeeded"`
	Failed    int                    `json:"failed"`
}

// OpsBlogStatusItemVO 运营助手批量发布并汇入知识库：单篇文章当前状态
type OpsBlogStatusItemVO struct {
	ArticleId          int64  `json:"articleId"`
	Title              string `json:"title,omitempty"`
	ArticleStatus      string `json:"articleStatus,omitempty"`
	AllowIngest        bool   `json:"allowIngest"`
	SourceId           int64  `json:"sourceId,omitempty"`
	SourceStatus       string `json:"sourceStatus"` // none/pending/ingesting/ingested/failed
	ErrorMsg           string `json:"errorMsg,omitempty"`
	DraftCount         int64  `json:"draftCount"`
	PublishedPageCount int64  `json:"publishedPageCount"`
	// Done 当前来源编译流程是否结束（ingested / failed / 无来源）
	Done bool `json:"done"`
	// Failed 流程是否失败（编译失败或无来源）
	Failed bool `json:"failed"`
}

// OpsBlogStatusVO 运营助手批量发布并汇入知识库：状态查询接口响应
type OpsBlogStatusVO struct {
	Results     []OpsBlogStatusItemVO `json:"results"`
	AllDone     bool                  `json:"allDone"`
	AllIngested bool                  `json:"allIngested"`
	HasFailed   bool                  `json:"hasFailed"`
}

// OpsBlogConfirmItemVO 运营助手批量发布并汇入知识库：单篇文章草稿确认结果
type OpsBlogConfirmItemVO struct {
	ArticleId int64  `json:"articleId"`
	SourceId  int64  `json:"sourceId,omitempty"`
	Confirmed int    `json:"confirmed"`
	Error     string `json:"error,omitempty"`
}

// OpsBlogConfirmVO 运营助手批量发布并汇入知识库：确认草稿接口响应
type OpsBlogConfirmVO struct {
	Results        []OpsBlogConfirmItemVO `json:"results"`
	TotalConfirmed int                    `json:"totalConfirmed"`
}
