package site

import (
	"sort"
	"strings"
)

// assignTags builds the site-wide tag list and attaches tags to posts.
func assignTags(posts []*Post) []*Tag {
	counts := make(map[string]int)
	for _, p := range posts {
		for _, name := range p.tagNames {
			counts[name]++
		}
	}

	names := make([]string, 0, len(counts))
	for name := range counts {
		names = append(names, name)
	}
	sort.Strings(names)

	used := make(map[string]bool, len(names))
	byName := make(map[string]*Tag, len(names))
	tags := make([]*Tag, 0, len(names))
	for _, name := range names {
		slug := Slugify(name)
		if slug == "" {
			slug = "tag"
		}
		base := slug
		for n := 2; used[slug]; n++ {
			slug = base + "-" + itoa(n)
		}
		used[slug] = true
		tag := &Tag{Name: name, Slug: slug, URL: "/tags/" + slug + "/", Count: counts[name]}
		byName[name] = tag
		tags = append(tags, tag)
	}

	for _, p := range posts {
		seen := make(map[string]bool, len(p.tagNames))
		for _, name := range p.tagNames {
			if seen[name] {
				continue
			}
			seen[name] = true
			if tag := byName[name]; tag != nil {
				p.Tags = append(p.Tags, tag)
			}
		}
	}

	sort.SliceStable(tags, func(i, j int) bool {
		if tags[i].Count != tags[j].Count {
			return tags[i].Count > tags[j].Count
		}
		return strings.ToLower(tags[i].Name) < strings.ToLower(tags[j].Name)
	})
	return tags
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
