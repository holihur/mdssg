---
title: 琥珀书
date: 2026-12-10
tags: [琥珀书]
description: AI 能写代码，但你要能拍板。琥珀书保存失败、证据和判断，练出读懂、验证、调试和设计系统的底气。
---

凌晨两点，告警群炸了。

CPU 100%，接口全部超时。你打开半小时前 AI 提交的代码，测试全绿，CI 全绿，评论里还写着“已处理并发安全”。同事问：是不是锁用错了？

你盯着那段 `Arc<Mutex<_>>` 或没有退出路径的 `go func()`，说不出话。

这不是“不会写代码”的问题。你能看懂每一行语法，却无法在十秒内判断：锁保护了什么、谁可能死锁、这段 `unsafe` 的不变量还在不在。AI 用 8 秒生成了它，你不知道该用 8 分钟相信它，还是用 8 小时回滚它。

**琥珀书要练的，就是这 8 分钟里的判断力。**

## 你会得到的三种爽感

- **看穿的爽**：编译器刚报错，你已经知道是 move 还是借用冲突；不用试错，不用求 AI“再改一版”。
- **拆解的爽**：一个陌生系统丢过来，你能画出所有权、错误路径和并发边界，把它拆成能验证的小块。
- **拍板的爽**：AI 给你十个方案，你能一眼挑出哪个会上线炸、哪个只是看起来优雅。

这不是鸡汤。它来自一次次亲手写、亲眼看它失败、亲手修正后的底气。

## 读完你能带走什么

- **看懂编译器在说什么**：根据错误定位所有权、类型和生命周期问题，而不是靠猜。
- **从零写出能跑的工具**：不引入第三方库，完成解析、错误处理、测试和性能测量。
- **做技术判断**：知道什么时候用借用、`Rc`、`Arc`、`Mutex`、`unsafe`，以及为什么。
- **读懂标准库和源码**：能查文档、读 trait 约束、理解 API 设计取舍。
- **留下可展示的成果**：Rust 完成零依赖 JSON 解析器和实战项目；Go 完成健康检查、HTTP 服务、反向代理和单二进制部署；C/C++ 从编译链接、ABI 和对象生命周期切入；翻车集留下可复现的失败证据。

## AI 时代为什么还要“琥珀书”

AI 已经能写出语法正确的 Rust、生成脚手架、解释报错。真正稀缺的不再是“敲出代码”，而是：

- 把模糊需求拆成**可验证的规格**和失败路径
- 判断 AI 生成的借用、并发和 `unsafe` 是否真的安全
- 看懂编译器为什么拒绝，而不是反复让 AI “再试一次”
- 为性能、依赖和 API 兼容性做取舍
- 写出能抓住 AI 错误的测试和反例

琥珀书不是反 AI。它让你有资格使用 AI 的结果：**AI 负责加速，你负责定义正确。**

但“加速”有一个边界：代码可以生成，判断必须孕育。AI 能把“从零到草稿”压到几秒，却不能替你把“预测—验证—修正”的循环跑完。就像生孩子仍然需要十个月，理解、直觉和责任感的形成，也有不可压缩的时间。

先读这篇长文：[AI 时代，为什么有些东西仍然需要十个月](/posts/amber-book/why-ten-months/)。

具体的工作流、提示词和审查清单见 [和 AI 结对写 Rust](/posts/amber-book/rust/ai-collaboration/)；Go 的对应部分在[质量](/posts/amber-book/go/quality/)。

## AI 时代的软件工程

[《AI 时代的软件工程：验收成为瓶颈》](/posts/amber-book/ai-engineering/)：生成成本坍塌之后，规格、审查、集成、运行和责任成为新的瓶颈。

## 适合谁

- 已经会一门语言，但一遇到内存、并发、错误传播就心里没底
- 能写业务代码，想进一步设计库、CLI 或系统组件
- 正在准备 Rust / Go 面试，需要把“背概念”变成“能解释、能写出来”
- 厌倦了复制粘贴和框架魔法，想恢复对代码的控制感

## 不适合谁

- 只想快速拼一个 CRUD 页面的人
- 完全不想动手、只想看结论的人
- 期待“三天精通”或背题式速成的人
- 只想把需求丢给 AI、不打算理解结果的人

## 为什么叫“琥珀书”

琥珀不是把生命关起来，而是让一个瞬间的结构穿过时间。

AI 让代码的“生成”变得极快，快到失败、错误路径和判断依据很快被下一次生成覆盖。今天我们缺的不是更多正确示例，而是**保存失败的能力**：把一次崩溃、一个反例、一段 trace、一次 review 的犹豫，封存成可以重新打开的东西。

“琥珀书”想保存的就是这些：

- 失败过的判断，而不是只展示成功
- 能复现的证据，而不是只给结论
- 当时为什么这样选，而不是事后看起来合理
- 人和 AI 各自负责了什么，而不是“模型写的”

不是拒绝现代工具，而是暂时关掉自动补全、脚手架和复制粘贴，回到最朴素的循环：

1. 用最小工具跑通
2. 每一行都能解释
3. 从编译器和文档学习
4. 用测试和测量验证

等基础牢固，再用 IDE、框架和 AI 提效，你会知道它们替你做了什么。

这也是为什么「翻车集」不是附属栏目，而是琥珀书的核心：**先保存失败，再谈掌握。**

## 当前栏目

### [AI 时代，为什么有些东西仍然需要十个月](/posts/amber-book/why-ten-months/)

关于“生成”与“孕育”的区别：为什么 AI 能瞬间写出代码，却不能替你形成判断、品味和责任。

### [Rust：所有权与代价](/posts/amber-book/rust/)

29 章：基础从 `rustc`、所有权和 trait 写到并发、unsafe 和手写 JSON 解析器；原理进入类型系统、宏、异步、内存序、性能和生态；项目交付 CLI、存储、迷你语言、并发队列和发布流程；质量部分用规格、测试、审查、AI 质量门和事故闭环守住质量。每章都有可运行代码、错误、练习和明确的“本章产出”。

Rust 练的是**在编译期把错误逼出来**：所有权、借用、trait、零成本抽象和 `unsafe` 边界。

### [Go：工程与运行时](/posts/amber-book/go/)

18 章：基础打语言与工程基础；并发与运行时讲 goroutine、channel、context、sync、GMP、GC 和 pprof；项目交付健康检查 CLI、HTTP 服务、反向代理和单二进制部署；质量部分用 race、fuzz、benchmark、API 审查、AI 质量门和生产事故守住质量。

Go 练的是**在工程里把复杂度管住**：接口、并发、context、运行时、网络服务和可部署性。它和 Rust 各有各的发挥空间，不是把同一套内容换语法重写。

### [C：机器契约](/posts/amber-book/c/)

14 章：编译链接、对象表示、指针边界、ABI、分配器、POSIX、线程、调试和 C 项目。14 章已全部落地，从[编译、链接与目标文件](/posts/amber-book/c/toolchain/)开始。

### [C++：抽象成本](/posts/amber-book/cpp/)

16 章：生命周期、RAII、移动、模板、concepts、STL/ranges、异常、modules/coroutines、ABI 和 C++ 项目。16 章已全部落地，从[编译模型、ODR 与链接](/posts/amber-book/cpp/compilation/)开始。

### [ASM：机器指令](/posts/amber-book/asm/)

10 章 x86-64 Linux 汇编：寄存器、栈与 ABI、系统调用、从 C 到汇编、调试和内联汇编。不是手写汇编替代 C，而是看懂机器实际执行了什么。

从[最小汇编程序](/posts/amber-book/asm/minimal/)开始。

### [TCP/IP：协议与网络](/posts/amber-book/tcpip/)

12 章：封装、IP/路由、TCP 状态机、重传、拥塞、socket、抓包、排障和性能。不是协议手册，是用包和状态解释网络行为。

从[分层与封装](/posts/amber-book/tcpip/layers/)开始。

### [WebAssembly：模块、内存与边界](/posts/amber-book/wasm/)

10 章：栈式虚拟机、模块/内存、JS 边界、WAT、WASI、组件模型、性能安全和浏览器 + wasmtime 项目。

从[模型](/posts/amber-book/wasm/model/)开始。

### [容器实现与原理](/posts/amber-book/containers/)

镜像层、namespace、cgroup、overlayfs、runc/containerd、网络、Dockerfile 和安全边界。Docker 只是其中一种实现。

从[镜像与进程边界](/posts/amber-book/containers/#1-镜像不是文件系统快照)开始。

### [eBPF：内核可编程边界](/posts/amber-book/ebpf/)

10 章：验证器、hook、map、BTF/CO-RE、bpftrace、XDP/TC、安全和生产项目。不是内核模块，也不是任意内核 C。

从[eBPF 模型](/posts/amber-book/ebpf/model/)开始。

### [I/O 多路复用：select、poll、epoll、kqueue、AIO、io_uring](/posts/amber-book/io/)

8 章：就绪通知 vs 完成通知、select/poll/epoll/kqueue、Linux AIO、io_uring 和选型压测。不是 API 列表，是“内核什么时候通知你、你要自己做什么”。

从[五种 I/O 模型](/posts/amber-book/io/models/)开始。

### [MQTT：消息与连接](/posts/amber-book/mqtt/)

10 章：发布/订阅、连接与会话、QoS、主题、retained/LWT、持久化、安全、客户端重连、broker 运维和排障。不是“轻量 HTTP”，而是交付语义和连接状态。

从[发布/订阅模型](/posts/amber-book/mqtt/model/)开始。

### [Python：工程与自动化](/posts/amber-book/python/)

12 章：类型、对象模型、打包、测试、GIL/多进程、asyncio、性能、自动化和 AI 工程。按可维护项目组织，不是语法速成。

从[工具链与项目布局](/posts/amber-book/python/toolchain/)开始。

### [系统调用：能力与边界](/posts/amber-book/syscall/)

11 章，覆盖 Linux x86-64 常用核心 syscall：进程、文件、内存、网络、epoll、时间、信号、IPC、身份安全。每个调用都写清作用、不能做什么、适合/不适合和替代。

从[基础、进程与执行](/posts/amber-book/syscall/basics/)开始。

### [项目管理：约束与交付](/posts/amber-book/pm/)

12 章：目标、范围、估算、计划、风险、执行、验收、责任、变更、事故、AI 交付和一个延期案例。不是 PMP 术语，是把项目决策落到工件和证据上。

从[项目定义](/posts/amber-book/pm/definition/)开始。

### [翻车集](/posts/amber-book/specimens/)

不按语言分章，也不展示顺利路径。每个标本是一个被广泛相信的判断、一个最小反例、一组真实输出/pprof、一个修复对照和一个回归测试。

目前两篇：

- [goroutine 很便宜，直到它不是](/posts/amber-book/specimens/goroutine-cheap/)：50,000 个 goroutine 停在 `chansend`，约 98 MB 栈内存。讨论的不是“goroutine 贵不贵”，而是“谁负责让它退出”。
- [Rust 不会死锁](/posts/amber-book/specimens/rust-deadlock/)：两个 `Arc<Mutex>`、相反加锁顺序、`exit=124`。编译器保证内存安全，不保证程序还能前进。

翻车集是琥珀书的主线之一：**先证明一个判断会在哪里失效，再谈怎么使用它。**

### [改观｜判断版本史](/posts/amber-book/changes/)

不写教程，写判断的 diff：旧我相信什么、什么让它失效、新我付出了什么代价。

目前两篇：

- [我曾以为“零依赖”是最高原则](/posts/amber-book/changes/zero-dependency/)：从“核心不能有任何依赖”到“核心零依赖，边界显式”。
- [静态站点生成的不是网页，是内容的多个投影](/posts/amber-book/changes/projections/)：同一个二维码要同时成为 HTML 图片、PDF 图像、Markdown 源码和搜索文本。

翻车集保存“事情怎么坏的”，改观保存“人怎么变的”。

C 和 C++ 已各自建立目录与第一章；后续继续补全章节。翻车集会继续收集 Rust、Go、AI 和工程判断的失效边界。
