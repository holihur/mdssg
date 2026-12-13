---
title: 10 constexpr、modules 与 coroutines
date: 2026-12-13
tags: [cpp, 琥珀书]
description: 编译期计算、模块边界和惰性协程：把成本前移，把状态机写直。
---

> **问题**　怎样把运行期查表、字符串解析和状态机，移到编译期或写成可恢复函数？

## constexpr

```cpp
constexpr int fib(int n) {
    return n < 2 ? n : fib(n - 1) + fib(n - 2);
}

constexpr int x = fib(10);       // 编译期
static_assert(x == 55);

constexpr auto table = [] {
    std::array<int, 5> a{};
    for (int i = 0; i < 5; ++i) a[i] = i * i;
    return a;
}();
```

C++20 起 `constexpr` 函数可以包含循环、分支、局部变量；不能有未定义行为。

## modules

```cpp
// math.cppm
export module math;
export int add(int a, int b) { return a + b; }
```

```cpp
import math;
int main() { return add(1, 2); }
```

- 模块替代头文件展开，减少宏泄漏和编译依赖
- 需要编译器/构建系统支持（GCC/Clang/MSVC 版本差异大）
- 模块接口单元和实现单元要分清

## coroutines

```cpp
Generator<int> range(int n) {
    for (int i = 0; i < n; ++i)
        co_yield i;
}
```

协程把函数变成状态机：

- `co_await` 挂起
- `co_yield` 产出一个值
- `co_return` 结束

标准库只提供语言机制，`Generator`/`Task` 要自己写或引入库。

## 结论

- `constexpr` 把计算移到编译期，但会增加编译时间
- modules 改善编译边界，但工具链支持是现实问题
- coroutines 适合惰性序列、异步任务、状态机
- 三者都不是免费：错误信息、调试、ABI 都有代价

## 验证

```bash
g++ -std=c++20 -fmodules-ts -Wall -Wextra compile.cpp -o compile
./compile
```

如果 modules 工具链不可用，先只验证 `constexpr` 和 coroutine 最小例子，并记录编译器版本。
