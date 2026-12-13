---
title: 项目：成器｜项目与发布
date: 2026-12-12
tags: [go, 琥珀书]
description: 四个只用标准库的项目：CLI、HTTP 服务、并发队列和发布流程。
---

> **项目战利品**：四个能演示、能部署的 Go 作品，以及一套可重复的发布流程。

前两卷建立模型，这一卷交付。

```mermaid
flowchart LR
  A[健康检查 CLI] --> B[HTTP JSON 服务]
  B --> C[反向代理/限流]
  C --> D[单二进制部署]
```

## 项目

| 项目 | 重点 | 交付物 |
| --- | --- | --- |
| [11 并发健康检查 CLI](/posts/amber-book/go/projects/cli/) | `net/http`、有界并发、超时、退出码 | 可进 CI 的 `healthcheck` |
| [12 HTTP JSON 服务](/posts/amber-book/go/projects/http/) | 路由、中间件、超时、优雅退出 | 可压测的 API |
| [13 反向代理与限流](/posts/amber-book/go/projects/proxy/) | `httputil`、中间件、令牌桶、退出 | 一个网关 |
| [14 单二进制部署](/posts/amber-book/go/projects/release/) | 版本注入、容器、pprof、观测 | 可部署产物 |

## 规则

- 优先标准库；确实需要再引入依赖，并记录理由
- 每个项目都要有 `--help`、错误信息、测试
- 每个阻塞点都要能取消
- 每个服务都要能优雅退出
- 每个二进制都要能说清版本和构建时间

从[日志统计 CLI](/posts/amber-book/go/projects/cli/)开始。
