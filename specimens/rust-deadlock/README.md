# 翻车标本：Rust 不会死锁

构建：

```bash
cd specimens/rust-deadlock
cargo build
```

复现：

```bash
timeout 2s ./target/debug/deadlock; echo "exit=$?"
```

预期：打印两行 `locked first` 后进程不退出，`timeout` 返回 `124`。

修复：

```bash
./target/debug/fixed
```
