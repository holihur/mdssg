---
title: 进阶 01｜类型系统与抽象成本
date: 2026-12-10
tags: [rust, 琥珀书]
description: 泛型如何单态化，trait object 如何付出 vtable 代价，以及“零成本抽象”的边界。
---

> **本章产出**：能解释一个抽象在编译后变成了什么，知道什么时候用泛型、什么时候用 `dyn`。

“零成本抽象”是 Rust 的口号，但不是免费的午餐。泛型、trait object、闭包和内联，各自把成本放在了不同地方：编译时间、二进制体积、间接跳转、缓存不友好，或者根本没有成本。

```mermaid
flowchart LR
  A[泛型 T] -->|单态化| B[每种类型一份机器码]
  C[dyn Trait] -->|vtable| D[一份代码 + 间接调用]
  B --> E[快，但可能膨胀]
  D --> F[小，但多一次跳转]
```

## 泛型：编译期展开

```rust
trait Speak {
    fn speak(&self);
}

struct Dog;
struct Cat;

impl Speak for Dog {
    fn speak(&self) {
        println!("woof");
    }
}

impl Speak for Cat {
    fn speak(&self) {
        println!("meow");
    }
}

fn static_speak<T: Speak>(animal: &T) {
    animal.speak();
}

fn dynamic_speak(animal: &dyn Speak) {
    animal.speak();
}

fn main() {
    static_speak(&Dog);
    static_speak(&Cat);
    dynamic_speak(&Dog);
    dynamic_speak(&Cat);
}
```

`static_speak` 会为 `Dog` 和 `Cat` 各生成一份函数。编译器知道具体类型，可以直接内联、去虚化、做常量传播。

这种“为每种类型生成一份代码”叫**单态化**。它让泛型在运行时几乎零成本，但代价是：

- 编译时间变长
- 二进制体积变大
- 代码缓存（i-cache）压力增加
- 错误信息变长

如果一个泛型函数被 50 种类型实例化，你得到的是 50 份机器码，不是一份。

## dyn Trait：运行时分发

`&dyn Speak` 是一个**胖指针**：两个字宽。

```text
+----------------+     +----------------------+
| data pointer   | --> | Dog / Cat 的具体数据 |
+----------------+     +----------------------+
| vtable pointer | --> | drop / size / align  |
+----------------+     | speak 函数地址        |
                       +----------------------+
```

每次调用 `speak` 都要经过 vtable 间接跳转。它阻止内联，可能影响分支预测和缓存，但能：

- 让不同实现共享同一份代码
- 缩小二进制
- 在集合里混放多种实现

```rust
fn main() {
    let animals: Vec<Box<dyn Speak>> = vec![Box::new(Dog), Box::new(Cat)];
    for animal in &animals {
        animal.speak();
    }
}
```

选择原则：

- 热路径、类型在编译期已知：泛型 / `impl Trait`
- 需要异构集合、插件、运行时选择：`dyn Trait`
- 不确定：先写泛型，测量后再考虑 `dyn`

## 对象安全

不是所有 trait 都能变成 `dyn Trait`。对象安全的 trait 需要：

- 方法不返回 `Self`（除非 `where Self: Sized`）
- 方法没有泛型参数
- 不依赖 `Self: Sized`
- 关联常量通常不允许

```rust
trait CloneLike {
    fn clone_like(&self) -> Self;
}

// fn make(_: &dyn CloneLike) {} // error: 返回 Self，不是对象安全的
```

需要动态分发时，可以把返回 `Self` 的方法拆到另一个 trait，或加 `where Self: Sized`。

## 关联类型 vs 泛型参数

```rust
trait Container {
    type Item;
    fn first(&self) -> Option<&Self::Item>;
}

struct Numbers(Vec<i32>);

impl Container for Numbers {
    type Item = i32;

    fn first(&self) -> Option<&Self::Item> {
        self.0.first()
    }
}

fn main() {
    let numbers = Numbers(vec![1, 2, 3]);
    println!("{:?}", numbers.first());
}
```

- `trait Container<T>`：一个类型可以多次实现，泛型参数参与选择
- `type Item`：一个类型只实现一次，调用方少写类型参数

标准库的 `Iterator::Item`、`Deref::Target` 都是关联类型。

## GAT：带生命周期的关联类型

有时关联类型本身需要生命周期：

```rust
trait Lender {
    type Item<'a>
    where
        Self: 'a;

    fn lend<'a>(&'a self) -> Self::Item<'a>;
}

impl Lender for Vec<String> {
    type Item<'a> = &'a str where Self: 'a;

    fn lend<'a>(&'a self) -> Self::Item<'a> {
        &self[0]
    }
}

fn main() {
    let data = vec![String::from("hello")];
    println!("{}", data.lend());
}
```

GAT 让“借用视图”可以成为 trait 的一部分，常见于 lending iterator、零拷贝解析器和异步流。

## 孤儿规则与新类型

Rust 要求 trait 或类型至少有一个在本地 crate，避免两个库给同一类型实现同一 trait 产生冲突。

```rust
struct Meters(f64);

trait Km {
    fn km(&self) -> f64;
}

impl Km for Meters {
    fn km(&self) -> f64 {
        self.0 / 1000.0
    }
}

fn main() {
    println!("{}", Meters(1500.0).km());
}
```

想给外部类型实现外部 trait，用新类型包装：

```rust
struct Wrapper(Vec<i32>);
```

这层包装也常用来收紧不变量、改变 `Display` 或实现 `From`。

## PhantomData 与零大小类型

```rust
use std::marker::PhantomData;

struct Id<T> {
    value: u64,
    _marker: PhantomData<T>,
}

fn main() {
    let id: Id<String> = Id {
        value: 1,
        _marker: PhantomData,
    };
    println!("{}", id.value);
}
```

`PhantomData<T>` 不占空间，但告诉编译器“这个类型逻辑上拥有/关联 T”，影响 drop check、方差和 auto trait。

## 零成本抽象的边界

“零成本”通常指运行时没有额外开销，但前提是：

- 泛型被单态化并且内联
- 没有动态分发
- 没有为了通过借用检查而额外分配/克隆
- 抽象没有被 `#[inline(never)]` 或跨 crate 边界阻断

以下情况会打破零成本：

- `dyn` 的间接调用
- 返回 `impl Trait` 但调用方无法内联（跨 crate 且未 LTO）
- 大量单态化导致 i-cache 抖动
- `clone()` 伪装成“值语义”
- 用 `RefCell` 把编译期检查变成运行时检查

## 工程笔记

- 先用泛型写清楚，再测量是否需要 `dyn`
- 看到 `Box<dyn Trait>` 就想：这里是否真的需要异构集合？
- `impl Trait` 不是“更高级的泛型”，只是把类型名藏起来
- 关联类型减少调用方类型参数，但降低灵活性
- 读标准库时，注意它为什么选关联类型、为什么加 `where Self: Sized`

## 验证

1. 用 `cargo asm` 或 `objdump` 观察 `static_speak` 是否生成了两份函数。
2. 把 `Vec<Box<dyn Speak>>` 改成泛型枚举，比较二进制体积和调用开销。
3. 给 `Container` 增加 `last` 方法，保持对象安全或解释为什么不能。
4. 用 `PhantomData` 设计一个带单位标记的 `Meters<T>` 类型，防止米和秒混用。

下一章：[宏与代码生成](/posts/amber-book/rust/advanced/macros/)。
