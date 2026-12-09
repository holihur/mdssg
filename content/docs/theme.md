---
title: 主题与移动端
date: 2026-12-09
tags: [docs]
description: 内置主题、模板数据、CSS 变量、自定义主题、明暗模式和移动端细节。
---

Mdssg 自带一套响应式明暗主题。可以只覆盖颜色，也可以提供完整模板替换布局。

## 内置主题结构

主题内嵌在二进制中，位于 `internal/site/theme/`：

```text
theme/
├── layout.html      # 公共 header/footer、postlist、pagination、navtree、toc
├── index.html       # 首页与分页
├── post.html        # 文章页与 Changelog
├── posts.html       # /posts/ 列表
├── tag.html         # 单个标签
├── tags.html        # 标签云
├── archive.html     # 归档
├── 404.html
└── static/
    └── style.css
```

`layout.html` 定义这些子模板：

| 模板 | 用途 |
| --- | --- |
| `header` / `footer` | 每个页面的开头与结尾 |
| `postlist` | 文章列表 |
| `pagination` | 首页分页 |
| `navtree` | 递归渲染站点目录树 |
| `toc` | 递归渲染页内目录 |

## 模板数据

| 字段 | 说明 |
| --- | --- |
| `.Site` | 标题、描述、作者、语言、BaseURL、页头/页脚 HTML、`Extra` |
| `.Post` | 当前文章；含 `TOC`、`ShowTOC`、`Content`、`Extra`、`PDFURL`、`MarkdownURL` 等 |
| `.Nav` | 当前页的导航树 `[]*NavItem`；节点含 `Title`、`URL`、`Children`、`Active`、`Trail` |
| `.Posts` / `.Tags` / `.Tag` / `.Years` / `.Pagination` | 列表页、标签页和归档页数据 |
| `.PrevPost` / `.NextPost` | 上一篇 / 下一篇 |
| `.Title` / `.Description` / `.CanonicalPath` / `.BodyClass` | 当前页面元信息 |
| `.Year` / `.Generated` | 构建年份与时间 |

完整定义见仓库中的 `internal/site/view.go` 和 `internal/site/nav.go`。

## 只改颜色

主题颜色集中在 CSS 变量里：

```css
:root {
  --fg: #1c1c1e;
  --bg: #ffffff;
  --muted: #6b7280;
  --accent: #0b6bcb;
  --border: #e5e7eb;
  --code-bg: #f6f8fa;
  --max-width: 46rem;
}
```

在项目 `static/style.css` 中覆盖即可，构建时项目静态资源最后复制，会覆盖主题同名文件：

```css
:root {
  --accent: #0f766e;
  --max-width: 50rem;
}

.content h2 {
  letter-spacing: 0;
}
```

这是最简单的定制方式，不需要维护整套模板。

## 完整自定义主题

设置 `themeDir`：

```json
{
  "themeDir": "themes/my-theme"
}
```

主题目录需要包含上表中的根模板，并通常提供自己的 `static/style.css`。页面只引用 `/static/style.css`，所以自定义主题要么提供该文件，要么在项目 `static/` 中覆盖。

如果缺少 `posts.html`，`/posts/` 会回退到 `index.html` 渲染。

## 页头与页脚

站点根目录的 `header.md` / `footer.md` 会渲染成 HTML，插入每个页面的 `<main>` 顶部和底部，对首页、文章页、标签页、归档页、Changelog 和 404 都生效。

```text
my-site/
├── site.json
├── header.md
├── footer.md
└── content/
```

- 支持完整 Markdown 与行内 HTML，适合放公告、简介、备案号、友链
- 文件不存在时静默跳过
- 用 `headerFile` / `footerFile` 改路径，设为 `-` / `none` 关闭
- 内容变化会让全站页面在增量构建中重新生成

## 明暗主题

- 页脚提供 **Auto / Light / Dark** 三个按钮
- 选择写入 `localStorage` 的 `mdssg-theme`
- Auto 使用 `prefers-color-scheme`，系统切换时即时响应
- 首次渲染前由 `<head>` 内联脚本应用已保存的主题，避免闪烁
- 移动端浏览器地址栏的 `theme-color` 会随当前主题更新

## 移动端适配

- `viewport-fit=cover` + `env(safe-area-inset-*)`：避开刘海、圆角和底部手势区
- 导航、目录摘要、文章列表、标签、分页、PDF 按钮、主题切换提升到约 44px 触控高度
- ≤480px 隐藏与站点标题重复的 Home 链接
- 目录树/TOC 折叠，展开限高 `70dvh` 并可独立滚动
- 正文 16px；目录和标签链接整行可点
- 代码块、表格、Mermaid 图横向滚动；Mermaid 宽图保留 24rem 最小宽度，避免标签缩得不可读
- `@media (hover: none)` 下标题锚点常显、复制按钮保持不透明
- 页脚版权与 Auto/Light/Dark 切换保持一行；≤480px 隐藏「Built with」说明，避免换行

## 打印与 reduced motion

- 打印时隐藏站点导航、目录树、TOC、分页、代码复制按钮和页脚
- `prefers-reduced-motion: reduce` 时关闭锚点和折叠箭头的过渡动画

## 可访问性

- 站点树使用 `<nav aria-label="Site pages">`，当前页带 `aria-current="page"`
- 主题切换按钮带 `aria-pressed`
- 目录使用原生 `<details>/<summary>`，支持键盘和读屏
- 跳转链接、按钮和表单控件都有可见焦点样式
