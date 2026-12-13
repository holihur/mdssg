---
title: 15 项目｜C++ plugin host 消费 C wire ABI
date: 2026-12-13
tags: [cpp, 琥珀书]
description: RAII 包装 C 句柄、dlopen 加载插件、错误转换和卸载顺序。
---

> **问题**　C 库提供不透明句柄，C++ 怎样安全地拥有、调用和释放它？

## C ABI

```c
typedef struct wire_ctx wire_ctx;
wire_ctx *wire_open(const char *path);
void wire_close(wire_ctx *ctx);
int wire_send(wire_ctx *ctx, const void *buf, size_t len);
```

## RAII 包装

```cpp
class Wire {
public:
    explicit Wire(const char *path) : ctx_(wire_open(path)) {
        if (!ctx_) throw std::runtime_error("wire_open failed");
    }
    ~Wire() { wire_close(ctx_); }

    Wire(const Wire &) = delete;
    Wire &operator=(const Wire &) = delete;

    void send(std::span<const std::byte> data) {
        if (wire_send(ctx_, data.data(), data.size()) != 0)
            throw std::runtime_error("wire_send failed");
    }

private:
    wire_ctx *ctx_;
};
```

## 插件加载

```cpp
class Plugin {
public:
    explicit Plugin(const std::string &path) : handle_(dlopen(path.c_str(), RTLD_NOW | RTLD_LOCAL)) {
        if (!handle_) throw std::runtime_error(dlerror());
    }
    ~Plugin() {
        if (handle_) dlclose(handle_);
    }
    // 取符号、检查版本、调用
private:
    void *handle_;
};
```

顺序：先创建依赖对象，再加载插件；销毁时先卸载插件，再释放依赖。

## 错误转换

- C 错误码 → C++ 异常/`expected`
- 不让异常穿过 C ABI
- 记录插件名、版本、路径
- 插件回调里捕获所有异常

## 结论

- C 句柄用 RAII 拥有
- C++ 异常不跨 ABI
- 版本检查在加载时做
- 卸载顺序和对象生命周期必须明确
- 插件隔离不了崩溃；需要进程隔离时另说

## 验证

```bash
g++ -std=c++20 -Wall -Wextra -ldl host.cpp wire.c -o host
./host ./libplugin.so
```

用 ASan 跑加载/卸载，确认没有 use-after-dlclose。
