---
title: 10 内联汇编与边界
date: 2026-12-13
tags: [asm, 琥珀书]
description: GCC 内联汇编的约束、clobber、volatile，以及什么时候不该用。
---

> **问题**　什么时候必须写内联汇编，什么时候只是在给自己制造 ABI bug？

## 基本形式

```c
static inline unsigned long rdtsc(void) {
    unsigned int lo, hi;
    __asm__ __volatile__("rdtsc" : "=a"(lo), "=d"(hi));
    return ((unsigned long)hi << 32) | lo;
}
```

- `volatile`：不要删除/重排（但仍不是完整内存屏障）
- `"=a"`：输出到 `rax/eax`
- 输入/输出/clobber 必须准确

## 约束

```c
__asm__("addl %1, %0"
        : "+r"(x)
        : "r"(y)
        : "cc");
```

- `r` 通用寄存器，`m` 内存，`i` 立即数
- `+` 读写，`=` 只写
- `cc` 表示修改 flags
- 漏写 clobber 会让编译器生成错误代码

## 内存屏障

```c
__asm__ __volatile__("" ::: "memory");
```

编译器屏障，阻止编译器重排内存访问；不是 CPU 屏障。CPU 屏障用 `mfence`/`lfence`/`sfence` 或原子指令。

## 什么时候用

- 访问特殊指令（`rdtsc`、`cpuid`、`pause`）
- 操作系统/嵌入式底层
- 性能关键且编译器无法表达的指令序列

## 什么时候不要用

- 普通算术/内存操作：写 C，让编译器优化
- 需要跨平台：用 intrinsics 或库
- 不确定约束/clobber：很容易产生难查的 UB
- 需要内存序：优先 `stdatomic.h` / `std::atomic`

## 结论

- 内联汇编的难点是约束和编译器假设，不是指令本身
- `volatile` 不等于内存屏障
- clobber 漏写是隐蔽 bug
- 先证明 C 版本不够快，再写汇编
- 写完后用不同优化级别和 sanitizer 验证

## 验证

实现 `rdtsc`，在 `-O0/-O2` 下打印前后差值；再用 `__asm__ volatile("" ::: "memory")` 观察编译器重排变化。
