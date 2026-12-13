# Mdssg

**Mdssg** 是一个**纯 Go、零第三方依赖**的 Markdown 静态站点生成器。Markdown 解析、HTML 渲染、站点构建、标签/归档/RSS/sitemap、本地预览服务器全部使用 Go 标准库实现。

完整文档位于 [`content/docs/`](content/docs/)，构建后对应站点的 `/posts/docs/`；本 README 只保留项目概览。

## 目录

- **开始**：[特性](#特性) · [环境](#环境) · [快速开始](#快速开始) · [命令](#命令)
- **配置与内容**：[增量构建](#增量构建) · [配置](#配置) · [内容与 Front matter](#内容与-front-matter) · [输出结构](#输出结构)
- **阅读体验**：[站点导航树](#站点导航树) · [页内目录与明暗主题](#页内目录与明暗主题) · [移动端适配](#移动端适配)
- **扩展内容**：[页头与页脚 Markdown](#页头与页脚-markdown) · [Changelog 栏目](#changelog-栏目) · [原始 Markdown 与 agent](#原始-markdown-与-agent)
- **输出格式**：[语法高亮](#语法高亮) · [PDF 下载](#pdf-下载) · [Mermaid 图表](#mermaid-图表) · [插件](#插件) · [主题](#主题)
- **构建与部署**：[部署](#部署) · [开发](#开发) · [安全](#安全)

## 特性

- **AST 解析**：block 容器递归解析，inline 使用 delimiter stack；不使用正则拼接 Markdown
- **Markdown**：ATX/Setext 标题、段落、引用、分割线、有序/无序/嵌套列表、任务列表、围栏/缩进代码块、GFM 表格、删除线、代码块高亮类名、链接/图片/引用式链接/自动链接、内联 HTML、转义、硬换行；CommonMark 0.31.2 官方 652 示例全部通过（100%，测试在 `internal/markdown/spec_test.go`）
- **Front matter**：标题、日期、标签、草稿、摘要、slug、作者、自定义模板、任意扩展字段
- **站点目录树**：文章页左侧按 `content/` 的真实目录层级生成导航树，只显示当前栏目，当前文章与所属分组高亮；`side.md` 可完全覆盖
- **页内 TOC**：根据文章 h2/h3 自动生成嵌套目录，宽屏时吸附在右侧，滚动时高亮当前小节，标题自带锚点
- **全站搜索**：构建期生成 `search.json`，`/search/` 支持标题、小节和正文检索，`Cmd/Ctrl+K` 或 `/` 快速打开
- **文档体验**：文档优先首页、面包屑、按 `side.md` 顺序的上一篇/下一篇、阅读进度、回到顶部和“这页有帮助吗”反馈；每篇文章自动记录滚动位置，回来时可点「书签 · 39%」继续读
- **移动导航**：窄屏隐藏桌面目录树/TOC，改为吸顶「目录 / 本页」按钮和底部抽屉，减少首屏占用
- **明暗主题**：默认跟随系统，也可在页脚切换 Auto / Light / Dark，选择保存在 localStorage
- **界面文案**：按 `language` 自动切换中英文 UI 文案（导航、目录、分页、导出、主题切换等）
- **语法高亮**：内置零依赖高亮器，支持 Go、Rust、JavaScript/TypeScript、Python、Bash、Dockerfile/Containerfile、JSON、YAML/TOML、HTML/XML、CSS、SQL、C/C++、Java、WAT/WebAssembly、WIT、Diff 等；HTML 与 PDF 共用 token 颜色
- **代码块**：顶部显示语言标签，复制按钮独立成工具条，复制纯文本并兼容旧浏览器
- **Mermaid 图表**：构建时用 Go 将 30+ 种 Mermaid 图表（flowchart、sequence、class、state、ER、gantt、mindmap、C4 等）渲染为内联 SVG 与 PDF 矢量图，无 JS、无 CDN；图表可点击放大查看
- **构建钩子**：`pre` / `post` 在构建前后执行 shell 命令，工作目录为站点根目录，注入 `MDSSG_PHASE`、`MDSSG_OUTPUT_DIR` 等环境变量，带超时与失败中止
- **构建时插件**：在 `site.json` 注册外部命令，代码块内容经 stdin/参数传入，PNG/JPEG/SVG/文本输出嵌入 HTML 与 PDF；带超时、输出上限、格式校验和磁盘缓存，适合二维码、图形工具等
- **站点功能**：首页分页、`/posts/` 全站文章目录、文章页、标签云与标签页、按年归档、404、RSS 2.0、sitemap.xml、robots.txt
- **页头/页脚 Markdown**：根目录 `header.md` / `footer.md` 渲染后插入全站页面顶部与底部
- **Changelog 栏目**：读取 `CHANGELOG.md` 生成 `/changelog/` 页面，自动加入导航与 sitemap
- **PDF 下载**：纯 Go 生成文章/Changelog 的 PDF，拉丁正文、中文与代码分别使用无衬线/等宽/CJK 字体并子集嵌入，阅读页的 **Export** 菜单提供 Download PDF
- **原始 Markdown 输出**：每篇文章和 Changelog 同时输出 `.md` 原文与 `/llms.txt` 索引，面向 agent / LLM
- **响应式**：流式字号与间距、移动端目录抽屉、safe-area 刘海适配、约 44px 触控目标、代码/表格/图表横向滚动、随主题变化的 theme-color
- **琥珀书栏目**：`content/amber-book/` 下的《AI 时代，为什么需要十个月》、《Rust：所有权与代价》29 章、《Go：工程与运行时》18 章、《C：机器契约》14 章、《C++：抽象成本》16 章、《ASM：机器指令》10 章、《项目管理：约束与交付》12 章、《TCP/IP：协议与网络》12 章 + iptables 专题、《I/O 多路复用》8 章、《eBPF：内核可编程边界》10 章、《WebAssembly：模块、内存与边界》10 章、《MQTT：消息与连接》10 章、《Python：工程与自动化》12 章、《AI 时代的软件工程：验收成为瓶颈》、《系统调用：能力与边界》11 章 + 全部 373 个 syscall 索引（均已生成）、《翻车集》和《改观》；Rust 练编译期证明和底层控制，Go 练网络服务、并发、运行时和单二进制交付，翻车集保存可复现的失败边界（goroutine 泄漏、Rust 死锁、MQTT QoS 2 弱网），改观记录判断的版本 diff
- **开发体验**：`serve` 监听并自动刷新浏览器，`watch` 只重建不启动服务器；两者都监听内容、主题、静态资源、配置和 `side.md`
- **增量构建**：`build -incremental` 跳过未变化的页面、PDF 与静态资源，并清理过期输出；`serve` 默认增量重建
- **并行渲染**：页面模板由有界 worker pool 并行渲染（`build -jobs N`，默认 `GOMAXPROCS` 且最多 8），输出与串行构建一致
- **容器专题**：镜像层、namespace/cgroup、runc/containerd、overlay、网络、Dockerfile 和安全边界
- **主题系统**：内嵌默认主题；可用 `theme` 选择 `themes/<name>`，只覆盖部分模板/静态资源，其余自动回退；`theme.json` 暴露名称、版本和主题配置
- **零依赖**：`go.mod` 中没有 `require`，只用标准库和 `go:embed`

## 环境

工具链由 [mise](https://mise.jdx.dev/) 管理，版本固定在 `.mise.toml`：

```bash
mise install        # 安装 Go 1.27.4
mise run check      # go fmt + go vet + go test
mise run build      # 编译到 bin/mdssg
mise run build-site # 构建仓库文档站点到 public/
mise run serve      # 启动本地预览（默认 localhost:8080）
```

也可以直接用 `go run .` / `go build`。

## 快速开始

```bash
# 1. 新建一个站点（生成 site.json、content/、header.md、footer.md、static/、.gitignore）
go run . init my-site
cd my-site

# 2. 新建文章（默认 draft: true）
go run . new "我的第一篇文章"

# 3. 本地预览（修改文件后自动重建）
go run . serve

# 4. 生成静态站点到 public/
go run . build

# 包含草稿构建
go run . build -drafts

# 增量构建（只重渲染变化的部分）
go run . build -incremental
```

## 命令

| 命令 | 说明 |
| --- | --- |
| `mdssg init [dir] [-force]` | 初始化站点脚手架 |
| `mdssg new "标题" [-config site.json]` | 在内容目录创建草稿文章 |
| `mdssg build [-drafts] [-incremental] [-keep] [-jobs n] [-o dir]` | 构建站点 |
| `mdssg serve [-addr localhost:8080] [-drafts]` | 构建、预览并监听变化 |
| `mdssg watch [-drafts] [-jobs n] [-o dir]` | 只监听变化并重建，不启动 HTTP 服务 |
| `mdssg version` | 输出版本号 |

常用参数：

| 参数 | 适用命令 | 说明 |
| --- | --- | --- |
| `-c` / `-config <path>` | 全部 | 配置文件路径，默认 `site.json` |
| `-drafts` | `build`、`serve`、`watch` | 包含 `draft: true` 的文章 |
| `-incremental` | `build` | 复用未变化的输出并清理过期文件（隐含 `-keep`） |
| `-keep` | `build` | 保留输出目录，不先清空 |
| `-jobs <n>` | `build`、`watch` | 并行渲染页面上限；默认 `GOMAXPROCS`，最多 8 |
| `-o <dir>` | `build`、`watch` | 临时覆盖 `outputDir` |
| `-addr <addr>` | `serve` | 监听地址，默认 `localhost:8080` |
| `-force` | `init` | 覆盖已存在的脚手架文件 |

配置文件也可以放在其他位置：`mdssg build -config sites/blog.json`，其中相对路径都相对于该配置文件解析。

## 增量构建

`build` 默认清空输出目录后全量重建；加上 `-incremental` 会复用上一次的构建结果：

```bash
mdssg build -incremental
```

- `serve` 自动使用增量构建：保存文件后只重渲染受影响的页面
- 构建清单保存在项目根目录的 `.mdssg-cache.json`（脚手架 `.gitignore` 已忽略）
- 页面指纹覆盖文章内容、front matter、模板、站点配置以及前后篇/标签/归档等列表数据，只有真正变化的输出才会重写
- PDF 按文章内容、字体和站点元信息单独缓存，未改动的文章不会重新排版
- 删除文章、标签或静态资源后，下一次增量构建会清理遗留的 HTML、PDF 和资源文件
- `-incremental` 隐含 `-keep`；删除 `.mdssg-cache.json` 或执行一次全量构建即可重置缓存

示例输出（只改了一篇文章）：

```text
built 4 post(s), 8 page(s), 1 PDF(s), 1 Markdown file(s), 11 cached in 83ms -> public
```

## 配置

`site.json`（相对于配置文件所在目录解析路径）：

```json
{
  "title": "My Site",
  "description": "站点描述",
  "baseURL": "https://example.com",
  "author": "Your Name",
  "language": "zh-CN",
  "contentDir": "content",
  "outputDir": "public",
  "staticDir": "static",
  "theme": "",
  "themesDir": "themes",
  "themeDir": "",
  "perPage": 10,
  "timezone": "Asia/Shanghai",
  "mermaid": true,
  "changelogFile": "CHANGELOG.md",
  "pdf": true,
  "markdown": true,
  "headerFile": "header.md",
  "footerFile": "footer.md",
  "sideFile": "side.md",
  "extra": {}
}
```

| 字段 | 默认值 | 说明 |
| --- | --- | --- |
| `title` / `description` / `author` | `""` | 站点元信息 |
| `baseURL` | `""` | 站点根地址，用于 canonical、RSS、sitemap；为空时跳过 sitemap |
| `language` | `en` | `<html lang>` 与 RSS language |
| `contentDir` | `content` | Markdown 内容目录 |
| `outputDir` | `public` | 输出目录，构建前会清空（`-keep` 可保留） |
| `staticDir` | `static` | 静态资源目录，内容复制到输出根目录 |
| `theme` | `""` | 命名主题，在 `themesDir/<name>` 下查找；`default` 使用内嵌主题 |
| `themesDir` | `themes` | 命名主题根目录 |
| `themeDir` | `""` | 显式主题目录；与 `theme` 二选一 |
| `perPage` | `10` | 首页每页文章数 |
| `mermaid` | `true` | 是否在构建时渲染 `mermaid` 代码块 |
| `changelogFile` | `CHANGELOG.md` | Changelog 源文件；设为 `-` 关闭该栏目 |
| `headerFile` | `header.md` | 全站页头 Markdown；设为 `-` 关闭 |
| `footerFile` | `footer.md` | 全站页脚 Markdown；设为 `-` 关闭 |
| `sideFile` | `side.md` | 文章页目录树的自定义 Markdown；设为 `-` 时始终使用自动树 |
| `pdf` | `true` | 是否为文章和 Changelog 生成 PDF |
| `markdown` | `true` | 是否输出文章和 Changelog 的原始 Markdown 及 `/llms.txt` |
| `pdfFont` | 自动探测 | TTF/TTC 字体路径，建议使用包含中文的字体 |
| `plugins` | `{}` | 构建时外部程序插件，见[插件文档](content/docs/plugins.md) |
| `hooks` | `{}` | 构建前后 shell 钩子：`pre`、`post`、`timeout`，见[构建钩子](content/docs/hooks.md) |
| `timezone` | 本地时区 | 解析无时区日期的时区 |
| `extra` | `{}` | 模板中可通过 `.Site.Extra` 读取 |

列表排序规则：首页、`/posts/`、标签页和归档都按日期倒序；没有日期的文章排在最后；同日期按标题排序。

## 内容与 Front matter

文件放在 `content/` 下，支持 `.md` / `.markdown`，并支持任意层级子目录。目录会保留在 URL 中：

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

`index.md` 表示它所在的目录；PDF 与原始 Markdown 也使用相同的嵌套路径。front matter 使用 `---` 包裹：

```markdown
---
title: 文章标题
date: 2026-12-08
tags: [go, markdown]
draft: false
description: 用于列表摘要与 meta description
slug: custom-slug
toc: false
author: 作者
template: post.html
---

正文……
```

| 字段 | 格式 / 别名 | 说明 |
| --- | --- | --- |
| `title` | 字符串 | 文章标题；为空时用正文第一个标题，再退回文件名 |
| `date` | `published`、`pubdate` | 发布日期；支持 `2026-12-08`、`2026-12-08 15:04`、RFC3339 等 |
| `updated` | `modified` | 可选更新时间，显示在文章标题下 |
| `tags` | `tag`、`categories` | 行内列表 `[go, web]` 或块列表 |
| `draft` | 布尔 | `true` / `yes` / `on` / `1` 视为草稿，默认不构建 |
| `description` | `summary`、`excerpt` | 列表摘要与 meta description；为空时截取正文纯文本 |
| `slug` | 字符串 | 覆盖由文件路径推导的 URL slug |
| `author` | 字符串 | 文章作者，模板中可通过 `.Post.Author` 读取 |
| `template` | `layout` | 自定义文章模板，如 `post.html` |
| `toc` | 布尔 | `false` 关闭本文页内目录 |
| 其他键 | 字符串或列表 | 存入 `.Post.Extra`，模板用 `.Post.Extra.author_note` 或 `{{ index .Post.Extra "author-note" }}` 读取 |

补充规则：

- 标签块列表写法：
  ```yaml
  tags:
    - go
    - markdown
  ```
- 文件名以 `YYYY-MM-DD-` 开头时，日期和 slug 会自动推导
- `draft: true` 的文章默认不构建，`-drafts` 可包含
- 重复 slug 会导致构建失败

## 输出结构

```text
public/
├── index.html            # 首页（分页在 page/N/）
├── page/2/index.html
├── posts/index.html      # 全站文章目录
├── posts/<slug>/index.html
├── posts/<slug>.md       # 原始 Markdown（面向 agent）
├── changelog/index.html  # Changelog 栏目
├── changelog.md          # Changelog 原始 Markdown
├── pdf/<slug>.pdf        # 文章 PDF
├── tags/index.html
├── tags/<tag>/index.html
├── archive/index.html
├── 404.html
├── search/index.html      # 全站搜索
├── search.json            # 构建期搜索索引
├── feed.xml
├── llms.txt              # 全站 Markdown 索引
├── sitemap.xml
├── robots.txt
└── static/               # 主题资源
```

`static/` 项目目录中的文件会复制到输出根目录（可用于 favicon、图片、`CNAME` 等）。

与订阅和 SEO 相关的文件：

- `feed.xml`：全站文章的 RSS 2.0；链接使用 `baseURL`，未设置时为相对路径
- `sitemap.xml`：仅在设置 `baseURL` 时生成，包含首页分页、文章、标签、归档与 Changelog
- `robots.txt`：允许全站抓取，并在设置 `baseURL` 时声明 sitemap 地址

## 站点导航树

文章页左侧的导航树默认按 `content/` 的真实目录结构生成，也可以用站点根目录的 `side.md` 完全覆盖。

### 自动生成

- 只包含已发布文章，`draft: true` 的草稿不会出现
- `content/guides/index.md` 会成为 `guides` 分组的链接，并用它的 `title` 作为分组名
- 其余目录名会转成可读标题，例如 `getting-started` → `Getting Started`
- 同一层级先列子目录（按标题排序），再列直属文章（按站点日期倒序）
- 层级来自源文件目录；即使 front matter 自定义了 `slug`，文章仍按原目录归档
- 站点没有已发布文章时不渲染导航树

### 用 side.md 覆盖

在站点根目录（与 `site.json` 同级）放置 `side.md`，用嵌套 Markdown 列表描述整棵树：

```text
my-site/
├── site.json
├── side.md          # 可选：自定义目录树
└── content/
```

```markdown
- [快速开始](/posts/guides/start/)
- 参考
  - [API](/posts/reference/api/)
  - [GitHub](https://github.com/example/repo)
```

- 只读取第一个顶层列表；嵌套列表变成子层级
- 带链接的条目可点击；没有链接的条目作为分组标题
- 当前页面对应的链接会加上 `aria-current="page"`，父级分组标记为 trail；匹配时忽略 `?`、`#`、末尾 `/` 和 `index.html`
- 外部链接照常显示，但不会匹配当前页
- 文件不存在、为空或没有列表时自动回退到目录树
- 用 `"sideFile": "-"`（或 `"none"`）禁用覆盖，也可以指向其他路径：

  ```json
  { "sideFile": "partials/nav.md" }
  ```

- 导航树出现在文章页和 `/changelog/`，不会出现在首页、标签页、归档页等列表页

### 布局与交互

- **≥1280px**：目录树（左）+ 正文（中）+ 页内 TOC（右）三栏，树和 TOC 分别吸附
- **1100–1279px**：目录树折叠为正文上方的一条，页内 TOC 仍在右侧
- **<1100px**：两者都变成正文上方的折叠卡片；展开后限高并可独立滚动
- 目录树和 TOC 的展开状态分别保存在 `localStorage` 的 `tree-open`、`toc-open`；目录树在 ≥1280px、TOC 在 ≥1100px 默认展开，更窄时默认折叠，用户手动切换后按记忆恢复
- 窄屏（<1100px）用吸顶的「目录 / 本页」按钮打开底部抽屉，抽屉内同样支持分组折叠和当前小节高亮
- 文章标题上方显示面包屑；上一篇/下一篇按 `side.md` 或自动目录树的顺序，而不是发布日期
- 页内 TOC 会随滚动高亮当前 h2/h3，页面顶部显示阅读进度，滚动后出现回到顶部按钮

## 页内目录与明暗主题

### 页内目录

- 文章正文的 `h2` / `h3` 会自动生成嵌套 TOC，并生成唯一 `id` 与悬停显示的 `#` 锚点，支持页内跳转和外部深链
- 宽屏（≥1100px）吸附在正文右侧；窄屏显示为正文上方的折叠卡片
- 所有标题的锚点都支持深链；单篇文章可在 front matter 中用 `toc: false` 关闭目录
- `side.md` 只影响站点导航树，不影响页内 TOC

### 明暗主题

- 页脚的 **Auto / Light / Dark** 切换会写入 `localStorage`；Auto 模式通过 `prefers-color-scheme` 跟随系统，并在系统主题变化时即时响应
- 移动端浏览器地址栏颜色通过 `theme-color` 跟随当前主题
- 主题变量集中在 `internal/site/theme/static/style.css` 的 `:root`、`:root[data-theme="dark"]` 和 `@media (prefers-color-scheme: dark)` 中，可直接覆盖 `--fg`、`--bg`、`--accent`、`--border`、`--code-bg` 与 `--tok-*`

## 移动端适配

- `viewport` 使用 `viewport-fit=cover`，页头、正文和页脚通过 `env(safe-area-inset-*)` 避开刘海、圆角和底部手势区
- 导航、目录树/TOC 摘要、文章列表、标签、分页、Export 菜单和主题切换在手机上扩展到约 44px 的触控高度；≤640px 时隐藏与站点标题重复的 Home 链接
- 页脚版权与明暗切换在手机上保持一行，≤480px 隐藏「Built with」说明，避免换行
- 目录树和页内目录在窄屏收进吸顶「目录 / 本页」抽屉，正文使用 16px 字号，目录与标签链接改为整行可点
- 搜索、导出菜单、反馈按钮和抽屉标签都保持 44px 左右的触控尺寸
- 代码块、表格和 Mermaid 图支持横向滚动；宽图在手机上保留 24rem 的最小宽度以保证标签可读；长标题、URL 和链接文本会在任意位置换行，避免页面横向溢出
- `theme-color` 会随 Auto/Light/Dark 和系统配色更新移动端浏览器地址栏
- `@media (hover: none)` 下标题锚点常显、复制按钮保持不透明，触屏用户也能发现这些操作

## 页头与页脚 Markdown

在站点根目录（与 `site.json` 同级）放置 `header.md` / `footer.md`，构建时会渲染成 HTML，插入到每个页面的 `<main>` 顶部和底部，列表页、文章页、标签页、归档页和 404 都会生效：

```text
my-site/
├── site.json
├── header.md      # 渲染在页面内容上方
├── footer.md      # 渲染在页面内容下方
└── content/
```

- 支持完整 Markdown 语法与行内 HTML，适合放公告、简介、备案号、友链等
- 文件不存在时静默跳过，不影响构建
- 可自定义路径或关闭（`-` / `none`）：

```json
{
  "headerFile": "partials/banner.md",
  "footerFile": "-"
}
```

- 内容变化会使全站页面在增量构建中重新生成

## Changelog 栏目

构建时会读取仓库根目录的 `CHANGELOG.md`（可用 `changelogFile` 修改），渲染到 `/changelog/`，并自动出现在导航和 sitemap 中。

- 文件不存在时不会生成栏目
- 设置 `"changelogFile": "-"` 可显式关闭
- 支持 front matter 覆盖标题与描述；正文开头的 H1 会被去掉，避免与页面标题重复
- 章节会生成页内 TOC，复用文章页布局

## 原始 Markdown 与 agent

构建时会为每篇文章和 Changelog 额外输出一份**原始 Markdown**（包含 front matter），供 agent / LLM 直接读取，无需解析 HTML：

- 文章：`/posts/<slug>.md`
- Changelog：`/changelog.md`
- 索引：`/llms.txt`，按 `llms.txt` 约定列出标题、摘要和 `.md` 链接

HTML 文章页会在 `<head>` 中输出 `<link rel="alternate" type="text/markdown">`，并在标题下方的 **Export** 菜单中提供 Raw Markdown。设置 `"markdown": false` 可关闭这些输出与链接；增量构建会清理遗留的 `.md` 文件。

## 语法高亮

围栏代码块会按 info string 自动高亮，未知语言按纯文本转义输出：

````markdown
```go
fmt.Println("hello")
```
````

支持的语言（含常见别名）：`go`、`js`/`javascript`/`ts`/`typescript`、`py`/`python`、`sh`/`bash`/`shell`/`zsh`、`json`/`jsonc`、`yaml`/`yml`、`toml`/`ini`、`html`/`xml`/`svg`、`css`/`scss`/`less`、`sql`、`rust`、`c`/`cpp`、`java`、`wat`/`wast`/`webassembly`、`wit`、`diff`/`patch`。

网页与 PDF 共用同一个零依赖高亮器：HTML 使用 `tok-*` class，PDF 将同一批 token 直接绘制为对应颜色。

高亮使用 `tok-*` class（`tok-keyword`、`tok-string`、`tok-comment` 等），颜色通过 CSS 变量定制：

```css
:root {
  --tok-comment: #6a737d;
  --tok-keyword: #cf222e;
  --tok-string: #0a3069;
}
```

实现位于 `internal/highlight/`，按语言族使用手写词法扫描器，没有引入第三方高亮库。

## PDF 下载

构建时会为每篇文章和 Changelog 生成 `/pdf/<slug>.pdf`，文章页的 **Export** 菜单提供 Download PDF。

- **纯 Go 实现**：自写 PDF 写入器、TrueType/TTC 解析、字体子集与 ToUnicode 映射，不依赖第三方 PDF 库，也不调用浏览器等外部工具
- 自动探测系统中的 CJK 字体（文泉驿、Noto CJK、PingFang、微软雅黑等）；也可以显式指定：

  ```json
  {
    "pdf": true,
    "pdfFont": "/usr/share/fonts/truetype/wqy/wqy-zenhei.ttc"
  }
  ```

- PDF 内嵌所用字形的子集，阅读端不需要安装字体；支持标题、正文、列表、代码块语法高亮、表格、页脚页码与按 h1/h2/h3 嵌套的 PDF 书签
- `"pdf": false` 关闭导出；找不到可用 TTF/TTC 字体时自动跳过，Export 菜单只保留 Markdown 项
- 输出位置：`public/pdf/<slug>.pdf`

## 插件

在 `site.json` 中注册外部命令，就能把二维码、图形工具等输出嵌入文章：

```json
{
  "plugins": {
    "qrcode": {
      "command": "qrencode",
      "args": ["-t", "PNG", "-o", "-", "-l", "M"],
      "input": "arg",
      "format": "png",
      "width": 180
    }
  }
}
```

````markdown
```qrcode
https://example.com
```
````

插件在**构建时**执行，只匹配 `site.json` 中注册的代码块语言；PNG/JPEG 同时支持 HTML 和 PDF，SVG 仅支持 HTML，文本输出在两边都以等宽文本呈现。命令不经过 shell，带超时、输出上限、格式校验与缓存。完整字段、安全边界和设计取舍见[插件文档](content/docs/plugins.md)。

## Mermaid 图表

在文章中使用 `mermaid` 围栏代码块，构建时由 Go 渲染器解析并输出**内联 SVG**（网页）和 **PDF 矢量图形**，运行时不加载任何 JavaScript，也不依赖 CDN：

````markdown
```mermaid
graph TD
  A[Markdown] --> B[AST]
  B --> C[HTML]
```
````

更多类型示例，以及所有图表类型的总览图鉴：[`content/docs/mermaid-gallery.md`](content/docs/mermaid-gallery.md)。

```mermaid
sequenceDiagram
  participant U as User
  participant S as Server
  U->>S: GET /posts/
  S-->>U: HTML + inline SVG
```

```mermaid
classDiagram
  class Post {
    +string Title
    +Render() HTML
  }
  class Site {
    +Build() error
  }
  Site "1" --> "*" Post: contains
```

```mermaid
stateDiagram-v2
  [*] --> Draft
  Draft --> Published: publish
  Published --> Archived
  Archived --> [*]
```

```mermaid
erDiagram
  AUTHOR ||--o{ POST : writes
  POST ||--o{ TAG : has
```

```mermaid
mindmap
  root((mdssg))
    Markdown
      AST
      HTML
    Mermaid
      SVG
      PDF
```

```mermaid
gantt
  title Static site build
  dateFormat YYYY-MM-DD
  section Render
  Markdown : 2026-01-01, 2d
  Mermaid  : 2026-01-02, 3d
```

已覆盖冻结版本文档语料中的全部图表类型（**1665 / 1665**）：

- flowchart / graph：形状、箭头、子图、样式、多目标
- sequenceDiagram：参与者、激活条、loop/alt/opt/par/critical/break、autonumber、Note、create/destroy
- classDiagram：成员、注解、命名空间、继承/组合/聚合/依赖、基数
- stateDiagram / stateDiagram-v2：复合状态、fork/join/choice、start/end
- erDiagram：实体、属性、基数与关系标记、subgraph 分组与嵌套
- gantt、journey、timeline、gitGraph、kanban
- pie、quadrantChart、xychart、sankey、treemap、radar、packet
- mindmap、treeview、block、architecture、requirement、C4、railroad、ishikawa、swimlane、wardley、eventmodeling、zenuml、cynefin、venn

```json
{
  "mermaid": true
}
```

- 设置 `"mermaid": false` 后图表降级为普通代码块
- 不支持的语法会返回带图表类型/行号/原因的 `DiagnosticError`，不会回退到 JavaScript
- SVG 使用站点 CSS 变量配色，自动跟随 Auto / Light / Dark
- PDF 中直接绘制矢量线和文本，缩放不失真，并随正文字体嵌入
- 内联 SVG 会随 HTML 一起构建和增量缓存
- 支持 Mermaid 顶部的 YAML front matter、`accTitle` / `accDescr` 和 `%%{init: ...}%%` 主题指令
- 冻结 Mermaid 11.17.2；1665/1665 语料解析/渲染通过
- 布局相对几何以 **5%** 为目标，当前 **42/42 = 100%**，最大误差 2.653%；拓扑/几何报告见 [`MERMAID_PARITY.md`](MERMAID_PARITY.md)，细节见 [`MERMAID_COMPAT.md`](MERMAID_COMPAT.md)
- 官方参考 SVG 仅用于 dev-only 验证，产品运行时不加载 JS/CDN

```bash
MERMAID_CORPUS=/tmp/mermaid-corpus ./tools/mermaid-compat.sh
mdssg build -jobs 4
```


## 主题

默认主题内嵌在二进制中（`internal/site/theme/`）。主题系统按以下顺序叠加：

```text
内嵌默认主题 -> themes/<name>（或 themeDir） -> 项目 static/
```

按名字选择主题：

```json
{
  "theme": "terminal",
  "themesDir": "themes"
}
```

```text
themes/terminal/
├── theme.json          # 可选：名称、版本、作者、config
├── post.html           # 可选：只覆盖文章页，其余回退默认
└── static/
    └── style.css       # 可选：整体替换默认 style.css
```

只覆盖需要的模板即可；缺失的模板和静态文件会自动使用内嵌版本。`themeDir` 仍可用于显式路径或旧项目，但不能和 `theme` 同时设置。

主题可选的 `theme.json`：

```json
{
  "name": "Terminal",
  "version": "1.0.0",
  "author": "Your Name",
  "description": "A compact terminal-inspired theme",
  "config": {"accent": "#0f766e"}
}
```

模板中通过 `.Site.Theme.Name`、`.Site.Theme.Version`、`.Site.Theme.Config` 读取。

主题可覆盖这些根模板：

| 模板 | 用途 |
| --- | --- |
| `layout.html` | 定义公共 `header` / `footer`，以及 `postlist`、`pagination`、`navtree`、`toc` 子模板 |
| `index.html` | 首页与分页 |
| `post.html` | 文章页与 Changelog |
| `posts.html` | `/posts/` 全站文章列表 |
| `tag.html` / `tags.html` | 单个标签页与标签云 |
| `archive.html` | 按年归档 |
| `404.html` | 404 页面 |

常用模板数据：

| 字段 | 说明 |
| --- | --- |
| `.Site` | 站点标题、描述、作者、语言、BaseURL、页头/页脚 HTML、`Extra` |
| `.Post` | 当前文章；含 `TOC`、`ShowTOC`、`Content`、`Extra`、`PDFURL`、`MarkdownURL` 等 |
| `.Nav` | 当前页的导航树 `[]*NavItem`；节点含 `Title`、`URL`、`Children`、`Active`、`Trail` |
| `.Posts` / `.Tags` / `.Tag` / `.Years` / `.Pagination` | 列表页、标签页与归档页数据 |
| `.PrevPost` / `.NextPost` | 上一篇 / 下一篇 |
| `.Site.Extra` / `.Post.Extra` | `site.json` 的 `extra` 与 front matter 扩展字段 |

完整结构见 `internal/site/view.go` 与 `internal/site/nav.go`。主题的 `static/` 资源会复制到输出的 `/static/`，项目 `static/` 最后复制、可覆盖生成结果。

如果只想微调内置主题，不必复制完整模板：在项目 `static/style.css` 中覆盖 CSS 变量即可（它会覆盖主题的同名文件）。若完全自定义主题，记得在主题目录提供 `static/style.css`（以及其它静态资源）：

```css
:root {
  --accent: #0f766e;
  --max-width: 50rem;
}
```

自定义主题缺少 `posts.html` 时会回退到 `index.html` 渲染 `/posts/` 列表。

## 部署

`public/` 是完整的静态站点，可以直接交给任意静态托管：

- **GitHub Pages**：在 Actions 中执行 `mdssg build` 并发布 `public/`；`baseURL` 填 Pages 地址，自定义域名放到 `static/CNAME`
- **Netlify / Cloudflare Pages / Vercel**：构建命令 `mdssg build`，发布目录 `public`
- **Nginx / Caddy / S3 / OSS**：把 `public/` 作为站点根目录，并将 404 指向 `/404.html`
- 构建只需要一个 Go 二进制，不需要 Node、数据库或服务端运行时
- 站点资源使用 `/static/...` 绝对路径，默认按域名根路径部署；部署在子路径时需要调整主题中的路径
- 只有设置 `baseURL` 才会生成 `sitemap.xml`；canonical、RSS 与 sitemap 中的绝对链接也依赖它

## 开发

站点文档位于 `content/docs/`，根目录的 `side.md` 控制左侧目录树。修改后执行 `mise run build-site`（或 `go run . build`）即可重新生成；`mise run serve` 会在保存时自动重建。

```bash
mise run check      # fmt + vet + test
go test ./...       # 单独跑测试
go test ./internal/markdown -v
```

代码结构：

```text
main.go                     CLI
internal/highlight/          零依赖语法高亮器（按语言族词法扫描）
internal/mermaid/            纯 Go Mermaid 解析、布局与 SVG 场景
  parse.go                   类型识别与入口
  flowchart.go               flowchart / graph
  sequence.go                sequenceDiagram
  class.go                   classDiagram
  scene.go                   场景图元与 SVG 序列化
internal/pdf/                PDF 写入器、TrueType 字体解析与子集化
internal/markdown/
  node.go                   AST 节点与 Kind
  parse.go                  block 解析器（标题/列表/引用/表格/代码块/HTML）
  inline.go                 inline 解析器（delimiter stack、链接、自动链接）
  render.go                 AST → HTML
  text.go                   AST → 纯文本
content/docs/                当前站点文档（入门、配置、写作、导航、主题、导出、Mermaid、部署）
side.md                      站点目录树配置
internal/site/
  config.go                 配置
  frontmatter.go            front matter（YAML 子集）
  content.go                文章加载、slug、摘要、日期
  tags.go                   标签聚合
  build.go                  构建流程、模板、静态资源
  feed.go                   RSS / sitemap
  server.go                 开发服务器与文件监听
  scaffold.go               init / new
  nav.go                    站点导航树（自动生成 / side.md）
  theme/                    内嵌主题
```

## 安全

- 为保持 CommonMark 行为，Markdown 中的原始 HTML 会原样输出；内容来源不可信时，请先在构建流程中做净化
- 链接会过滤 `javascript:` 等危险 scheme；Mermaid 在构建期渲染，不会在浏览器执行脚本
- `build` 会清空 `outputDir`，配置加载时会校验它不能是项目根、内容目录或文件系统根目录，避免误删
- 插件会在构建机上以当前用户权限执行 `site.json` 中的命令；只使用可信配置，不要允许文章内容决定命令。插件不经过 shell，并有超时、输出上限和格式校验，但**不是沙箱**；不可信内容应放在容器中构建
- 站点为纯静态输出，不包含服务端逻辑；如果部署在公开环境，请自行配置访问控制与备份
