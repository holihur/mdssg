---
title: 13 fuzz、sanitizer、CI
date: 2026-12-13
tags: [c, 琥珀书]
description: 用 libFuzzer 找崩溃，用 ASan/UBSan 定位，把最小复现放进 CI。
---

> **问题**　解析器只测了几个正常输入，怎么知道它不会在畸形输入上崩？

## libFuzzer

```c
/* fuzz_parse.c */
#include <stddef.h>
#include <stdint.h>
#include "parser.h"

int LLVMFuzzerTestOneInput(const uint8_t *data, size_t size) {
    parse(data, size);
    return 0;
}
```

```bash
clang -g -O1 -fsanitize=fuzzer,address,undefined fuzz_parse.c parser.c -o fuzz_parse
mkdir -p corpus
./fuzz_parse corpus -max_total_time=60
```

- 语料放 `corpus/`，崩溃输入会写到 `crash-*`
- 每次修复后把最小输入加入回归语料
- `-max_len` 限制输入大小，防止内存打爆
- fuzz 目标不能依赖网络/文件系统/时间

## sanitizer

```bash
cc -g -O1 -fsanitize=address,undefined parser.c test.c -o test
```

- ASan：越界、UAF、double-free
- UBSan：有符号溢出、非法移位、空指针
- 两者可以一起开

## CI

```yaml
- run: cc -std=c17 -Wall -Wextra -Werror -fsanitize=address,undefined -c parser.c
- run: cc -std=c17 -fsanitize=address,undefined test.c parser.c -o test && ./test
- run: clang -fsanitize=fuzzer,address,undefined fuzz_parse.c parser.c -o fuzz && ./fuzz -runs=10000
```

CI 里 fuzz 时间可以短，但必须跑；崩溃要阻断合并。

## 结论

- fuzz 找“未知输入导致的崩溃”
- sanitizer 找“已知代码里的非法行为”
- 最小复现比一次长跑更有价值
- 把 fuzz 语料纳入版本控制

## 验证

```bash
clang -fsanitize=fuzzer,address,undefined fuzz_parse.c parser.c -o fuzz
./fuzz -runs=100000
```

至少让 fuzz 跑过一次；把第一个崩溃修掉并加入语料。
