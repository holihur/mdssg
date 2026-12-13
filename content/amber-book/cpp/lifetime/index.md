---
title: 02 对象生命周期与值类别
date: 2026-12-13
tags: [cpp, 琥珀书]
description: 存储期、生命周期、lvalue/xvalue/prvalue：悬垂引用和 moved-from 的根源。
---

> **问题**　为什么返回局部变量的引用是错的，而返回局部变量本身通常没问题？

```cpp
int& bad() {
    int x = 1;
    return x; // x 生命周期结束，悬垂引用
}
```

## 存储期

- automatic：局部变量，作用域结束销毁
- static：整个程序
- thread_local：线程
- dynamic：new/delete、容器分配

生命周期从构造完成开始，到析构开始前结束。存储还在，不代表对象还活着。

## 值类别

```cpp
int x = 1;
int& l = x;              // lvalue reference
int&& r = std::move(x);  // xvalue reference；x 仍存在，但被视为可移动
```

- lvalue：有名字、可取地址
- prvalue：临时值
- xvalue：将亡值，通常来自 `std::move`
- `std::move` 只是 `static_cast<T&&>`，不移动任何东西

## 悬垂

```cpp
const std::string& name() {
    return std::string("tmp"); // 返回临时对象的引用，悬垂
}
```

修复：按值返回，或返回拥有者管理的对象。

```cpp
std::string name() { return "tmp"; }
```

## moved-from

```cpp
std::string a = "hello";
std::string b = std::move(a);
// a 仍可析构、可赋值；但不要假设内容
```

moved-from 对象必须满足类型的不变量，但值未指定。不要依赖它仍是 `"hello"`。

## 结论

- 生命周期和存储期不是一回事
- 返回引用前确认对象活得比引用久
- `std::move` 是类型转换，不是移动构造
- moved-from 只能析构/重新赋值，不能假设内容
- 引用成员、捕获、迭代器都可能悬垂

## 验证

```bash
g++ -std=c++20 -Wall -Wextra -fsanitize=address lifetime.cpp -o lifetime
./lifetime
```

复现一次悬垂引用，用 ASan 观察；再改成按值返回。
