---
title: 12 项目｜稳定 C ABI 的 wire 库
date: 2026-12-13
tags: [c, 琥珀书]
description: 不透明句柄、错误码、版本和符号可见性：给 C++/其他语言一个稳定边界。
---

> **问题**　怎样让 C++ 插件安全地使用 C 库，而不把 C 的内部布局暴露出去？

## 头文件

```c
/* wire.h */
#ifndef WIRE_H
#define WIRE_H

#include <stddef.h>
#include <stdint.h>

#ifdef __cplusplus
extern "C" {
#endif

typedef struct wire_ctx wire_ctx;

enum wire_status {
    WIRE_OK = 0,
    WIRE_ERR_ARG = 1,
    WIRE_ERR_IO = 2,
    WIRE_ERR_NOMEM = 3,
};

wire_ctx *wire_open(const char *path);
void wire_close(wire_ctx *ctx);
enum wire_status wire_send(wire_ctx *ctx, const void *buf, size_t len);
const char *wire_last_error(const wire_ctx *ctx);

#ifdef __cplusplus
}
#endif

#endif
```

## 实现

- `struct wire_ctx` 定义只在 `.c` 里；外部只有不透明指针
- 所有函数检查 `NULL`
- 错误码跨 ABI 稳定；不要返回 `errno` 作为唯一接口
- `wire_last_error` 返回的指针生命周期写进文档
- 用 `-fvisibility=hidden` + 显式 `WIRE_API` 导出
- 版本函数：

```c
uint32_t wire_abi_version(void);
```

## 二进制兼容

- 不改变已有函数签名
- 不改变结构体布局（外部看不到，但句柄内部可以）
- 只追加新函数
- 错误码只追加，不复用旧值
- 不跨边界传 `size_t` 以外的平台相关类型（用 `uint64_t`）

## 结论

- C ABI 是跨语言最稳的边界
- 不透明句柄把实现细节锁在库内
- 错误码、所有权、生命周期必须写清楚
- 符号可见性是 ABI 的一部分

## 验证

```bash
cc -std=c17 -fPIC -fvisibility=hidden -shared wire.c -o libwire.so
nm -D --defined-only libwire.so
```

只应看到 `wire_*` 和版本函数。写一个 C++ 小程序 `extern "C"` 包含头文件并链接，验证无名字修饰问题。
