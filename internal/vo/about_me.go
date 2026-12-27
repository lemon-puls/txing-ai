package vo

import (
	"encoding/json"
	"time"

	"txing-ai/internal/domain"
)

// AboutMeHeroVO 关于我 - Hero 视图对象
// About Me Hero view object
type AboutMeHeroVO struct {
	Id         int64  `json:"id"`
	AvatarText string `json:"avatarText"`
	// AvatarImage 头像图片的临时签名下载 URL（前端直接可用）；AvatarImageKey 为 COS 对象 key（管理端回填表单用）
	// AvatarImage is the signed temporary download URL; AvatarImageKey is the raw COS key (admin form round-trip)
	AvatarImage    string    `json:"avatarImage"`
	AvatarImageKey string    `json:"avatarImageKey"`
	StatusText     string    `json:"statusText"`
	Name           string    `json:"name"`
	Subtitle       string    `json:"subtitle"`
	QuickQuestions []string  `json:"quickQuestions"`
	CreateAt       time.Time `json:"createAt"`
	UpdateAt       time.Time `json:"updateAt"`
}

func ToAboutMeHeroVO(h domain.AboutMeHero) AboutMeHeroVO {
	quick := h.QuickQuestions
	if quick == nil {
		quick = []string{}
	}
	return AboutMeHeroVO{
		Id:             h.Id,
		AvatarText:     h.AvatarText,
		AvatarImage:    h.AvatarImage,
		AvatarImageKey: h.AvatarImage,
		StatusText:     h.StatusText,
		Name:           h.Name,
		Subtitle:       h.Subtitle,
		QuickQuestions: quick,
		CreateAt:       h.CreateTime,
		UpdateAt:       h.UpdateTime,
	}
}

// AboutMeFloatingIconVO 浮动图标视图对象
// Floating icon view object
type AboutMeFloatingIconVO struct {
	Id     int64  `json:"id"`
	Name   string `json:"name"`
	Symbol string `json:"symbol"`
	Sort   int    `json:"sort"`
}

func ToAboutMeFloatingIconVO(f domain.AboutMeFloatingIcon) AboutMeFloatingIconVO {
	return AboutMeFloatingIconVO{
		Id:     f.Id,
		Name:   f.Name,
		Symbol: f.Symbol,
		Sort:   f.Sort,
	}
}

func ToAboutMeFloatingIconVOs(items []domain.AboutMeFloatingIcon) []AboutMeFloatingIconVO {
	out := make([]AboutMeFloatingIconVO, 0, len(items))
	for _, it := range items {
		out = append(out, ToAboutMeFloatingIconVO(it))
	}
	return out
}

// AboutMeReasonVO 为什么选择我视图对象
type AboutMeReasonVO struct {
	Id       int64                     `json:"id"`
	Emoji    string                    `json:"emoji"`
	Title    string                    `json:"title"`
	Desc     string                    `json:"desc"`
	Tags     []string                  `json:"tags"`
	Stats    []AboutMeStatItem         `json:"stats"`
	Question AboutMeReasonQuestionItem `json:"question"`
	Points   []string                  `json:"points"`
	Sort     int                       `json:"sort"`
}

type AboutMeReasonQuestionItem struct {
	Pre  string `json:"pre"`
	Hl   string `json:"hl"`
	Post string `json:"post"`
}

type AboutMeStatItem struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

func ToAboutMeReasonVO(r domain.AboutMeReason) AboutMeReasonVO {
	stats := make([]AboutMeStatItem, 0, len(r.Stats))
	for _, s := range r.Stats {
		stats = append(stats, AboutMeStatItem{Value: s.Value, Label: s.Label})
	}
	tags := r.Tags
	if tags == nil {
		tags = []string{}
	}
	points := r.Points
	if points == nil {
		points = []string{}
	}
	return AboutMeReasonVO{
		Id:    r.Id,
		Emoji: r.Emoji,
		Title: r.Title,
		Desc:  r.Desc,
		Tags:  tags,
		Stats: stats,
		Question: AboutMeReasonQuestionItem{
			Pre:  r.Question.Pre,
			Hl:   r.Question.Hl,
			Post: r.Question.Post,
		},
		Points: points,
		Sort:   r.Sort,
	}
}

func ToAboutMeReasonVOs(items []domain.AboutMeReason) []AboutMeReasonVO {
	out := make([]AboutMeReasonVO, 0, len(items))
	for _, it := range items {
		out = append(out, ToAboutMeReasonVO(it))
	}
	return out
}

// AboutMeSkillVO 技能视图对象
type AboutMeSkillVO struct {
	Id       int64    `json:"id"`
	Category string   `json:"category"`
	IconKey  string   `json:"iconKey"`
	Tags     []string `json:"tags"`
	Level    int      `json:"level"`
	Sort     int      `json:"sort"`
}

func ToAboutMeSkillVO(s domain.AboutMeSkill) AboutMeSkillVO {
	tags := s.Tags
	if tags == nil {
		tags = []string{}
	}
	return AboutMeSkillVO{
		Id:       s.Id,
		Category: s.Category,
		IconKey:  s.IconKey,
		Tags:     tags,
		Level:    s.Level,
		Sort:     s.Sort,
	}
}

func ToAboutMeSkillVOs(items []domain.AboutMeSkill) []AboutMeSkillVO {
	out := make([]AboutMeSkillVO, 0, len(items))
	for _, it := range items {
		out = append(out, ToAboutMeSkillVO(it))
	}
	return out
}

// AboutMeProjectVO 作品视图对象
type AboutMeProjectVO struct {
	Id           int64                   `json:"id"`
	Name         string                  `json:"name"`
	Desc         string                  `json:"desc"`
	IconKey      string                  `json:"iconKey"`
	Gradient     string                  `json:"gradient"`
	Tags         []string                `json:"tags"`
	Link         string                  `json:"link"`
	Badge        string                  `json:"badge"`
	Category     string                  `json:"category"` // 项目类别 company/personal
	Highlights   []string                `json:"highlights"`
	Media        []AboutMeMediaItem      `json:"media"`
	CoverMedia   []AboutMeCoverMediaItem `json:"coverMedia"`
	TechStack    []AboutMeTechItem       `json:"techStack"`
	Architecture string                  `json:"architecture"` // 系统架构总览(Markdown,支持mermaid) / architecture overview
	Features     []AboutMeFeatureItem    `json:"features"`
	ShowPromo    bool                    `json:"showPromo"`
	Sort         int                     `json:"sort"`
}

type AboutMeMediaItem struct {
	Type    string `json:"type"`
	Key     string `json:"key"` // COS 对象 key（落库值）
	URL     string `json:"url"` // 带签名的临时访问 URL
	Caption string `json:"caption"`
}

// AboutMeCoverMediaItem 封面轮播项（图片/视频混合）
type AboutMeCoverMediaItem struct {
	Type string `json:"type"`
	Key  string `json:"key"`
	URL  string `json:"url"`
}

type AboutMeTechItem struct {
	Name string `json:"name"`
	Icon string `json:"icon"`
}

type AboutMeFeatureItem struct {
	Icon   string `json:"icon"`
	Title  string `json:"title"`
	Desc   string `json:"desc"`
	Detail string `json:"detail"` // 详细设计（可空 / optional expanded detail）
}

func ToAboutMeProjectVO(p domain.AboutMeProject) AboutMeProjectVO {
	media := make([]AboutMeMediaItem, 0, len(p.Media))
	for _, m := range p.Media {
		media = append(media, AboutMeMediaItem{Type: m.Type, Key: m.Key, URL: m.URL, Caption: m.Caption})
	}
	coverMedia := make([]AboutMeCoverMediaItem, 0, len(p.CoverMedia))
	for _, m := range p.CoverMedia {
		coverMedia = append(coverMedia, AboutMeCoverMediaItem{Type: m.Type, Key: m.Key, URL: m.URL})
	}
	tech := make([]AboutMeTechItem, 0, len(p.TechStack))
	for _, t := range p.TechStack {
		tech = append(tech, AboutMeTechItem{Name: t.Name, Icon: t.Icon})
	}
	feats := make([]AboutMeFeatureItem, 0, len(p.Features))
	for _, f := range p.Features {
		feats = append(feats, AboutMeFeatureItem{Icon: f.Icon, Title: f.Title, Desc: f.Desc, Detail: f.Detail})
	}
	tags := p.Tags
	if tags == nil {
		tags = []string{}
	}
	highlights := p.Highlights
	if highlights == nil {
		highlights = []string{}
	}
	return AboutMeProjectVO{
		Id:           p.Id,
		Name:         p.Name,
		Desc:         p.Desc,
		IconKey:      p.IconKey,
		Gradient:     p.Gradient,
		Tags:         tags,
		Link:         p.Link,
		Badge:        p.Badge,
		Category:     p.Category,
		Highlights:   highlights,
		Media:        media,
		CoverMedia:   coverMedia,
		TechStack:    tech,
		Architecture: p.Architecture,
		Features:     feats,
		ShowPromo:    p.ShowPromo,
		Sort:         p.Sort,
	}
}

func ToAboutMeProjectVOs(items []domain.AboutMeProject) []AboutMeProjectVO {
	out := make([]AboutMeProjectVO, 0, len(items))
	for _, it := range items {
		out = append(out, ToAboutMeProjectVO(it))
	}
	return out
}

// AboutMeTimelineVO 时间线条目视图对象
type AboutMeTimelineVO struct {
	Id    int64    `json:"id"`
	Time  string   `json:"time"`
	Title string   `json:"title"`
	Desc  string   `json:"desc"`
	Tags  []string `json:"tags"`
	Sort  int      `json:"sort"`
}

func ToAboutMeTimelineVO(t domain.AboutMeTimeline) AboutMeTimelineVO {
	tags := t.Tags
	if tags == nil {
		tags = []string{}
	}
	return AboutMeTimelineVO{
		Id:    t.Id,
		Time:  t.Time,
		Title: t.Title,
		Desc:  t.Desc,
		Tags:  tags,
		Sort:  t.Sort,
	}
}

func ToAboutMeTimelineVOs(items []domain.AboutMeTimeline) []AboutMeTimelineVO {
	out := make([]AboutMeTimelineVO, 0, len(items))
	for _, it := range items {
		out = append(out, ToAboutMeTimelineVO(it))
	}
	return out
}

// AboutMeContactVO 联系区视图对象
type AboutMeContactVO struct {
	Id    int64                `json:"id"`
	Title string               `json:"title"`
	Desc  string               `json:"desc"`
	Links []AboutMeContactLink `json:"links"`
}

type AboutMeContactLink struct {
	IconKey string `json:"iconKey"`
	Label   string `json:"label"`
	URL     string `json:"url"`
}

func ToAboutMeContactVO(c domain.AboutMeContact) AboutMeContactVO {
	links := make([]AboutMeContactLink, 0, len(c.Links))
	for _, l := range c.Links {
		links = append(links, AboutMeContactLink{IconKey: l.IconKey, Label: l.Label, URL: l.URL})
	}
	return AboutMeContactVO{
		Id:    c.Id,
		Title: c.Title,
		Desc:  c.Desc,
		Links: links,
	}
}

// AboutMeSnapshotVO 关于我页面整体快照（公开端点返回）
// Aggregated about me snapshot returned by GET /api/about
type AboutMeSnapshotVO struct {
	Hero         AboutMeHeroVO           `json:"hero"`
	FloatingIcon []AboutMeFloatingIconVO `json:"floatingIcons"`
	Reasons      []AboutMeReasonVO       `json:"reasons"`
	Skills       []AboutMeSkillVO        `json:"skills"`
	Projects     []AboutMeProjectVO      `json:"projects"`
	Timeline     []AboutMeTimelineVO     `json:"timeline"`
	Contact      AboutMeContactVO        `json:"contact"`
	Film         *AboutMeFilmVO          `json:"film,omitempty"`
}

// AboutMeFilmShotVO 影片截图视图对象
type AboutMeFilmShotVO struct {
	Key     string `json:"key"`
	URL     string `json:"url"`
	Caption string `json:"caption"`
}

// AboutMeFilmVO 自我介绍影片视图对象（Content 原样下发 JSON 对象）
type AboutMeFilmVO struct {
	Enabled bool                   `json:"enabled"`
	Content map[string]interface{} `json:"content"`
	Shots   []AboutMeFilmShotVO    `json:"shots"`
}

func ToAboutMeFilmVO(f *domain.AboutMeFilm) AboutMeFilmVO {
	var content map[string]interface{}
	if f.Content != "" {
		if err := json.Unmarshal([]byte(f.Content), &content); err != nil {
			content = nil
		}
	}
	if content == nil {
		content = map[string]interface{}{}
	}
	shots := make([]AboutMeFilmShotVO, 0, len(f.Shots))
	for _, s := range f.Shots {
		shots = append(shots, AboutMeFilmShotVO{Key: s.Key, URL: s.URL, Caption: s.Caption})
	}
	return AboutMeFilmVO{
		Enabled: f.Enabled,
		Content: content,
		Shots:   shots,
	}
}
