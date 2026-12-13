---
title: 03 验证器
date: 2026-12-13
tags: [ebpf, linux, 琥珀书]
description: 为什么 eBPF 程序会被拒：指针、边界、循环、map、helper 和复杂度。
---

> **问题**　代码明明能编译，为什么 `bpf()` 返回 EACCES/ EINVAL？

## 验证器检查什么

- 控制流是否有界、可达
- 指针类型/范围/对齐
- 栈是否初始化、是否越界
- map key/value 大小
- helper 参数/返回值
- 是否调用允许的 kfunc
- 指令数/复杂度

## 常见拒绝

| 错误 | 原因 |
| --- | --- |
| invalid mem access | 指针未检查/null/越界 |
| unbounded loop | 循环没有可证明上界 |
| invalid stack offset | 栈越界/未初始化 |
| map lookup with invalid key | key 大小/指针不对 |
| helper call not allowed | 程序类型不允许该 helper |
| too many instructions | 复杂度超限 |

## 指针规则

```c
struct task_struct *task = (void *)bpf_get_current_task();
if (!task) return 0;
u32 pid = BPF_CORE_READ(task, pid); // 需要 BTF/CO-RE
```

- 不能直接解引用任意内核指针
- 需要 `bpf_probe_read_kernel` 或 CO-RE 读
- 边界检查要在所有路径上成立
- 指针算术有限制

## 循环

```c
for (int i = 0; i < 100; i++) { ... } // 有界
```

有界循环需要验证器能证明上界；不是所有 while 都能通过。

## 结论

- 验证器是安全边界，不是编译器 bug
- 先看 verifier log，再改代码
- 所有指针/边界/循环都要可证明
- 不同内核版本验证器行为不同
- 复杂程序拆小、用 map/helper

## 验证

加载失败时：

```bash
bpftool prog load program.bpf.o /sys/fs/bpf/prog
```

看完整 verifier log；用 `-v`/libbpf log level 获取细节。
