---
title: 开发与项目结构
date: 2026-12-09
tags: [docs]
description: 源码布局、测试、构建任务、Mermaid 兼容性门禁和安全约束。
---

这一页面向修改 Mdssg 本身的开发者；只写内容的话看前面的指南即可。

## 环境与任务

工具链由 [mise](https://mise.jdx.dev/) 固定：

```bash
mise install        # Go 1.27.4
mise run check      # go fmt + go vet + go test
mise run build      # 编译到 bin/mdssg
mise run build-site # 构建当前文档站点到 public/
mise run serve      # 本地预览
```

也可以直接使用 Go：

```bash
go test ./...
go vet ./...
go build -o bin/mdssg .
```

## 源码结构

```text
main.go                     CLI
internal/highlight/         零依赖语法高亮器
internal/mermaid/           Mermaid 解析、布局与 SVG 场景
  parse.go                  类型识别与入口
  flowchart.go              flowchart / graph
  sequence.go               sequenceDiagram
  class.go                  classDiagram
  scene.go                  场景图元与 SVG 序列化
internal/pdf/               PDF 写入器、TrueType 解析与子集化
internal/markdown/
  node.go                   AST 节点与 Kind
  parse.go                  block 解析器
  inline.go                 inline 解析器
  render.go                 AST → HTML
  text.go                   AST → 纯文本
internal/site/
  config.go                 配置与路径校验
  frontmatter.go            front matter（YAML 子集）
  content.go                文章加载、slug、摘要、日期
  nav.go                    目录树（自动生成 / side.md）
  tags.go                   标签聚合
  build.go                  构建流程、模板、静态资源
  feed.go                   RSS / sitemap
  server.go                 开发服务器与文件监听
  scaffold.go               init / new
  theme/                    内嵌主题
tools/                      Mermaid 兼容性与几何报告脚本
content/                    当前文档站点的内容
```

主题使用 `go:embed` 内嵌进二进制，所以单独分发一个可执行文件就能构建站点。

## 测试

```bash
go test ./...
go test -race ./...
go test ./internal/markdown -v
go test ./internal/site -run TestMobile -v
```

测试覆盖 Markdown/Mermaid 解析、PDF 输出、站点构建、增量缓存、目录树、搜索索引、面包屑/上下篇顺序、移动端 head 与 CSS 等。构建站点本身也是常用的集成检查：

```bash
go run . build
```

## Mermaid 兼容性门禁

```bash
MERMAID_CORPUS=/tmp/mermaid-corpus ./tools/mermaid-compat.sh
./tools/mermaid-parity.sh path/to/fixtures -tol 0.05 -fail
```

- `mermaidcompat` 要求冻结语料全部解析/渲染成功
- `mermaidparity` 与官方参考 SVG 比较拓扑和几何
- 官方 Mermaid/Node/Chromium 只用于开发期生成参考输出，产品构建不依赖它们

## 零依赖约束

`go.mod` 保持没有 `require`：

```bash
cat go.mod
go list -m all
```

引入第三方 Go 依赖前需要重新评估这条约束。

## 修改主题

- 内置主题位于 `internal/site/theme/`
- 改 CSS 后构建会自动更新 `style.css?v=...` 指纹
- 模板变化会改变页面指纹，触发重建
- 新增模板数据时同步更新 `internal/site/view.go` 和文档

## 修改 Mermaid 渲染

- 解析入口在 `internal/mermaid/parse.go`
- 图表类型各自实现解析和场景构建
- 布局、边路由和文本度量在共享包中
- 修改后至少运行 `go test ./internal/mermaid/...` 和兼容性门禁
- 有效官方语法不允许静默降级；无法支持时应返回 `DiagnosticError`

## 安全

- Markdown 中的原始 HTML 会按 CommonMark 原样输出；内容来源不可信时应在构建流程中净化
- 链接会过滤 `javascript:` 等危险 scheme
- `build` 会清空输出目录，但配置校验会阻止把输出指向项目根、内容目录或文件系统根
- 站点是纯静态产物，不包含服务端逻辑
