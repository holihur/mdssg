---
title: 主题与移动端
date: 2026-12-09
tags: [docs]
description: 内置主题、模板数据、CSS 变量、自定义主题、明暗模式和移动端细节。
---

Mdssg 自带一套响应式明暗主题。主题系统支持：

- 使用内嵌默认主题
- 按名字选择 `themes/<name>`
- 只覆盖部分模板，其余回退到默认主题
- 用 `theme.json` 暴露主题元数据
- 用项目 `static/` 做最后覆盖

主题的加载顺序是：

```text
内嵌默认主题 -> themes/<name>（或 themeDir） -> 项目 static/
```

后面的层覆盖前面的同名文件。

## 选择主题

```json
{
  "theme": "terminal",
  "themesDir": "themes"
}
```

对应：

```text
my-site/
└── themes/
    └── terminal/
        ├── theme.json
        ├── post.html          # 可选：只覆盖文章页
        └── static/
            └── style.css      # 可选：覆盖默认样式
```

- `theme` 为空、`default` 或 `embedded` 时使用内嵌主题
- `theme` 只接受目录名，不能包含 `/` 或 `..`
- `themeDir` 是显式路径，适合旧项目或完整主题；不要和 `theme` 同时设置
- `themesDir` 默认是 `themes`

## 只覆盖一部分

自定义主题不需要复制全部模板。Mdssg 先加载内嵌模板，再用主题中的同名文件覆盖：

```text
themes/terminal/
├── layout.html      # 只改 header/footer，postlist 等仍用默认
└── post.html        # 只改文章页
```

如果主题缺少 `index.html`、`search.html` 等模板，会自动使用内嵌版本。这样升级默认主题时，自定义主题不会因为缺少新模板而构建失败。

静态资源同理：先复制内嵌 `static/`，再复制主题 `static/`，最后复制项目 `static/`。因此：

- 主题可以只提供 `static/style.css`
- 项目可以用 `static/style.css` 做最后微调
- 主题的 `style.css` 会整体替换内嵌 `style.css`，不是 CSS 合并

## theme.json

主题目录可选地放一个 `theme.json`：

```json
{
  "name": "Terminal",
  "version": "1.0.0",
  "author": "Your Name",
  "description": "A compact terminal-inspired theme",
  "config": {
    "accent": "#0f766e"
  }
}
```

字段会暴露给模板：

```html
<html data-theme-name="{{.Site.Theme.Name}}">
<p>{{.Site.Theme.Description}}</p>
<a href="...">{{index .Site.Theme.Config "accent"}}</a>
```

`theme.json` 变化会让模板缓存失效；它不会自动生成 CSS 变量，主题需要在模板或静态 CSS 中读取/使用这些配置。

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

在项目 `static/style.css` 中覆盖即可。构建时项目静态资源最后复制，会覆盖主题同名文件：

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

需要完全控制时，用 `themeDir` 指向一个目录：

```json
{
  "themeDir": "themes/my-theme"
}
```

模板仍然按“内嵌 -> themeDir -> static”分层：

- 只放需要改的模板即可
- 想完全替换，就提供同名模板和 `static/style.css`
- 缺失模板自动回退到内嵌版本
- 如果缺少 `posts.html`，`/posts/` 会回退到 `index.html` 渲染

`themeDir` 和 `theme` 不要同时设置；前者是显式路径，后者是按名字查找。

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

## 界面文案

- 主题会按 `site.json` 的 `language` 自动选择中文或英文文案
- 覆盖导航、目录、分页、导出菜单、搜索、反馈、主题切换和 `aria-label`
- 其他语言回退到英文；也可以在自定义主题中覆盖 `t` / `tf` 模板函数

## 移动端适配

- `viewport-fit=cover` + `env(safe-area-inset-*)`：避开刘海、圆角和底部手势区
- 导航、目录摘要、文章列表、标签、分页、导出菜单、搜索和主题切换提升到约 44px 触控高度
- ≤640px 隐藏与站点标题重复的 Home 链接
- 窄屏把目录树和 TOC 收进吸顶「目录 / 本页」按钮，点击打开底部抽屉
- 正文 16px；目录和标签链接整行可点
- 代码块、表格、Mermaid 图横向滚动；Mermaid 宽图保留 24rem 最小宽度，避免标签缩得不可读
- `@media (hover: none)` 下标题锚点常显、复制按钮保持不透明
- 页脚版权与 Auto/Light/Dark 切换保持一行；≤480px 隐藏「Built with」说明，避免换行
- 顶部阅读进度条、回到顶部按钮和文章末尾的「这页有帮助吗」反馈都使用 44px 触控尺寸
- 无 JavaScript 时不显示抽屉按钮，桌面目录树/页内目录会回退为可展开的普通目录块；搜索页提示浏览全部文章

## 打印与 reduced motion

- 打印时隐藏站点导航、目录树、TOC、分页、代码复制按钮和页脚
- `prefers-reduced-motion: reduce` 时关闭锚点和折叠箭头的过渡动画

## 可访问性

- 站点树使用 `<nav aria-label="Site pages">`，当前页带 `aria-current="page"`
- 主题切换按钮带 `aria-pressed`
- 目录使用原生 `<details>/<summary>`，支持键盘和读屏
- 跳转链接、按钮和表单控件都有可见焦点样式
