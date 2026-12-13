---
title: 10 项目｜mini shell
date: 2026-12-13
tags: [c, 琥珀书]
description: fork/exec/wait、pipe、dup2、重定向和作业控制：把进程、fd 和信号串起来。
---

> **问题**　`ls | grep c > out.txt` 在 shell 里发生了什么？

## 流程

```text
解析命令
  → fork
  → 子进程 dup2 重定向
  → execvp
  → 父进程 waitpid
```

## pipe

```c
int fds[2];
if (pipe(fds) < 0) { perror("pipe"); return 1; }

pid_t left = fork();
if (left == 0) {
    dup2(fds[1], STDOUT_FILENO);
    close(fds[0]); close(fds[1]);
    execlp("ls", "ls", NULL);
    _exit(127);
}

pid_t right = fork();
if (right == 0) {
    dup2(fds[0], STDIN_FILENO);
    close(fds[0]); close(fds[1]);
    execlp("grep", "grep", "c", NULL);
    _exit(127);
}

close(fds[0]); close(fds[1]);
waitpid(left, NULL, 0);
waitpid(right, NULL, 0);
```

## 细节

- `exec` 失败后必须 `_exit(127)`，不要回到父进程逻辑
- 所有用不到的 pipe fd 都要关闭，否则读端永远等不到 EOF
- `waitpid` 处理 `EINTR`
- 重定向用 `dup2`，顺序影响结果
- 内置命令（`cd`、`export`）必须在父进程执行

## 结论

- fd 是进程级资源，fork 后共享文件偏移
- 管道 EOF 依赖所有写端关闭
- 作业控制涉及进程组和终端控制，不是简单 fork
- shell 的复杂度在错误处理和信号，不在解析

## 验证

```bash
cc -std=c17 -Wall -Wextra shell.c -o shell
./shell
```

实现：`ls | grep c`、`cat < in > out`、`cd`、`exit`。用 `strace -f` 观察 fork/exec/dup2。
