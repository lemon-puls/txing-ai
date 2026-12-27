package dto

import (
	"txing-ai/internal/utils/page"
)

// 通用请求体包装（直接复用 domain 的 stats/media 等嵌套结构）

type UpdateAboutMeHeroReq struct {
	AvatarText string `json:"avatarText" binding:"required"`
	// 头像图片 COS key；空串表示不使用图片头像（回落到 avatarText）
	// COS key of the avatar image; empty falls back to avatarText
	AvatarImage    string   `json:"avatarImage"`
	StatusText     string   `json:"statusText"`
	Name           string   `json:"name" binding:"required"`
	Subtitle       string   `json:"subtitle"`
	QuickQuestions []string `json:"quickQuestions"`
}

// === Floating Icon ===

type CreateAboutMeFloatingIconReq struct {
	Name   string `json:"name" binding:"required"`
	Symbol string `json:"symbol" binding:"required"`
	Sort   int    `json:"sort"`
}

type UpdateAboutMeFloatingIconReq struct {
	Name   string `json:"name"`
	Symbol string `json:"symbol"`
	Sort   int    `json:"sort"`
}

type ListAboutMeFloatingIconReq struct {
	page.PageRequest
}

// === Reason ===

type AboutMeReasonQuestionReq struct {
	Pre  string `json:"pre"`
	Hl   string `json:"hl"`
	Post string `json:"post"`
}

type CreateAboutMeReasonReq struct {
	Emoji string   `json:"emoji" binding:"required"`
	Title string   `json:"title" binding:"required"`
	Desc  string   `json:"desc" binding:"required"`
	Tags  []string `json:"tags"`
	Stats []struct {
		Value string `json:"value"`
		Label string `json:"label"`
	} `json:"stats"`
	Question *AboutMeReasonQuestionReq `json:"question"`
	Points   []string                  `json:"points"`
	Sort     int                       `json:"sort"`
}

type UpdateAboutMeReasonReq struct {
	Emoji string   `json:"emoji"`
	Title string   `json:"title"`
	Desc  string   `json:"desc"`
	Tags  []string `json:"tags"`
	Stats []struct {
		Value string `json:"value"`
		Label string `json:"label"`
	} `json:"stats"`
	Question *AboutMeReasonQuestionReq `json:"question"`
	Points   []string                  `json:"points"`
	Sort     int                       `json:"sort"`
}

type ListAboutMeReasonReq struct {
	page.PageRequest
}

// === Skill ===

type CreateAboutMeSkillReq struct {
	Category string   `json:"category" binding:"required"`
	IconKey  string   `json:"iconKey" binding:"required"`
	Tags     []string `json:"tags"`
	Level    int      `json:"level"`
	Sort     int      `json:"sort"`
}

type UpdateAboutMeSkillReq struct {
	Category string   `json:"category"`
	IconKey  string   `json:"iconKey"`
	Tags     []string `json:"tags"`
	Level    int      `json:"level"`
	Sort     int      `json:"sort"`
}

type ListAboutMeSkillReq struct {
	page.PageRequest
}

// === Project ===

// AboutMeMediaReq 项目媒体项（只传 COS key，URL 由后端读取时签名生成）
type AboutMeMediaReq struct {
	Type    string `json:"type"`
	Key     string `json:"key"`
	Caption string `json:"caption"`
}

// AboutMeCoverMediaReq 封面轮播项（图片/视频混合）
type AboutMeCoverMediaReq struct {
	Type string `json:"type"`
	Key  string `json:"key"`
}

type CreateAboutMeProjectReq struct {
	Name       string                 `json:"name" binding:"required"`
	Desc       string                 `json:"desc" binding:"required"`
	IconKey    string                 `json:"iconKey" binding:"required"`
	Gradient   string                 `json:"gradient"`
	Tags       []string               `json:"tags"`
	Link       string                 `json:"link"`
	Badge      string                 `json:"badge"`
	Category   string                 `json:"category" binding:"required,oneof=company personal"`
	Highlights []string               `json:"highlights"`
	Media      []AboutMeMediaReq      `json:"media"`
	CoverMedia []AboutMeCoverMediaReq `json:"coverMedia"`
	TechStack  []struct {
		Name string `json:"name"`
		Icon string `json:"icon"`
	} `json:"techStack"`
	Architecture string `json:"architecture"`
	Features     []struct {
		Icon   string `json:"icon"`
		Title  string `json:"title"`
		Desc   string `json:"desc"`
		Detail string `json:"detail"`
	} `json:"features"`
	ShowPromo bool `json:"showPromo"`
	Sort      int  `json:"sort"`
}

type UpdateAboutMeProjectReq struct {
	Name       string                 `json:"name"`
	Desc       string                 `json:"desc"`
	IconKey    string                 `json:"iconKey"`
	Gradient   string                 `json:"gradient"`
	Tags       []string               `json:"tags"`
	Link       string                 `json:"link"`
	Badge      string                 `json:"badge"`
	Category   string                 `json:"category" binding:"omitempty,oneof=company personal"`
	Highlights []string               `json:"highlights"`
	Media      []AboutMeMediaReq      `json:"media"`
	CoverMedia []AboutMeCoverMediaReq `json:"coverMedia"`
	TechStack  []struct {
		Name string `json:"name"`
		Icon string `json:"icon"`
	} `json:"techStack"`
	Architecture string `json:"architecture"`
	Features     []struct {
		Icon   string `json:"icon"`
		Title  string `json:"title"`
		Desc   string `json:"desc"`
		Detail string `json:"detail"`
	} `json:"features"`
	ShowPromo bool `json:"showPromo"`
	Sort      int  `json:"sort"`
}

type ListAboutMeProjectReq struct {
	page.PageRequest
}

// === Timeline ===

type CreateAboutMeTimelineReq struct {
	Time  string   `json:"time" binding:"required"`
	Title string   `json:"title" binding:"required"`
	Desc  string   `json:"desc" binding:"required"`
	Tags  []string `json:"tags"`
	Sort  int      `json:"sort"`
}

type UpdateAboutMeTimelineReq struct {
	Time  string   `json:"time"`
	Title string   `json:"title"`
	Desc  string   `json:"desc"`
	Tags  []string `json:"tags"`
	Sort  int      `json:"sort"`
}

type ListAboutMeTimelineReq struct {
	page.PageRequest
}

// === Contact ===

type UpdateAboutMeContactReq struct {
	Title string `json:"title" binding:"required"`
	Desc  string `json:"desc"`
	Links []struct {
		IconKey string `json:"iconKey"`
		Label   string `json:"label"`
		URL     string `json:"url"`
	} `json:"links"`
}

// === Film ===

// AboutMeFilmShotReq 影片真实界面截图（只传 COS key，URL 由后端签名生成）
type AboutMeFilmShotReq struct {
	Key     string `json:"key"`
	Caption string `json:"caption"`
}

type UpdateAboutMeFilmReq struct {
	Enabled bool                   `json:"enabled"`
	Content map[string]interface{} `json:"content"`
	Shots   []AboutMeFilmShotReq   `json:"shots"`
}
