---
title: Rust：所有权与代价
date: 2026-12-10
tags: [rust, 琥珀书]
description: AI 用 8 秒写完，你要用 8 分钟判断。29 章：基础、原理、作品、质量，一条从会写到敢上线的路线。
---

AI 用 8 秒写完一段 Rust。

你要用 8 分钟决定它能不能上线。

这中间差的不是语法，是判断：这段 `clone` 是必要还是逃避？这把锁保护了什么？这个 `unsafe` 的不变量谁来保证？AI 说“没问题”，你敢签字吗？

这套内容不负责让你“看过 Rust”。它负责让你在编译器报错、线上告警和 AI 的自信回答面前，有底气说：**我知道哪里不对。**

```mermaid
flowchart LR
  A["基础"] --> B["原理"]
  B --> C["项目<br/>作品"]
  C --> D["质量<br/>质量"]
```

## 结构

- **基础（01–12）**：工具链、类型、所有权、trait、错误、迭代器、工程、并发、unsafe、JSON 解析器。从零建立手感和判断。
- **原理（进阶 01–07）**：类型系统、宏、异步、内存序、内存布局、性能、生态。知道每一行代码的代价和边界。
- **项目（项目 01–05）**：CLI、存储、迷你语言、并发队列、发布维护。把能力变成能演示、能维护的作品。
- **质量（质量 01–05）**：规格、测试、审查、AI 质量门、生产事故。把作品变成敢上线、能维护的系统。

入口： [基础章节](#volume-one) · [原理导览](/posts/amber-book/rust/advanced/) · [项目导览](/posts/amber-book/rust/projects/) · [质量导览](/posts/amber-book/rust/quality/)

## 29 章

基础 12 章，原理 7 章，项目 5 章，质量 5 章。每章包含：

- **一个问题**：借用检查器、死锁、`unsafe`、性能回归、AI 的幻觉
- **一个产出**：能运行的代码、能解释的模型、能复用的检查清单
- **一次验证**：练习不是课后作业，是你能不能独立复现的证明

会被卡住，会预测错。错误路径和编译器拒绝，才是这部分的主要内容。

这些瞬间比“看过”更有用。

## 你会得到什么

- **第一次让 `rustc` 听你的话**：不是复制示例，而是从空目录写出能跑的程序。
- **第一次预判借用错误**：代码还没编译，你已经知道编译器会拒绝哪一行。
- **第一次拆掉一个死锁**：不是把锁粒度改小碰运气，而是能画出谁在等谁。
- **第一次审查 AI 的 Rust**：它写得很快，你能指出哪里会炸。
- **第一次交出作品**：一个零依赖 JSON 解析器，有错误类型、测试和边界。

## AI 时代：加速生成，不加速孕育

AI 压缩的是“生成”的时间：草稿、样板、搜索结果、第二意见。它不压缩“孕育”的时间：你脑中的所有权模型、对并发的直觉、对 `unsafe` 边界的敬畏、对 API 取舍的判断。

这就像生孩子仍然需要十个月。你可以优化条件，但不能跳过孕期。先读[这篇长文](/posts/amber-book/why-ten-months/)，再回来看下面的章节。

和 AI 的具体协作方式、提示词和审查清单，放在[附录：和 AI 结对写 Rust](/posts/amber-book/rust/ai-collaboration/)。

<a id="volume-one"></a>

## 基础（01–12）

| 章节 | 主题 | 完成后你带走 |
| --- | --- | --- |
| [01](/posts/amber-book/rust/toolchain/) | 工具链与第一行代码 | 从空目录到能运行的 cargo 项目，第一次读懂编译器的拒绝 |
| [02](/posts/amber-book/rust/types/) | 变量、类型与表达式 | 不再靠猜类型：知道 `String`/`&str`、数组、切片和转换的边界 |
| [03](/posts/amber-book/rust/control/) | 函数、控制流与模式匹配 | 把一团 `if/else` 写成穷尽、漏不掉分支的 `match` |
| [04](/posts/amber-book/rust/ownership/) | 所有权、借用与生命周期 | 看穿 move、borrow 和生命周期：能解释拒绝，也能修 |
| [05](/posts/amber-book/rust/structs/) | 结构体、枚举、trait 与泛型 | 把业务规则写进类型，让错误尽量在编译期发生 |
| [06](/posts/amber-book/rust/errors/) | 错误处理 | 分清 panic 与 `Result`，设计能 `match` 的错误 |
| [07](/posts/amber-book/rust/iterators/) | 集合与迭代器 | 用迭代器流水线替代手写循环，短、快、可组合 |
| [08](/posts/amber-book/rust/engineering/) | 模块、测试与工程结构 | 把单文件拆成可测试、可维护的 crate |
| [09](/posts/amber-book/rust/pointers/) | 智能指针与并发 | 在 `Rc`/`Arc`/`Mutex` 之间做选择，不靠运气写并发 |
| [10](/posts/amber-book/rust/unsafe/) | unsafe、FFI 与性能 | 划出安全边界，用数据而不是直觉做优化 |
| [11](/posts/amber-book/rust/json/) | 手写 JSON 解析器 | 从零实现词法、递归下降、错误类型和测试 |
| [12](/posts/amber-book/rust/mastery/) | 精通路线 | 读标准库、设计 API、参与开源，把 Rust 变成长期能力 |

<a id="volume-two"></a>

## 原理（进阶）

基础让你能写，原理让你知道代价。默认你已经完成基础，或者能独立写一个带错误处理和测试的 crate。

| 章节 | 主题 | 完成后你带走 |
| --- | --- | --- |
| [进阶 01](/posts/amber-book/rust/advanced/type-system/) | 类型系统与抽象成本 | 单态化、vtable、关联类型、对象安全和零成本边界 |
| [进阶 02](/posts/amber-book/rust/advanced/macros/) | 宏与代码生成 | `macro_rules!`、derive、过程宏和构建期代码生成 |
| [进阶 03](/posts/amber-book/rust/advanced/async/) | Future、Pin 与执行器 | 手写最小 executor，理解取消和阻塞的代价 |
| [进阶 04](/posts/amber-book/rust/advanced/concurrency/) | 原子、内存序与并发结构 | 用 Acquire/Release 推理，识别死锁和伪共享 |
| [进阶 05](/posts/amber-book/rust/advanced/memory/) | 内存布局、别名与 unsafe | `repr`、`MaybeUninit`、别名规则、Miri 和 FFI |
| [进阶 06](/posts/amber-book/rust/advanced/performance/) | 性能工程与测量 | 建立基准、找热点、减少分配、验证优化 |
| [进阶 07](/posts/amber-book/rust/advanced/ecosystem/) | 生态、工程与领域地图 | workspace、features、semver、发布和各领域选型 |

<a id="volume-three"></a>

## 项目（项目 01–05）

原理让你懂代价，项目逼你交付。前四个项目只用标准库，最后一个项目处理发布、CI、semver 和安全。

| 项目 | 主题 | 交付物 |
| --- | --- | --- |
| [项目 01](/posts/amber-book/rust/projects/cli/) | 日志统计 CLI | 能进管道、有退出码和集成测试的二进制 |
| [项目 02](/posts/amber-book/rust/projects/storage/) | 追加式键值存储 | 能重开、恢复、压缩的存储引擎 |
| [项目 03](/posts/amber-book/rust/projects/language/) | 迷你表达式语言 | 词法、递归下降、AST、求值和错误定位 |
| [项目 04](/posts/amber-book/rust/projects/concurrency/) | 并发任务队列 | 有界队列、背压、优雅退出和 panic 边界 |
| [项目 05](/posts/amber-book/rust/projects/release/) | 发布与维护 | CI、MSRV、semver、安全审计和回滚预案 |

<a id="volume-four"></a>

## 质量（质量 01–05）

作品要经得起真实流量和 AI 生成速度。质量把质量拆成可验证的证据链：规格、测试、审查、AI 质量门、生产事故。

| 章节 | 主题 | 完成后你带走 |
| --- | --- | --- |
| [质量 01](/posts/amber-book/rust/quality/spec/) | 规格与验收 | 把“能跑”变成可验证的完成定义 |
| [质量 02](/posts/amber-book/rust/quality/testing/) | 测试进阶 | 属性测试、fuzz、变异、并发与 Miri |
| [质量 03](/posts/amber-book/rust/quality/review/) | 审查与设计 | Code review、ADR、API/unsafe/依赖审查 |
| [质量 04](/posts/amber-book/rust/quality/ai/) | AI 生成代码的质量门 | 规格驱动、证据链、安全与人工签字 |
| [质量 05](/posts/amber-book/rust/quality/production/) | 生产质量与事故 | SLO、灰度、回滚、事故复盘和回归 |

## 附录：AI 协作

| 章节 | 主题 | 完成后你带走 |
| --- | --- | --- |
| [附录](/posts/amber-book/rust/ai-collaboration/) | 和 AI 结对写 Rust | 用提示词、测试和审查清单，让 AI 加速而不失控 |

## 怎么练

- **按顺序推进**：基础打基础，原理再进深水区；后面的章节默认你带着前面的战利品。
- **每个示例都运行**：把代码放进 `src/main.rs` 或用 `cargo test` 跑。
- **先预测，再编译**：写下“这里会不会报错”，让编译器裁决。
- **先自己写，再用 AI**：第一遍必须自己写；AI 用来给第二意见、反例和审查。
- **完成标准**：能不看资料复现，能解释为什么，能改一个条件后仍然正确。

## 按目标选路线

| 你想做什么 | 优先读 |
| --- | --- |
| 系统、性能、底层 | 04、09、10，再读原理 04–06 |
| Web、异步服务 | 05–08、09，再读原理 03、07 |
| 语言、工具、库设计 | 05、06、08，再读原理 01–02、07 |
| 面试与查漏补缺 | 04、06、09，再用原理 01、04 检验深度 |
| 想做出作品 | 基础完成后，直接走项目；遇到原理问题回原理查 |
| 要上线、带团队、接 AI 代码 | 项目之后走质量，把质量门建起来 |

## 谁会被劝退

- 只想看“10 行代码实现 XXX”的人
- 代码能跑就满足、不想知道为什么的人
- 把 AI 当答案、而不是当陪练的人
- 期待三天精通的人

如果你还在这里，第一关在等你：[工具链与第一行代码](/posts/amber-book/rust/toolchain/)。
