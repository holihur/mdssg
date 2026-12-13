# Changelog

Mdssg 的所有重要变更都记录在这里。

## Unreleased

### Added

- 构建时 IO 插件：在 `site.json` 注册外部命令，把 fenced code block 内容经 stdin/参数传入，将 PNG/JPEG/SVG/文本结果嵌入 HTML 和 PDF
- PDF 支持嵌入 PNG/JPEG 图片；插件输出带超时、大小限制、格式校验与 `.mdssg/plugins/` 磁盘缓存
- 新增[插件文档](/posts/docs/plugins/)，包含字段、安全边界、缓存与后续改进
- 左侧目录树按栏目收窄：文档、示例、琥珀书、项目互不混排；侧栏标题显示当前栏目，顶层单篇文章保留完整树
- 上一篇/下一篇同样按栏目收窄，不再跨栏目跳转
- 桌面端侧栏折叠分组默认隐藏 `→`，悬停/聚焦才显示；展开分组保留 `↓`
- Mermaid 去掉右下角放大按钮，改为直接点击图表放大
- 主题系统：新增 `theme` / `themesDir` 命名主题，支持只覆盖部分模板和静态资源，缺失部分回退内嵌默认主题
- 可选 `theme.json`：主题名称、版本、作者、描述和自定义 config，通过 `.Site.Theme` 暴露给模板
- 静态资源按“内嵌 → 主题 → 项目 static”分层覆盖；`themeDir` 继续支持
- 新增《Go：工程与运行时》18 章，与 Rust 系列同级；项目改为健康检查 CLI、HTTP 服务、反向代理和单二进制部署
- 新增《翻车集》与标本《goroutine 很便宜，直到它不是》《Rust 不会死锁》：50,000 个 goroutine 停在 chansend；Rust 两个 Arc<Mutex> 相反加锁顺序死锁，均附真实输出、修复对照和回归测试
- 新增《改观｜判断版本史》与第一篇《我曾以为“零依赖”是最高原则》、第二篇《静态站点生成的不是网页，是内容的多个投影》：用旧我/触发/证据/新我/代价/仍然不确定的 diff 记录判断变化
- 新增《C：机器契约》14 章与《C++：抽象成本》16 章目录，并生成全部 14 + 16 章
- 新增《ASM：机器指令》10 章：x86-64 寄存器、ABI、系统调用、C 到汇编、调试和内联汇编
- 新增《项目管理：约束与交付》12 章：目标、范围、估算、计划、风险、执行、验收、责任、变更、事故、AI 交付与延期案例
- 新增《TCP/IP：协议与网络》12 章：封装、IP/路由、TCP 状态机、重传、拥塞、socket、抓包、排障与性能
- 新增《iptables：规则、连接与 NAT》专题：表/链、包路径、NAT、conntrack、Docker、排障与 nftables 替代
- 新增《MQTT：消息与连接》10 章：发布/订阅、QoS、主题、retained/LWT、会话持久化、安全、重连、运维与排障
- 新增《I/O 多路复用》8 章：select、poll、epoll、kqueue、Linux AIO、io_uring 与选型压测
- 新增《eBPF：内核可编程边界》10 章：验证器、hook、map、BTF/CO-RE、bpftrace、XDP/TC、安全和 TCP 追踪项目
- 新增《WebAssembly：模块、内存与边界》10 章：模块、线性内存、JS 边界、WAT、WASI、组件模型、安全与双端项目
- Markdown 兼容性提升到 CommonMark 0.31.2 的 **100%**（652/652 官方示例）：补全多行链接引用定义、惰性引用块、HTML block 类型、空链接、实体/URL 转义、列表缩进与嵌套、Tab 展开和引用链接边界，并加入 conformance test
- 新增 [Mermaid 图鉴](/posts/docs/mermaid-gallery/)：同一页面展示 30 种内置图表类型，包含 flowchart、sequence、class、state、ER、gantt、C4、architecture、mindmap、treeview、kanban、block、railroad、wardley、venn、ZenUML 等
- Mermaid 几何目标达到 **100%**：class 图使用 source-forward rank，note 子节点参与父节点定位，稠密 ER 图采用链式列对齐；parity 改为按节点包围盒归一化的布局相对几何，当前 **42/42 = 100%**，最大误差 2.653%


- 翻车集新增《弱网下的 MQTT QoS 2》：订阅者已收到消息，发布者因 PUBCOMP 丢失超时；附定向丢帧代理和实测日志
- 新增《Python：工程与自动化》12 章：工具链、类型、对象、迭代器、异常、打包、测试、GIL、asyncio、性能、自动化和 AI 工程
- 新增《AI 时代的软件工程：验收成为瓶颈》：生成成本坍塌、规格、测试来源、diff 审查、供应链、责任和生产质量
- 新增 [容器实现与原理](/posts/amber-book/containers/) 文档：镜像层、namespace/cgroup、runc/containerd、overlay、网络、Dockerfile 与安全边界
- 阅读书签：自动记录每篇文章的滚动位置，回到页面时显示「书签 · N%」，点击回到上次位置；右上角不再有页签栏
- 新增构建钩子：`hooks.pre` / `hooks.post` / `hooks.timeout`，在构建前后执行可信 shell 命令，工作目录为站点根目录，注入 `MDSSG_PHASE`、`MDSSG_SITE_DIR`、`MDSSG_OUTPUT_DIR`、`MDSSG_CONFIG`；失败或超时中止构建

- 新增《系统调用：能力与边界》11 章：进程、文件、内存、网络、epoll、时间、信号、IPC、身份安全和直接调用边界
- 新增 Linux x86-64 全部 373 个 syscall 编号索引，按类别给出短描述、边界与替代方向
- 去掉“修习录/卷一/关卡/通关/战利品”等系列叙事，改成直接标题与问题/证据/结论/边界结构
- 语法高亮新增 Dockerfile / Containerfile：指令、`AS`、构建参数、`--flag`、变量、字符串和注释
- 主题系统：`theme` / `themesDir` 命名主题、可选 `theme.json`、部分模板/静态资源回退

## 0.1.0 - 2026-12-08

### Added

#### Markdown 与内容

- 基于 AST 的 Markdown 解析器：block 容器递归解析，inline 使用 delimiter stack，不使用正则拼接
- ATX / Setext 标题、段落、引用、分割线、有序/无序/嵌套列表、任务列表、围栏/缩进代码块、GFM 表格、删除线
- 行内代码、代码块、链接、图片、引用式链接、自动链接、内联 HTML、转义、硬换行
- front matter：标题、日期、标签、草稿、摘要、slug、作者、自定义模板与任意扩展字段
- `content/` 支持任意层级子目录并保留嵌套 URL；`index.md` 表示它所在的目录
- 站点文档：`content/docs/` 覆盖入门、配置、写作、导航、主题、导出、Mermaid、部署与开发，并用 `side.md` 组织目录树

#### 站点与主题

- 静态站点生成：首页分页、`/posts/` 全站目录、文章页、标签云与标签页、按年归档、404
- 页内 TOC：根据 h2/h3 自动生成嵌套目录，宽屏吸附在正文右侧、移动端折叠
- 站点目录树：按 `content/` 目录层级生成左侧导航（`side.md` 可覆盖），当前文章与父级分组高亮
- 明暗主题：Auto / Light / Dark，跟随系统并记忆选择，浏览器地址栏颜色同步
- 响应式布局：流式字号、代码/表格/图表横向滚动、触控友好的主题切换
- 移动端适配：`viewport-fit=cover` 与 safe-area 内边距、约 44px 触控目标、窄屏精简 Home、目录树/TOC 限高滚动、16px 正文、Mermaid 宽图最小宽度、theme-color 跟随主题
- 移动端修复：网格子项设置 `min-width: 0`，长代码块和宽表格不再把整页撑出横向滚动
- 文章操作：Download PDF 与 Raw Markdown 折叠进 Export 菜单，点击外部或按 Esc 关闭
- 全站搜索：构建期 `search.json` + `/search/` 页面，支持标题/小节/正文检索、`Cmd/Ctrl+K` 与 `/` 快捷键
- 文档体验：文档优先首页、面包屑、按 `side.md` 顺序的上一篇/下一篇、TOC 滚动高亮、阅读进度和回到顶部
- 移动导航：吸顶「目录 / 本页」按钮 + 底部抽屉，替代首屏两张目录卡片
- 界面本地化：按 `language` 切换中英文 UI 文案，覆盖导航、目录、分页、搜索、反馈和 aria-label
- 侧栏分组可折叠，当前分组自动展开；代码块增加语言标签和独立工具条
- 文章页增加「这页有帮助吗」本地反馈；404 页面提供站内搜索入口
- 琥珀书栏目：`content/amber-book/` 的 Rust：所有权与代价系列（基础 12 章 + 原理 7 章 + 项目 5 章 + 质量 5 章 + AI 协作附录，含可运行示例与手写 JSON 解析器），并加入《AI 时代，为什么有些东西仍然需要十个月》长文
- 新增 `mdssg watch`：只监听并重建，不启动 HTTP 服务，支持 `-drafts`、`-jobs`、`-o`
- 图表放大：点击 Mermaid 图或右上角按钮打开全屏灯箱，Esc/遮罩关闭
- 页脚优化：版权与明暗切换在手机上保持单行，窄屏隐藏「Built with」说明
- 页头/页脚 Markdown：根目录 `header.md` / `footer.md` 渲染后插入全站页面
- `/changelog/` 栏目：读取 `CHANGELOG.md` 生成页面并加入导航与 sitemap
- RSS 2.0、`sitemap.xml`、`robots.txt`
- 主题模板与静态资源可覆盖，项目 `static/` 最后复制；单文件即可微调内置主题

#### 语法高亮与代码

- 零依赖语法高亮：Go、JavaScript/TypeScript、Python、Bash、JSON、YAML/TOML、HTML/CSS、SQL、Rust、C/C++、Java、Diff；HTML 与 PDF 共用 token 颜色
- 代码复制：代码块右上角提供 Copy 按钮，复制纯文本并兼容旧浏览器

#### PDF 与 Agent 输出

- PDF 下载：纯 Go PDF 写入器、TrueType/TTC 字体解析与子集嵌入，文章页通过 Export 菜单下载；PDF 书签按标题层级嵌套
- PDF 排版：拉丁正文、代码和中文分别使用无衬线、等宽与 CJK 字体，按实际用字子集嵌入，避免中文字体渲染英文与代码
- 原始 Markdown 输出：文章和 Changelog 同时生成 `.md` 原文与 `/llms.txt` 索引，面向 agent / LLM

#### Mermaid

- Mermaid 图表：Go 构建期渲染冻结 11.17.2 语料的 30+ 图表类型为内联 SVG 与 PDF 矢量图，无 JS、无 CDN；官方语料 1665/1665
- Mermaid 语法净化：`accTitle` / `accDescr` 不再生成节点，`:::class` 样式从 class/state/ER/requirement/mindmap 标签移除，kanban 按缩进区分列/卡片，cynefin/eventmodeling 连接与 quadrant 轴端点、block 复合形状/多引用均进入场景模型
- Mermaid 语义修复：block 宽标签/嵌套、treemap 层级、C4 标签/边界、requirement 字段、venn union、mindmap 根标签、railroad/ZenUML 结构
- Mermaid 语义增强：block 多节点/columns、treeView 层级与元数据、packet 相对偏移、xychart 命名曲线、wardley evolve/note、eventmodeling data/帧连接、ishikawa 父子原因、gitGraph commit 标签、gantt until/after/milestone/excludes、flowchart 边 ID、sequence participant 元数据/形状、class 注解/链接、ER 属性注释列、class note/cssClass、ER subgraph 标题、gitGraph merge/cherry-pick/init 主分支、kanban 内联元数据、xychart 点标签/轴标题、wardley pipeline/带标签连线、block 圆角标签、C4 deployment 技术字段、flowchart 第二子图多行标签、wardley pipeline/annotations/accelerator/evolution/双向与反向连线/label 偏移/坐标轴语义/编号注解与 pipeline 演化连线、kanban 元数据内容、architecture junction、Math 文本、ZenUML 裸同步消息/方法调用/返回与命名实体解码、严格 Mermaid 构建诊断、ER subgraph 分组/嵌套、class 标签/命名空间别名、radar 轴别名、gitGraph 分支配置、ER 引号标签与跨类型引号清理
- Mermaid 诊断：非法 transition/edge/relation/class 返回带类型/行号/原因的 `DiagnosticError`，不再触发空节点递归
- Mermaid 兼容性：`mermaidcompat` 解析门禁 + `mermaidparity` 官方参考拓扑/几何报告（节点/边/标签/连接关系，flowchart/class/ER 连通性，Dagre 类型 5% 目标）

#### 构建与工具

- 开发服务器：监听内容、主题、静态资源、配置、页头/页脚与 `side.md`，自动重建并刷新浏览器
- 增量构建：`build -incremental` 跳过未变化的页面、PDF 和静态资源，并清理过期输出；`serve` 默认增量重建
- 并行渲染：`build -jobs N` 使用有界 worker pool 并行渲染页面，默认 `GOMAXPROCS`（最多 8），输出与串行构建一致
- 单二进制、零第三方 Go 依赖，工具链由 mise 固定

### Notes

- Mermaid 冻结在 11.17.2；Dagre 类型（flowchart / class / state / ER）以 5% 归一化几何误差为目标，已知偏差见 `MERMAID_COMPAT.md`
- 站点资源使用 `/static/...` 绝对路径，默认按域名根路径部署；子路径部署需要调整主题路径
- Markdown 中的原始 HTML 会按 CommonMark 原样输出；内容来源不可信时应在构建前净化
