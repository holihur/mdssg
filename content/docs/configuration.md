---
title: 配置
date: 2026-12-09
tags: [docs]
description: site.json 字段、路径解析规则和命令行参数说明。
---

站点配置放在 `site.json`。所有相对路径都相对于配置文件所在目录解析，因此可以把配置放在子目录中复用同一份内容。

## 完整示例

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
  "pdfFont": "",
  "markdown": true,
  "plugins": {},
  "hooks": {},
  "headerFile": "header.md",
  "footerFile": "footer.md",
  "sideFile": "side.md",
  "extra": {}
}
```

## 字段说明

| 字段 | 默认值 | 说明 |
| --- | --- | --- |
| `title` / `description` / `author` | `""` | 站点元信息；`title` 用于页头、标题和 RSS |
| `baseURL` | `""` | 站点根地址，用于 canonical、RSS、sitemap；为空时不生成 sitemap |
| `language` | `en` | `<html lang>` 与 RSS language |
| `contentDir` | `content` | Markdown 内容目录 |
| `outputDir` | `public` | 输出目录；默认构建前清空，`-keep` 可保留 |
| `staticDir` | `static` | 静态资源目录，内容复制到输出根目录 |
| `theme` | `""` | 命名主题，在 `themesDir/<name>` 下查找；`default` / `embedded` 使用内嵌主题 |
| `themesDir` | `themes` | 命名主题的根目录 |
| `themeDir` | `""` | 显式主题目录；与 `theme` 二选一，适合旧项目或完整主题 |
| `perPage` | `10` | 首页每页文章数 |
| `timezone` | 本地时区 | 解析无时区日期的时区，例如 `Asia/Shanghai` |
| `mermaid` | `true` | 是否在构建时把 `mermaid` 代码块渲染为 SVG |
| `changelogFile` | `CHANGELOG.md` | Changelog 源文件；设为 `-` / `none` 关闭栏目 |
| `pdf` | `true` | 是否为文章和 Changelog 生成 PDF |
| `pdfFont` | 自动探测 | TTF/TTC 字体路径；建议包含中文 |
| `markdown` | `true` | 是否输出原始 Markdown 和 `/llms.txt` |
| `plugins` | `{}` | 构建时外部程序插件，见[插件](/posts/docs/plugins/) |
| `hooks` | `{}` | 构建前后 shell 钩子，见[构建钩子](/posts/docs/hooks/) |
| `headerFile` | `header.md` | 全站页头 Markdown；设为 `-` / `none` 关闭 |
| `footerFile` | `footer.md` | 全站页脚 Markdown；设为 `-` / `none` 关闭 |
| `sideFile` | `side.md` | 目录树覆盖文件；设为 `-` / `none` 时始终用自动树 |
| `extra` | `{}` | 任意站点级数据，模板通过 `.Site.Extra` 读取 |

未知字段会被忽略，不会导致构建失败。

## 路径解析

```text
sites/
├── blog.json        # contentDir: "../shared/content"
├── static/          # 相对 blog.json 的 static/
└── ...
```

```bash
mdssg build -config sites/blog.json
```

- `contentDir`、`outputDir`、`staticDir`、`themesDir`、`themeDir` 以及各 Markdown 文件路径都相对于配置文件
- `outputDir` 不能是项目根、内容目录或文件系统根目录，配置加载时会直接报错
- `baseURL` 末尾的 `/` 会被去掉；为空时 canonical 和 RSS 链接退化为站点根路径

## 命令行覆盖

命令行参数优先级高于配置文件：

```bash
mdssg build -config site.json -o dist -jobs 2
```

| 参数 | 适用命令 | 说明 |
| --- | --- | --- |
| `-c` / `-config <path>` | 全部 | 配置文件路径，默认 `site.json` |
| `-drafts` | `build`、`serve` | 包含 `draft: true` 的文章 |
| `-incremental` | `build` | 复用未变化输出并清理过期文件（隐含 `-keep`） |
| `-keep` | `build` | 保留输出目录，不先清空 |
| `-jobs <n>` | `build` | 并行渲染页面上限；默认 `GOMAXPROCS`，最多 8 |
| `-o <dir>` | `build` | 临时覆盖 `outputDir` |
| `-addr <addr>` | `serve` | 监听地址，默认 `localhost:8080` |
| `-force` | `init` | 覆盖已存在的脚手架文件 |

## baseURL 与绝对链接

设置 `baseURL` 后：

- 页面 `<head>` 输出 canonical
- RSS 条目使用绝对链接
- 生成 `sitemap.xml`，`robots.txt` 追加 sitemap 地址

不设置 `baseURL` 时站点仍可本地预览和部署，但没有 sitemap，RSS 链接为相对路径。

## extra 扩展数据

`extra` 可以是任意 JSON 对象，模板中通过 `.Site.Extra` 读取：

```json
{
  "extra": {
    "repo": "https://github.com/example/mdssg",
    "analytics": false
  }
}
```

```html
<a href="{{ .Site.Extra.repo }}">源码</a>
```

文章自己的扩展字段写在 front matter 里，存放在 `.Post.Extra`，见[内容与 Front matter](/posts/docs/content/)。
