---
title: 06 POSIX I/O、fd 与错误处理
date: 2026-12-13
tags: [c, 琥珀书]
description: read/write 不保证一次完成，EINTR 不是失败，fd 是资源不是整数。
---

> **问题**　为什么 `write` 返回的字节数比请求少，程序却“成功”了？

`read`/`write` 可以对管道、socket、终端做部分读写。返回 `-1` 才是错误；返回小于请求值表示只处理了一部分。

```c
ssize_t write_all(int fd, const void *buf, size_t len) {
    const unsigned char *p = buf;
    while (len > 0) {
        ssize_t n = write(fd, p, len);
        if (n < 0) {
            if (errno == EINTR) continue;
            return -1;
        }
        p += n;
        len -= (size_t)n;
    }
    return 0;
}
```

## fd 规则

- fd 是非负整数，`0/1/2` 是 stdin/stdout/stderr
- `open` 失败返回 `-1`，错误在 `errno`
- `close` 后 fd 可被复用；不要继续使用
- `O_CLOEXEC` 防止 fd 泄漏给 `exec`
- 非阻塞 fd 的 `read/write` 可能返回 `EAGAIN`

## EINTR

信号打断系统调用时，`errno == EINTR`。通常重试，而不是当失败。

## 结论

- 所有 I/O 都要处理部分读写
- 检查每个系统调用返回值
- `errno` 只在失败后有效
- fd 是资源，始终配对 `close`

## 验证

```bash
cc -std=c17 -Wall -Wextra io.c -o io
strace -e trace=read,write,openat,close ./io
```

能解释一次 `write` 为什么只写了一部分，才算完成。
