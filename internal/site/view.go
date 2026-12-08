package site

import (
	"html/template"
	"time"
)

// SiteInfo is the site-wide metadata exposed to templates as .Site.
type SiteInfo struct {
	Title        string
	Description  string
	BaseURL      string
	Author       string
	Language     string
	AssetVersion string
	HasChangelog bool
	Header       template.HTML
	Footer       template.HTML
	Extra        map[string]any
}

// Pagination is the pagination state of a list page.
type Pagination struct {
	Page       int
	TotalPages int
	PrevURL    string
	NextURL    string
	HasPrev    bool
	HasNext    bool
}

// YearGroup groups archive posts by year.
type YearGroup struct {
	Year  int
	Posts []*Post
}

// PageData is passed to every page template.
type PageData struct {
	Site          SiteInfo
	Title         string
	Description   string
	CanonicalPath string
	BodyClass     string
	Posts         []*Post
	Post          *Post
	Tag           *Tag
	Tags          []*Tag
	Years         []YearGroup
	Nav           []*NavItem
	Pagination    Pagination
	PrevPost      *Post
	NextPost      *Post
	Year          int
	Generated     time.Time
}
