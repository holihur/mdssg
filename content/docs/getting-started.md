---
title: 快速开始
date: 2026-12-09
tags: [docs]
description: 从零创建 Mdssg 站点，写第一篇文章并生成静态输出。
---

这篇指南用五分钟从空目录生成一个可部署的静态站点。

## 环境要求

- Go **1.27.4** 或更高版本；如果使用 [mise](https://mise.jdx.dev/)，直接执行 `mise install`
- 不需要 Node、数据库或任何外部渲染器
- PDF 导出需要系统里有可用的 TTF/TTC 字体（见[导出](/posts/docs/export/)）

```bash
go version          # go version go1.27.4 ...
mise install        # 可选：按 .mise.toml 安装固定工具链
```

## 创建站点

```bash
go run . init my-site
cd my-site
```

脚手架会创建：

```text
my-site/
├── site.json          # 站点配置
├── content/
│   └── hello-world.md # 示例文章
├── header.md          # 可选：全站页头
├── footer.md          # 可选：全站页脚
├── static/            # 复制到输出根目录
└── .gitignore
```

## 写第一篇文章

```bash
go run . new "我的第一篇文章"
```

新文章默认是草稿，文件名形如 `content/2026-12-09-我的第一篇文章.md`。编辑 front matter：

```markdown
---
title: 我的第一篇文章
date: 2026-12-09
tags: [go, markdown]
draft: false
description: 一句话摘要，会出现在列表和 meta description 中
---

正文从这里开始。

## 一个小节

页内目录会根据 h2/h3 自动生成。
```

`draft: true` 时文章默认不构建，预览草稿需要加 `-drafts`。

## 本地预览

```bash
go run . serve
# 打开 http://localhost:8080
```

`serve` 会：

- 使用增量构建，只重渲染变化的页面
- 监听内容、配置、模板和静态资源
- 通过注入的小脚本在保存后自动刷新浏览器
- 支持 `-addr 0.0.0.0:8080` 和 `-drafts`

## 生成静态站点

```bash
go run . build                 # 全量构建到 public/
go run . build -drafts         # 包含草稿
go run . build -incremental    # 复用未变化的输出
go run . build -jobs 4         # 限制并行渲染数
go run . build -o dist         # 临时改变输出目录
```

构建成功后会打印文章、页面、PDF、Markdown 和缓存数量：

```text
built 4 post(s), 21 page(s), 5 PDF(s), 5 Markdown file(s) in 365ms -> public
```

把 `public/` 交给任意静态托管即可，部署细节见[部署](/posts/docs/deployment/)。

## 目录长什么样

随着文章变多，建议用子目录组织内容：

```text
content/
├── hello-world.md          -> /posts/hello-world/
├── guides/
│   ├── index.md            -> /posts/guides/
│   └── getting-started.md  -> /posts/guides/getting-started/
└── notes/
    └── deep/
        └── post.md         -> /posts/notes/deep/post/
```

左侧导航树会自动按这个结构分组；如果想手动控制顺序和标题，添加 `side.md`，见[站点导航](/posts/docs/navigation/)。

## 常见问题

- **端口被占用**：`go run . serve -addr localhost:9090`
- **草稿看不到**：构建或预览时加 `-drafts`
- **没有 PDF 按钮**：系统缺少可用字体，或配置了 `"pdf": false`
- **修改后页面没变**：确认改的是 `contentDir` 下的文件；`serve` 以外的情况需要重新执行 `build`
- **输出目录被清空**：`build` 默认清空 `outputDir`；需要保留时用 `-keep`，或使用 `-incremental`
