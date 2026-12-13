package site

import "testing"

func TestBreadcrumbsLinkGroupLabels(t *testing.T) {
	items := []*NavItem{
		{Title: "琥珀书", Children: []*NavItem{
			{Title: "栏目介绍", URL: "/posts/amber-book/"},
			{Title: "Rust", Children: []*NavItem{
				{Title: "Rust 目录", URL: "/posts/amber-book/rust/"},
				{Title: "基础", Children: []*NavItem{
					{Title: "01 工具链", URL: "/posts/amber-book/rust/toolchain/"},
					{Title: "02 类型", URL: "/posts/amber-book/rust/types/"},
				}},
			}},
		}},
	}

	crumbs := breadcrumbsFor(items, "/posts/amber-book/rust/types/", "首页", "")
	want := []Breadcrumb{
		{Title: "首页", URL: "/"},
		{Title: "琥珀书", URL: "/posts/amber-book/"},
		{Title: "Rust", URL: "/posts/amber-book/rust/"},
		{Title: "基础", URL: "/posts/amber-book/rust/toolchain/"},
		{Title: "02 类型", Current: true},
	}
	if len(crumbs) != len(want) {
		t.Fatalf("crumbs = %+v; want %+v", crumbs, want)
	}
	for i := range want {
		if crumbs[i] != want[i] {
			t.Fatalf("crumb %d = %+v; want %+v", i, crumbs[i], want[i])
		}
	}

	// When a group's first page is the current page, omit that group label
	// rather than producing a link to the page itself.
	crumbs = breadcrumbsFor(items, "/posts/amber-book/rust/toolchain/", "首页", "")
	for _, c := range crumbs {
		if c.Title == "基础" {
			t.Fatalf("current group should be omitted: %+v", crumbs)
		}
	}
}
