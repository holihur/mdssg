---
title: 构建钩子
date: 2026-12-13
tags: [docs]
description: 在构建前后执行 shell 命令：生成资源、同步文件、通知和失败处理。
---

构建钩子用于在 Mdssg 构建的固定位置执行外部命令：

```text
pre hook
  ↓
读取内容 / 导航 / 模板
  ↓
清理并写入 public/
  ↓
post hook
```

## 配置

在 `site.json` 中：

```json
{
  "hooks": {
    "pre": "npm run build:assets",
    "post": "rsync -a public/ deploy@example.com:/srv/site/",
    "timeout": "10m"
  }
}
```

| 字段 | 默认 | 说明 |
| --- | --- | --- |
| `pre` | 空 | 构建开始前执行；可以生成 `content/` 或 `static/` |
| `post` | 空 | 所有页面、PDF、Markdown、静态资源写完后执行 |
| `timeout` | `10m` | 单个钩子的超时，Go duration 格式 |

空字符串表示跳过对应钩子。

## 执行环境

命令通过平台 shell 执行：

- Linux/macOS：`/bin/sh -c`
- Windows：`cmd /C`
- 工作目录：`site.json` 所在目录
- stdout/stderr：直接接到构建进程，CI 日志里可见

注入的环境变量：

```text
MDSSG_PHASE=pre|post
MDSSG_HOOK=pre|post
MDSSG_SITE_DIR=/path/to/site
MDSSG_OUTPUT_DIR=/path/to/site/public
MDSSG_CONFIG=/path/to/site/site.json
```

## 适合放在 pre

- 生成 `static/` 下的资源：CSS、字体、图片、搜索数据
- 从外部 API/数据库导出 Markdown 到 `content/`
- 运行代码生成器、schema 校验、链接预检
- 准备 PDF 所需字体

`pre` 在清理 `public/` 之前执行，所以**不要**把最终产物直接写到 `public/`；下一次清理会删掉。要留在站点里的文件写到 `content/` 或 `static/`。

## 适合放在 post

- 上传 `public/` 到对象存储、rsync 到服务器
- 触发 CDN 刷新、通知、提交索引
- 对生成结果做 gzip/brotli、校验和、部署清单
- 归档 PDF 或 Markdown

`post` 在 `prune` 和缓存保存之后执行，适合处理最终目录。

## 失败与超时

- 任一钩子返回非零：构建失败，错误信息带 `pre hook failed` / `post hook failed`
- 超时：进程被取消，错误信息带超时时间
- `pre` 失败时，已有 `public/` 不会被清理
- `post` 失败时，`public/` 已经生成，但命令会返回失败，CI 应停止发布

```bash
mdssg build
# pre hook failed: exit status 7
```

## watch / serve

`mdssg watch` 和 `mdssg serve` 每次重建都会执行钩子。不要在 `post` 里再次运行 `mdssg build`，否则会递归构建；也不要在 `pre` 里修改会被监听且每次都会变化的文件，否则可能形成重建循环。

## 安全边界

钩子是 `site.json` 中的**可信 shell 命令**，以当前用户权限执行，不是沙箱：

- 不要允许文章 front matter、远程内容或用户输入决定命令
- 不要把密钥直接写进命令；使用 CI 环境变量
- 不可信内容应在隔离容器中构建
- 只给钩子必要的文件和网络权限

钩子与[插件](/posts/docs/plugins/)的区别：插件由代码块触发、只处理单段内容；钩子由构建阶段触发、可以操作整个站点和外部系统。
