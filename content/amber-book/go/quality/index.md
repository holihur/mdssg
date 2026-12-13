---
title: 质量：守器｜质量与 AI 时代的交付
date: 2026-12-12
tags: [go, 琥珀书, ai]
description: race、fuzz、pprof、API 审查、AI 质量门和生产事故：让 Go 服务敢上线。
---

> **质量战利品**：一套能证明 Go 服务可以上线的证据链，以及在 AI 生成代码面前仍然敢签字的质量门。

Go 的编译很快、部署很轻，这让“先上线再说”变得特别诱人。

但 Go 的 bug 往往不在语法：

- goroutine 泄漏，内存慢慢涨
- 错误被 `_` 掉，事故时没有上下文
- `context.Background()` 让取消失效
- 接口设计过大，测试和演进都困难
- AI 生成的代码测试全绿，但没有覆盖失败路径

这一卷练的是：**怎么知道它真的行。**

```mermaid
flowchart LR
  A[规格] --> B[测试]
  B --> C[race/fuzz]
  C --> D[审查]
  D --> E[CI/灰度]
  E --> F[观测]
  F --> G[事故/回归]
  G --> A
```

## 章节

| 章节 | 主题 | 完成后你带走 |
| --- | --- | --- |
| [15](/posts/amber-book/go/quality/testing/) | 测试进阶 | 表驱动、fuzz、race、benchmark |
| [16](/posts/amber-book/go/quality/review/) | 接口、错误与包审查 | 可测试、可演进的 API |
| [17](/posts/amber-book/go/quality/ai/) | AI 生成 Go 代码的质量门 | 规格、证据、人工签字 |
| [18](/posts/amber-book/go/quality/production/) | 生产质量与事故 | SLO、pprof、复盘、回归 |

## 三条原则

1. **并发必须能证明**：`-race` 是底线，不是可选项。
2. **错误必须能定位**：包装、日志、request ID 缺一不可。
3. **AI 写得越快，验收越要慢**：合并的人负责。

从[测试进阶](/posts/amber-book/go/quality/testing/)开始。
