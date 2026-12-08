package site

import (
	"encoding/xml"
	"fmt"
	"strings"
	"time"
)

type rssFeed struct {
	XMLName xml.Name   `xml:"rss"`
	Version string     `xml:"version,attr"`
	Channel rssChannel `xml:"channel"`
}

type rssChannel struct {
	Title         string    `xml:"title"`
	Link          string    `xml:"link"`
	Description   string    `xml:"description"`
	Language      string    `xml:"language,omitempty"`
	LastBuildDate string    `xml:"lastBuildDate,omitempty"`
	Items         []rssItem `xml:"item"`
}

type rssItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	GUID        string `xml:"guid"`
	PubDate     string `xml:"pubDate,omitempty"`
	Description string `xml:"description"`
}

// feedFingerprint hashes everything the feed renders except the volatile
// lastBuildDate, so an unchanged site keeps its previous feed (and timestamp).
func feedFingerprint(cfg *Config, posts []*Post) string {
	parts := []string{"feed", cacheVersionString(), cfg.BaseURL, cfg.Title, cfg.Description, cfg.Language}
	for _, p := range posts {
		parts = append(parts, p.Title, p.URL, p.Summary, p.Date.UTC().Format(time.RFC3339Nano))
	}
	return hashStrings(parts...)
}

func buildFeed(cfg *Config, site SiteInfo, posts []*Post, now time.Time) ([]byte, error) {
	feed := rssFeed{
		Version: "2.0",
		Channel: rssChannel{
			Title:         site.Title,
			Link:          cfg.BaseURLPath("/"),
			Description:   site.Description,
			Language:      site.Language,
			LastBuildDate: now.Format(time.RFC1123Z),
		},
	}
	for _, p := range posts {
		link := cfg.BaseURLPath(p.URL)
		item := rssItem{
			Title:       p.Title,
			Link:        link,
			GUID:        link,
			Description: p.Summary,
		}
		if !p.Date.IsZero() {
			item.PubDate = p.Date.Format(time.RFC1123Z)
		}
		feed.Channel.Items = append(feed.Channel.Items, item)
	}

	out, err := xml.MarshalIndent(feed, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode feed: %w", err)
	}
	return append([]byte(xml.Header), out...), nil
}

type sitemapEntry struct {
	path    string
	lastmod time.Time
}

func buildSitemap(cfg *Config, posts []*Post, tags []*Tag, homePages int, hasChangelog bool, now time.Time) []byte {
	var entries []sitemapEntry
	entries = append(entries,
		sitemapEntry{path: "/", lastmod: now},
		sitemapEntry{path: "/posts/", lastmod: now},
		sitemapEntry{path: "/archive/", lastmod: now},
		sitemapEntry{path: "/tags/", lastmod: now},
	)
	if hasChangelog {
		entries = append(entries, sitemapEntry{path: "/changelog/", lastmod: now})
	}
	for i := 2; i <= homePages; i++ {
		entries = append(entries, sitemapEntry{path: fmt.Sprintf("/page/%d/", i), lastmod: now})
	}
	for _, tag := range tags {
		entries = append(entries, sitemapEntry{path: tag.URL, lastmod: now})
	}
	for _, p := range posts {
		lastmod := p.Date
		if lastmod.IsZero() {
			lastmod = now
		}
		entries = append(entries, sitemapEntry{path: p.URL, lastmod: lastmod})
	}

	var b strings.Builder
	b.WriteString(xml.Header)
	b.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	for _, e := range entries {
		b.WriteString("  <url><loc>")
		writeXMLText(&b, cfg.BaseURLPath(e.path))
		b.WriteString("</loc>")
		if !e.lastmod.IsZero() {
			b.WriteString("<lastmod>")
			b.WriteString(e.lastmod.Format("2006-01-02"))
			b.WriteString("</lastmod>")
		}
		b.WriteString("</url>\n")
	}
	b.WriteString("</urlset>\n")
	return []byte(b.String())
}

func writeXMLText(b *strings.Builder, s string) {
	var buf strings.Builder
	_ = xml.EscapeText(&buf, []byte(s))
	b.WriteString(buf.String())
}

// sitemapFingerprint hashes the sitemap's structure and post dates. The build
// timestamp is intentionally excluded so rebuilding an unchanged site keeps
// the existing file.
func sitemapFingerprint(cfg *Config, posts []*Post, tags []*Tag, homePages int, hasChangelog bool) string {
	parts := []string{"sitemap", cacheVersionString(), cfg.BaseURL, fmt.Sprintf("%d|%t", homePages, hasChangelog)}
	for _, tag := range tags {
		parts = append(parts, tag.URL)
	}
	for _, p := range posts {
		parts = append(parts, p.URL, p.Date.UTC().Format(time.RFC3339Nano))
	}
	return hashStrings(parts...)
}
