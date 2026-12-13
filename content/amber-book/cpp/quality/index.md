---
title: 16 sanitizer、fuzz、benchmark 与 API/ABI 审查
date: 2026-12-13
tags: [cpp, 琥珀书]
description: C++ 的质量门：ASan/UBSan/TSan、libFuzzer、基准、API/ABI 和 AI 代码审查。
---

> **问题**　一段 C++ 代码测试全绿，为什么仍然可能悬垂、越界或 ABI 不兼容？

## sanitizer

```bash
g++ -std=c++20 -g -O1 -fsanitize=address,undefined test.cpp -o test
./test

g++ -std=c++20 -g -O1 -fsanitize=thread race.cpp -o race
./race
```

- ASan：越界、UAF、double-free、泄漏
- UBSan：有符号溢出、空指针、非法移位
- TSan：数据竞争
- MSan：未初始化读取（需专门构建）

## fuzz

```cpp
extern "C" int LLVMFuzzerTestOneInput(const uint8_t *data, size_t size) {
    try {
        parse(std::string_view(reinterpret_cast<const char *>(data), size));
    } catch (...) {
    }
    return 0;
}
```

```bash
clang++ -std=c++20 -fsanitize=fuzzer,address,undefined fuzz.cpp parser.cpp -o fuzz
./fuzz corpus -max_total_time=60
```

## benchmark

```cpp
static void BM_Parse(benchmark::State &state) {
    for (auto _ : state) {
        parse(input);
    }
}
BENCHMARK(BM_Parse);
```

用 Google Benchmark 或手写计时；看中位数、p99、分配次数，不只看平均值。

## API/ABI 审查

- 头文件是否暴露了实现细节？
- 是否跨边界传 STL 类型？
- 异常是否穿过 C ABI？
- 移动构造是否 `noexcept`？
- 规则 0/5 是否一致？
- 符号可见性、版本、结构体布局是否稳定？
- 模板是否导致编译爆炸？

## AI 生成的 C++

常见问题：

- 返回局部对象引用/指针
- `shared_ptr` 循环
- 异常路径资源泄漏
- 移动后继续读源对象
- 过度模板/过度抽象
- 使用不存在或过时的标准库 API
- 忽略 ABI/ODR

## 结论

- sanitizer + fuzz + 基准 + 人工审查，缺一不可
- 测试覆盖成功路径，sanitizer 覆盖非法路径
- ABI 变更要有版本和回归
- AI 生成的“现代 C++”尤其要检查生命周期

## 验证

```bash
g++ -std=c++20 -fsanitize=address,undefined -g quality.cpp -o quality
./quality
clang++ -std=c++20 -fsanitize=fuzzer,address,undefined fuzz.cpp parser.cpp -o fuzz
./fuzz -runs=100000
```

至少跑一次 ASan + UBSan + fuzz；把第一个崩溃加入回归。
