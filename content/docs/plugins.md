---
title: 插件：构建时调用外部程序
date: 2026-12-10
tags: [docs]
description: 用 IO 插件把二维码、图表等外部工具的产物嵌入 HTML 和 PDF，以及这样设计的边界。
---

这里的“编译时”指**站点构建时**（运行 `mdssg build` / `serve` 时），不是 Go 编译器。Mdssg 的插件不是运行时 JavaScript，也不是动态库，而是**构建时进程**：

```text
Markdown 代码块 -> 启动命令 -> stdin/参数传入内容 -> stdout 返回 PNG/SVG/文本 -> HTML / PDF
```

这样任何语言写的工具都能接入，不需要为 Mdssg 增加依赖。

## 配置

在 `site.json` 里按代码块语言注册插件：

```json
{
  "plugins": {
    "qrcode": {
      "command": "qrencode",
      "args": ["-t", "PNG", "-o", "-", "-l", "M"],
      "input": "arg",
      "format": "png",
      "width": 180,
      "timeout": "5s",
      "maxOutput": 1048576
    }
  }
}
```

然后在 Markdown 里写：

````markdown
```qrcode
https://example.com
```
````

构建时 Mdssg 会执行：

```bash
qrencode -t PNG -o - -l M "https://example.com"
```

把 stdout 的 PNG 嵌入页面和 PDF。`qrencode` 需要提前安装并在 `PATH` 中。

## 字段

| 字段 | 默认值 | 说明 |
| --- | --- | --- |
| `command` | 必填 | 可执行文件；不含路径时从 `PATH` 查找，相对路径相对于 `site.json` |
| `args` | `[]` | 固定参数，不经过 shell，也不做变量替换 |
| `input` | `stdin` | `stdin`：内容写入标准输入；`arg`：内容作为最后一个参数 |
| `format` | `png` | `png` / `jpeg` / `svg` / `text` |
| `width` | `0` | 显示宽度；HTML 为像素，PDF 为点。`0` 使用默认值 |
| `timeout` | `10s` | 超时后终止进程 |
| `maxOutput` | `4 MiB` | stdout 上限，超过则构建失败 |
| `cache` | `true` | 按命令、参数、格式和内容缓存输出到 `.mdssg/plugins/` |

## 输出格式

| 格式 | HTML | PDF | 说明 |
| --- | --- | --- | --- |
| `png` | `<img>` data URI | 嵌入图片 | 推荐；二维码、位图图表 |
| `jpeg` | `<img>` data URI | 嵌入图片 | 照片类输出 |
| `svg` | `<img>` data URI | **不支持** | 需要 PDF 时请改用 PNG，或关闭 PDF |
| `text` | `<pre>` | 等宽代码块 | 纯文本结果 |

SVG 以 `<img src="data:image/svg+xml;base64,...">` 的方式嵌入，不直接内联，避免脚本进入页面。PDF 没有内置 SVG 光栅化器，所以 SVG 插件在导出 PDF 时会给出明确错误。

## 匹配规则

- 只匹配代码块 info 的**第一个字段**：```` ```qrcode ```` 匹配 `qrcode`
- 只有 `site.json` 中注册过的名字才会触发插件；未注册的代码块按普通代码高亮
- 插件名区分大小写
- 插件块的内容原样传入，不解析 Markdown
- 构建失败会带上插件名和 stderr，不会静默降级

## 安全边界

插件会在构建机上以当前用户权限执行任意程序。因此：

- **只从 `site.json` 注册插件**，不要允许文章 front matter 或代码块决定命令
- **不经过 shell**：参数是数组，内容通过 stdin 或单个 argv 传入，避免拼接注入
- **限制输出**：`maxOutput` 防止失控输出
- **限制时间**：`timeout` 防止卡死构建
- **验证格式**：PNG/JPEG 会解码校验，SVG 会检查根元素
- **缓存**：默认缓存到 `.mdssg/plugins/`，删除即可强制刷新

这不是沙箱。不要在不可信内容或多租户环境里开放任意插件命令；如果内容作者不可信，应把构建放进容器，并只暴露白名单命令。

## 缓存与增量构建

缓存键包含：

- 插件配置（命令、参数、输入方式、格式、输出上限）
- 命令文件的大小和修改时间（能找到时）
- 代码块内容

所以修改文章或命令会重新执行；只改无关页面时会复用缓存。如果插件访问网络或依赖时钟，建议设置 `"cache": false`，或删除 `.mdssg/plugins/`。

插件产物也会进入 PDF 的缓存指纹，命令变化后 PDF 会重新生成。

## 后续改进

- 大文件输出改为 `public/plugins/<hash>.<ext>`，避免 data URI 膨胀
- 插件可声明 `pdfCommand`，用不同命令生成 PDF 需要的栅格图
- 支持 `stderr` 日志级别、插件级环境变量白名单
- 支持 `figure` 标题/说明（例如二维码下方文字）
- 在 `watch` 模式下监听插件命令变化，自动失效缓存

## 排错

```bash
# 手动复现
printf '%s' 'https://example.com' | qrencode -t PNG -o - -l M > /tmp/qr.png
file /tmp/qr.png

# 清理插件缓存
rm -rf .mdssg/plugins
```

常见错误：

- `executable file not found`：命令不在 `PATH`，或相对路径写错
- `output is not a valid PNG`：命令把日志写到了 stdout；日志应写 stderr
- `produced more than ... bytes`：调大 `maxOutput`，或让命令输出更小
- `timed out`：调大 `timeout`，或检查命令是否等待输入
