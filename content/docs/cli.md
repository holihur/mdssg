---
title: 命令与构建
date: 2026-12-09
tags: [docs]
description: mdssg 子命令、构建流程、增量缓存、并行渲染和开发服务器。
---

Mdssg 只有一个二进制，子命令覆盖脚手架、写作、构建和预览。

## 命令一览

| 命令 | 说明 |
| --- | --- |
| `mdssg init [dir] [-force]` | 初始化站点脚手架 |
| `mdssg new "标题" [-config site.json]` | 在内容目录创建草稿文章 |
| `mdssg build [-drafts] [-incremental] [-keep] [-jobs n] [-o dir]` | 构建站点 |
| `mdssg serve [-addr localhost:8080] [-drafts]` | 构建、预览并监听变化 |
| `mdssg watch [-drafts] [-jobs n] [-o dir]` | 只监听变化并重建，不启动 HTTP 服务 |
| `mdssg version` | 输出版本号 |

开发仓库时可以用 `go run .` 代替 `mdssg`：

```bash
go run . build
go run . serve
```

## 参数

| 参数 | 适用命令 | 说明 |
| --- | --- | --- |
| `-c` / `-config <path>` | 全部 | 配置文件路径，默认 `site.json` |
| `-drafts` | `build`、`serve`、`watch` | 包含 `draft: true` 的文章 |
| `-incremental` | `build` | 复用未变化输出并清理过期文件（隐含 `-keep`） |
| `-keep` | `build` | 保留输出目录，不先清空 |
| `-jobs <n>` | `build`、`watch` | 并行渲染页面上限；默认 `GOMAXPROCS`，最多 8 |
| `-o <dir>` | `build`、`watch` | 临时覆盖 `outputDir` |
| `-addr <addr>` | `serve` | 监听地址，默认 `localhost:8080` |
| `-force` | `init` | 覆盖已存在的脚手架文件 |

## 一次构建发生了什么

1. 读取并校验配置
2. 扫描 `contentDir`，解析 front matter、Markdown AST、标题、摘要和目录
3. 聚合标签、排序文章、加载 Changelog、页头/页脚
4. 生成 PDF 和原始 Markdown（如果启用）
5. 渲染文章、Changelog、首页分页、`/posts/`、标签、归档、404
6. 生成 `search.json` 与 `/search/` 搜索页
7. 生成 RSS、sitemap、robots
8. 复制主题和项目静态资源
9. 清理不再需要的旧输出，写入增量缓存

PDF 和原始 Markdown 在页面之前生成，这样文章页可以带上下载链接。

## 增量构建

```bash
mdssg build -incremental
```

- 构建清单保存在项目根目录的 `.mdssg-cache.json`
- 页面指纹覆盖文章内容、front matter、模板、站点配置以及前后篇/标签/归档等列表数据
- 只有指纹变化的页面才会重写，未变化的输出直接复用
- PDF 按文章、字体和站点元信息单独缓存
- 删除文章、标签或静态资源后，下一次增量构建会清理遗留文件
- `-incremental` 隐含 `-keep`；删除缓存或执行一次全量构建即可重置
- `serve` 默认使用增量构建

示例输出：

```text
built 4 post(s), 8 page(s), 1 PDF(s), 1 Markdown file(s), 11 cached in 83ms -> public
```

## 并行渲染

```bash
mdssg build -jobs 4
```

页面模板由有界 worker pool 并行执行。默认使用 `GOMAXPROCS`，最多 8 个 worker；输出与串行构建一致，适合文章较多的站点。

## 只重建：watch

不需要 HTTP 服务，只希望在保存文件后持续重建时：

```bash
mdssg watch
mdssg watch -drafts
mdssg watch -jobs 2 -o dist
```

`watch` 会先完整构建一次，然后每 600ms 检查内容、主题、静态资源、配置、页头/页脚和 `side.md` 的变化，使用增量构建并打印重建统计。按 Ctrl+C 停止。

它和 `serve` 的区别：

| 命令 | 启动服务器 | 浏览器自动刷新 | 适用场景 |
| --- | --- | --- | --- |
| `serve` | 是 | 是 | 本地预览、写作 |
| `watch` | 否 | 否 | 交给外部服务器/容器，只持续生成文件 |

## 开发服务器

```bash
mdssg serve
mdssg serve -addr 0.0.0.0:8080
mdssg serve -drafts
```

`serve` 会：

- 启动时先构建，再监听 `contentDir`、主题、静态资源、配置、页头/页脚和 `side.md`
- 变化后增量重建
- 注入一个很小的浏览器刷新脚本，保存后自动刷新
- 使用 HTTP 服务直接托管输出目录

## 输出目录

默认输出到 `public/`。`build` 会先清空输出目录，因此：

- 不要把 `outputDir` 指到项目根、内容目录或文件系统根目录（配置会报错）
- 需要保留目录时用 `-keep` 或 `-incremental`
- 部署时只需要上传 `public/`，见[部署](/posts/docs/deployment/)

完整输出结构：

```text
public/
├── index.html
├── page/2/index.html
├── posts/index.html
├── posts/<slug>/index.html
├── posts/<slug>.md
├── changelog/index.html
├── changelog.md
├── pdf/<slug>.pdf
├── tags/index.html
├── tags/<tag>/index.html
├── archive/index.html
├── 404.html
├── search/index.html
├── search.json
├── feed.xml
├── llms.txt
├── sitemap.xml
├── robots.txt
└── static/
```
