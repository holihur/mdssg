---
title: 内容与 Front matter
date: 2026-12-09
tags: [docs]
description: 内容目录、URL、slug、front matter、草稿和摘要规则。
---

Mdssg 把 `contentDir` 下的每个 `.md` / `.markdown` 文件渲染成一篇文章。目录结构会保留在 URL 里，因此可以用普通文件夹组织文档。

## 目录与 URL

```text
content/
├── hello-world.md                 -> /posts/hello-world/
├── guides/
│   ├── index.md                   -> /posts/guides/
│   └── getting-started.md         -> /posts/guides/getting-started/
└── notes/
    └── deep/
        └── post.md                -> /posts/notes/deep/post/
```

- `index.md` 表示它所在的目录，不会重复目录名
- 目录名和文件名会经过 slug 化：保留 Unicode 字母与数字，其它字符变成 `-`
- 文件名以 `YYYY-MM-DD-` 开头时，日期会从文件名推导，slug 会去掉日期前缀
- PDF 和原始 Markdown 使用相同的嵌套路径

如果两篇文章得到相同 slug，构建会直接失败并指出冲突文件。

## Front matter

文件开头用 `---` 包裹一个 YAML 子集：

```markdown
---
title: 文章标题
date: 2026-12-09
tags: [go, markdown]
draft: false
description: 用于列表摘要与 meta description
slug: custom-slug
toc: true
author: 作者
template: post.html
---

正文……
```

| 字段 | 格式 / 别名 | 说明 |
| --- | --- | --- |
| `title` | 字符串 | 文章标题；为空时用正文第一个标题，再退回文件名 |
| `date` | `published`、`pubdate` | 发布日期；支持 `2026-12-09`、`2026-12-09 15:04`、RFC3339 等 |
| `updated` | `modified` | 可选更新时间，显示为「更新于」 |
| `tags` | `tag`、`categories` | 行内列表 `[go, web]` 或块列表 |
| `draft` | 布尔 | `true` / `yes` / `on` / `1` 视为草稿 |
| `description` | `summary`、`excerpt` | 列表摘要与 meta description；为空时截取正文 |
| `slug` | 字符串 | 覆盖由路径推导的 URL slug |
| `author` | 字符串 | 文章作者，模板中通过 `.Post.Author` 读取 |
| `template` | `layout` | 自定义文章模板；省略 `.html` 时会自动补上 |
| `toc` | 布尔 | `false` 关闭本文页内目录 |
| 其他键 | 字符串或列表 | 存入 `.Post.Extra`，模板可读取 |

支持的 front matter 语法只有标量、行内列表和块列表；不支持嵌套对象或多行字符串。

### 标签块列表

```yaml
tags:
  - go
  - markdown
```

### 日期格式

支持 `2026-12-09`、`2026/12/09`、`2026-12-09 15:04`、`2026-12-09 15:04:05` 和 RFC3339。没有时区的时间按 `timezone` 解析。

### 扩展字段

未知键不会报错，会进入 `.Post.Extra`：

```markdown
---
title: 文章
series: Go 静态站点
---

系列：{{ .Post.Extra.series }}
```

键名包含 `-` 时用 `{{ index .Post.Extra "series-name" }}` 读取。

## 默认值规则

- **标题**：front matter `title` → 正文第一个标题 → 文件名
- **日期**：front matter `date` → 文件名 `YYYY-MM-DD-` 前缀；都没有时归入“无日期”
- **slug**：front matter `slug` → 相对内容目录的路径 → 标题
- **摘要**：front matter `description` / `summary` / `excerpt` → 正文纯文本截断
- **阅读时间**：按每分钟 200 词估算，最少 1 分钟
- **页内目录**：存在 h2/h3 且 `toc` 不为 `false` 时生成

## 写作约定

文章页模板会单独渲染 `title` 作为 H1，因此正文建议从 `##` 开始，避免出现两个相同的 H1：

```markdown
---
title: 我的文章
---

引言段落。

## 第一节

正文。
```

## 草稿

```markdown
---
draft: true
---

尚未完成的文章。
```

草稿默认不参与构建，也不会出现在标签、归档、RSS、sitemap、PDF 和目录树中。需要预览时：

```bash
mdssg serve -drafts
mdssg build -drafts
```

## 生成的列表与归档

内容构建完成后会自动生成：

- 首页分页（`perPage` 条/页）
- `/posts/` 全站目录
- `/tags/` 标签云与 `/tags/<tag>/` 标签页
- `/archive/` 按年归档
- `/feed.xml`、`/sitemap.xml`、`/robots.txt`

排序统一按日期倒序；没有日期的文章排最后；同日期按标题排序。

## 页头、页脚与 Changelog

- 站点根目录的 `header.md` / `footer.md` 会渲染进每个页面的 `<main>` 顶部和底部，见[页头与页脚](/posts/docs/theme/#页头与页脚)
- `CHANGELOG.md` 会生成 `/changelog/` 栏目，可使用 front matter 覆盖标题与描述
- 原始 Markdown、PDF 与 `llms.txt` 的规则见[导出](/posts/docs/export/)
