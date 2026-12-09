---
title: 部署
date: 2026-12-09
tags: [docs]
description: 把 public/ 部署到 GitHub Pages、Netlify、Nginx 或对象存储。
---

`public/` 是完整的静态站点，没有服务端依赖。构建一次即可部署到任意静态托管。

## 构建

```bash
mdssg build
```

正式环境建议设置 `baseURL`：

```json
{
  "baseURL": "https://example.com"
}
```

它会影响 canonical、RSS、sitemap 和 `robots.txt` 中的绝对链接。

## GitHub Pages

在仓库中添加 workflow：

```yaml
name: deploy
on:
  push:
    branches: [main]

permissions:
  contents: read
  pages: write
  id-token: write

jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: "1.27.4"
      - run: go build -o mdssg .
      - run: ./mdssg build
      - uses: actions/upload-pages-artifact@v3
        with:
          path: public
  deploy:
    needs: build
    runs-on: ubuntu-latest
    environment:
      name: github-pages
    steps:
      - uses: actions/deploy-pages@v4
```

自定义域名放到 `static/CNAME`，构建后会复制到 `public/CNAME`。

## Netlify / Cloudflare Pages / Vercel

| 设置 | 值 |
| --- | --- |
| Build command | `go build -o mdssg . && ./mdssg build` |
| Publish directory | `public` |
| Go version | `1.27.4` |

如果平台支持 `netlify.toml`：

```toml
[build]
  command = "go build -o mdssg . && ./mdssg build"
  publish = "public"

[build.environment]
  GO_VERSION = "1.27.4"
```

## Nginx

```nginx
server {
    listen 80;
    server_name example.com;
    root /var/www/mdssg/public;

    location / {
        try_files $uri $uri/ =404;
    }

    error_page 404 /404.html;
}
```

## 对象存储

把 `public/` 上传到 S3、OSS、COS 等静态站点桶：

- 索引文档设为 `index.html`
- 错误文档设为 `404.html`
- `static/` 下的文件名带内容指纹（`style.css?v=...`），可以设置长期缓存
- HTML 建议使用较短的缓存时间，发布后能及时更新

## 子路径部署

站点资源使用 `/static/...` 绝对路径，默认按域名根路径部署。如果需要部署到 `https://example.com/docs/`，需要同时调整：

- 主题中的静态资源路径
- `baseURL` 的路径部分
- 反向代理的重写规则

当前主题不内置子路径前缀，最稳妥的方式是使用独立域名或根路径。

## 发布前检查

```bash
mdssg build
test -f public/index.html
test -f public/feed.xml
test -f public/sitemap.xml     # 仅在设置了 baseURL 时存在
```

如果启用了 PDF 和 Markdown，还可以检查：

```bash
ls public/pdf public/posts/*.md
```

## 常见问题

- **页面样式 404**：确认上传了 `public/static/`
- **sitemap 不存在**：检查 `baseURL` 是否为空
- **PDF 按钮消失**：目标构建机没有可用字体，或 `"pdf": false`
- **404 页面没有生效**：在托管平台配置错误文档为 `/404.html`
- **部署后链接指向 localhost**：把 `baseURL` 改为正式域名后重新构建
