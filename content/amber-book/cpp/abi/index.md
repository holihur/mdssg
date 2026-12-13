---
title: 13 ABI、动态库与插件边界
date: 2026-12-13
tags: [cpp, 琥珀书]
description: extern "C"、不透明句柄、虚表、符号可见性和 dlopen：C++ 的二进制边界。
---

> **问题**　为什么 C++ 函数不能直接作为跨编译器插件 ABI？

C++ 没有稳定 ABI：

- 名字修饰随编译器/版本变化
- 类布局、虚表、异常机制可能不同
- 标准库类型（`std::string`、`std::vector`）跨边界不安全
- 内联/模板不产生稳定符号

## 稳定边界

用 C ABI：

```cpp
extern "C" {
    typedef struct plugin plugin;
    plugin *plugin_open(const char *path);
    void plugin_close(plugin *);
    int plugin_run(plugin *, const char *input);
}
```

- 不透明句柄隐藏 C++ 布局
- 只传 C 类型（`int32_t`、`const char*`、`void*`）
- 错误码/版本函数显式
- 谁分配谁释放写进文档

## dlopen

```cpp
void *h = dlopen("./libplugin.so", RTLD_NOW | RTLD_LOCAL);
auto open = reinterpret_cast<plugin *(*)(const char *)>(
    dlsym(h, "plugin_open"));
```

- `RTLD_NOW` 立即解析，错误早暴露
- `RTLD_LOCAL` 避免符号污染
- 检查 `dlerror()`
- 关闭前确保没有对象还在使用库里的代码

## 符号可见性

```bash
g++ -fPIC -fvisibility=hidden -shared plugin.cpp -o libplugin.so
```

只导出 `extern "C"` 的 API；其余符号隐藏。

## 结论

- C++ 插件边界应降到 C ABI
- 不透明句柄 + 固定宽度类型 + 错误码 + 版本
- 不跨边界传 STL 类型
- 动态库加载/卸载有生命周期，不能只 `dlclose` 了事

## 验证

```bash
g++ -std=c++20 -fPIC -fvisibility=hidden -shared plugin.cpp -o libplugin.so
nm -D --defined-only libplugin.so
```

只应看到 C API 符号。写一个 host 用 `dlopen` 调用并卸载。
