---
title: 全部 373 个系统调用（x86-64）
date: 2026-12-13
tags: [linux, syscall, 琥珀书]
description: Linux x86-64 syscall 全表：编号、名称、短描述、类别和边界。
---
> 本表来自 Linux x86-64 `unistd_64.h`（本机 6.8 头文件），共 **373 个已定义 syscall 编号**。
>
> 这是完整索引，不是 373 篇五列手册。核心调用在 11 章里有详细说明；本页保证**全部编号可查**，并给每个调用类别、短描述、边界和替代方向。
## 类别边界

| 类别 | 不能/注意 | 替代 |
| --- | --- | --- |
| IPC/同步 | 共享内存要自带同步；对象生命周期/权限 | pipe/socketpair、memfd、pthread |
| 事件/多路复用 | 边沿触发读到 EAGAIN；fd 必须非阻塞 | io_uring、libuv/libevent |
| 信号 | 处理函数只能 async-signal-safe；信号会合并 | signalfd、sigwaitinfo、self-pipe |
| 其他/内核 | 参数/错误/版本差异大 | 优先 libc/语言运行时；见 man 2 |
| 内存 | 对齐/越界/生命周期；mmap 不是物理分配 | malloc、语言运行时、io_uring |
| 挂载/命名空间 | 需 CAP_SYS_ADMIN；命名空间影响可见性 | 新 mount API、容器 runtime |
| 文件/描述符 | 部分读写、EINTR、TOCTOU、fd 泄漏 | libc/stdio、openat2、io_uring |
| 文件系统/元数据 | 元数据与内容之间可能变化；跨设备限制 | openat 族、renameat2、高层库 |
| 时间 | REALTIME 会跳变；睡眠不保证精度 | CLOCK_MONOTONIC、timerfd、语言时钟 |
| 网络 | TCP 无消息边界；部分读写；EAGAIN | 语言网络库、io_uring、连接池 |
| 身份/安全 | root/cap 不是完整沙箱；过滤器错误会杀进程 | LSM、容器 runtime、最小权限 |
| 进程/执行 | 多线程 fork 不安全；exec 成功不返回；需 wait 收僵尸 | posix_spawn / pthread / 语言运行时 |

## 全表

| 号 | syscall | 作用（man 短描述） | 类别 |
| ---: | --- | --- | --- |
| 0 | `read` | read from a file descriptor | 文件/描述符 |
| 1 | `write` | write to a file descriptor | 文件/描述符 |
| 2 | `open` | open and possibly create a file | 文件/描述符 |
| 3 | `close` | close a file descriptor | 文件/描述符 |
| 4 | `stat` | get file status | 文件系统/元数据 |
| 5 | `fstat` | get file status | 文件系统/元数据 |
| 6 | `lstat` | get file status | 文件系统/元数据 |
| 7 | `poll` | wait for some event on a file descriptor | 事件/多路复用 |
| 8 | `lseek` | reposition read/write file offset | 文件/描述符 |
| 9 | `mmap` | map or unmap files or devices into memory | 内存 |
| 10 | `mprotect` | set protection on a region of memory | 内存 |
| 11 | `munmap` | map or unmap files or devices into memory | 内存 |
| 12 | `brk` | change data segment size | 内存 |
| 13 | `rt_sigaction` | examine and change a signal action | 信号 |
| 14 | `rt_sigprocmask` | examine and change blocked signals | 信号 |
| 15 | `rt_sigreturn` | return from signal handler and cleanup stack | 信号 |
| 16 | `ioctl` | control device | 文件/描述符 |
| 17 | `pread64` | read from or write to a file descriptor at a given off‐ | 文件/描述符 |
| 18 | `pwrite64` | read from or write to a file descriptor at a given off‐ | 文件/描述符 |
| 19 | `readv` | read or write data | 文件/描述符 |
| 20 | `writev` | read or write data | 文件/描述符 |
| 21 | `access` | check user's permissions for a file | 文件系统/元数据 |
| 22 | `pipe` | create pipe | IPC/同步 |
| 23 | `select` | synchro‐ | 事件/多路复用 |
| 24 | `sched_yield` | yield the processor | 进程/调度 |
| 25 | `mremap` | remap a virtual memory address | 内存 |
| 26 | `msync` | synchronize a file with a memory map | 内存 |
| 27 | `mincore` | determine whether pages are resident in memory | 其他/内核 |
| 28 | `madvise` | give advice about use of memory | 内存 |
| 29 | `shmget` | allocates a System V shared memory segment | IPC/同步 |
| 30 | `shmat` | System V shared memory operations | IPC/同步 |
| 31 | `shmctl` | System V shared memory control | IPC/同步 |
| 32 | `dup` | duplicate a file descriptor | 文件/描述符 |
| 33 | `dup2` | duplicate a file descriptor | 文件/描述符 |
| 34 | `pause` | wait for signal | 信号 |
| 35 | `nanosleep` | high-resolution sleep | 时间 |
| 36 | `getitimer` | get or set value of an interval timer | 时间 |
| 37 | `alarm` | set an alarm clock for delivery of a signal | 时间 |
| 38 | `setitimer` | get or set value of an interval timer | 时间 |
| 39 | `getpid` | get process identification | 进程/执行 |
| 40 | `sendfile` | transfer data between file descriptors | 文件/描述符 |
| 41 | `socket` | create an endpoint for communication | 网络 |
| 42 | `connect` | initiate a connection on a socket | 网络 |
| 43 | `accept` | accept a connection on a socket | 网络 |
| 44 | `sendto` | send a message on a socket | 网络 |
| 45 | `recvfrom` | receive a message from a socket | 网络 |
| 46 | `sendmsg` | send a message on a socket | 网络 |
| 47 | `recvmsg` | receive a message from a socket | 网络 |
| 48 | `shutdown` | shut down part of a full-duplex connection | 网络 |
| 49 | `bind` | bind a name to a socket | 网络 |
| 50 | `listen` | listen for connections on a socket | 网络 |
| 51 | `getsockname` | get socket name | 网络 |
| 52 | `getpeername` | get name of connected peer socket | 网络 |
| 53 | `socketpair` | create a pair of connected sockets | 网络 |
| 54 | `setsockopt` | get and set options on sockets | 网络 |
| 55 | `getsockopt` | get and set options on sockets | 网络 |
| 56 | `clone` | create a child process | 进程/执行 |
| 57 | `fork` | create a child process | 进程/执行 |
| 58 | `vfork` | create a child process and block parent | 进程/执行 |
| 59 | `execve` | execute program | 进程/执行 |
| 60 | `exit` | terminate the calling process | 进程/执行 |
| 61 | `wait4` | wait for process to change state, BSD style | 进程/执行 |
| 62 | `kill` | send signal to a process | 信号 |
| 63 | `uname` | get name and information about current kernel | 身份/安全 |
| 64 | `semget` | get a System V semaphore set identifier | IPC/同步 |
| 65 | `semop` | System V semaphore operations | IPC/同步 |
| 66 | `semctl` | System V semaphore control operations | IPC/同步 |
| 67 | `shmdt` | System V shared memory operations | IPC/同步 |
| 68 | `msgget` | get a System V message queue identifier | IPC/同步 |
| 69 | `msgsnd` | System V message queue operations | IPC/同步 |
| 70 | `msgrcv` | System V message queue operations | IPC/同步 |
| 71 | `msgctl` | System V message control operations | IPC/同步 |
| 72 | `fcntl` | manipulate file descriptor | 文件/描述符 |
| 73 | `flock` | apply or remove an advisory lock on an open file | 其他/内核 |
| 74 | `fsync` | synchronize a file's in-core state with storage de‐ | 文件/描述符 |
| 75 | `fdatasync` | synchronize a file's in-core state with storage de‐ | 文件/描述符 |
| 76 | `truncate` | truncate a file to a specified length | 文件/描述符 |
| 77 | `ftruncate` | truncate a file to a specified length | 文件/描述符 |
| 78 | `getdents` | get directory entries | 文件系统/元数据 |
| 79 | `getcwd` | get current working directory | 文件系统/元数据 |
| 80 | `chdir` | change working directory | 文件系统/元数据 |
| 81 | `fchdir` | change working directory | 文件系统/元数据 |
| 82 | `rename` | change the name or location of a file | 文件系统/元数据 |
| 83 | `mkdir` | create a directory | 文件系统/元数据 |
| 84 | `rmdir` | delete a directory | 文件系统/元数据 |
| 85 | `creat` | open and possibly create a file | 其他/内核 |
| 86 | `link` | make a new name for a file | 文件系统/元数据 |
| 87 | `unlink` | delete a name and possibly the file it refers to | 文件系统/元数据 |
| 88 | `symlink` | make a new name for a file | 文件系统/元数据 |
| 89 | `readlink` | read value of a symbolic link | 文件系统/元数据 |
| 90 | `chmod` | change permissions of a file | 其他/内核 |
| 91 | `fchmod` | change permissions of a file | 其他/内核 |
| 92 | `chown` | change ownership of a file | 其他/内核 |
| 93 | `fchown` | change ownership of a file | 其他/内核 |
| 94 | `lchown` | change ownership of a file | 其他/内核 |
| 95 | `umask` | set file mode creation mask | 其他/内核 |
| 96 | `gettimeofday` | get / set time | 时间 |
| 97 | `getrlimit` | get/set resource limits | 身份/安全 |
| 98 | `getrusage` | get resource usage | 身份/安全 |
| 99 | `sysinfo` | return system information | 身份/安全 |
| 100 | `times` | get process times | 其他/内核 |
| 101 | `ptrace` | process trace | 其他/内核 |
| 102 | `getuid` | get user identity | 身份/安全 |
| 103 | `syslog` | read and/or clear kernel message ring buffer; set | 其他/内核 |
| 104 | `getgid` | get group identity | 身份/安全 |
| 105 | `setuid` | set user identity | 身份/安全 |
| 106 | `setgid` | set group identity | 身份/安全 |
| 107 | `geteuid` | get user identity | 身份/安全 |
| 108 | `getegid` | get group identity | 身份/安全 |
| 109 | `setpgid` | set/get process group | 进程/执行 |
| 110 | `getppid` | get process identification | 进程/执行 |
| 111 | `getpgrp` | set/get process group | 其他/内核 |
| 112 | `setsid` | creates a session and sets the process group ID | 进程/执行 |
| 113 | `setreuid` | set real and/or effective user or group ID | 身份/安全 |
| 114 | `setregid` | set real and/or effective user or group ID | 身份/安全 |
| 115 | `getgroups` | get/set list of supplementary group IDs | 其他/内核 |
| 116 | `setgroups` | get/set list of supplementary group IDs | 其他/内核 |
| 117 | `setresuid` | set real, effective, and saved user or group ID | 身份/安全 |
| 118 | `getresuid` | get real, effective, and saved user/group IDs | 身份/安全 |
| 119 | `setresgid` | set real, effective, and saved user or group ID | 身份/安全 |
| 120 | `getresgid` | get real, effective, and saved user/group IDs | 身份/安全 |
| 121 | `getpgid` | set/get process group | 进程/执行 |
| 122 | `setfsuid` | set user identity used for filesystem checks | 身份/安全 |
| 123 | `setfsgid` | set group identity used for filesystem checks | 身份/安全 |
| 124 | `getsid` | get session ID | 进程/执行 |
| 125 | `capget` | set/get capabilities of thread(s) | 身份/安全 |
| 126 | `capset` | set/get capabilities of thread(s) | 身份/安全 |
| 127 | `rt_sigpending` | examine pending signals | 信号 |
| 128 | `rt_sigtimedwait` | synchronously wait for | 信号 |
| 129 | `rt_sigqueueinfo` | queue a signal and data | 信号 |
| 130 | `rt_sigsuspend` | wait for a signal | 信号 |
| 131 | `sigaltstack` | set and/or get signal stack context | 信号 |
| 132 | `utime` | change file last access and modification times | 文件系统/元数据 |
| 133 | `mknod` | create a special or ordinary file | 文件系统/元数据 |
| 134 | `uselib` | load shared library | 其他/内核 |
| 135 | `personality` | set the process execution domain | 其他/内核 |
| 136 | `ustat` | get filesystem statistics | 其他/内核 |
| 137 | `statfs` | get filesystem statistics | 挂载/命名空间 |
| 138 | `fstatfs` | get filesystem statistics | 挂载/命名空间 |
| 139 | `sysfs` | get filesystem type information | 其他/内核 |
| 140 | `getpriority` | get/set program scheduling priority | 其他/内核 |
| 141 | `setpriority` | get/set program scheduling priority | 其他/内核 |
| 142 | `sched_setparam` | set and get scheduling parameters | 进程/调度 |
| 143 | `sched_getparam` | set and get scheduling parameters | 进程/调度 |
| 144 | `sched_setscheduler` | set and get scheduling pol‐ | 进程/调度 |
| 145 | `sched_getscheduler` | set and get scheduling pol‐ | 进程/调度 |
| 146 | `sched_get_priority_max` | get static priority | 进程/调度 |
| 147 | `sched_get_priority_min` | get static priority | 进程/调度 |
| 148 | `sched_rr_get_interval` | get the SCHED_RR interval for the named process | 进程/调度 |
| 149 | `mlock` | lock and unlock memory | 内存 |
| 150 | `munlock` | lock and unlock memory | 内存 |
| 151 | `mlockall` | lock and unlock memory | 内存 |
| 152 | `munlockall` | lock and unlock memory | 内存 |
| 153 | `vhangup` | virtually hangup the current terminal | 其他/内核 |
| 154 | `modify_ldt` | get or set a per-process LDT entry | 其他/内核 |
| 155 | `pivot_root` | change the root mount | 挂载/命名空间 |
| 156 | `_sysctl` | read/write system parameters | 其他/内核 |
| 157 | `prctl` | operations on a process or thread | 进程/执行 |
| 158 | `arch_prctl` | set architecture-specific thread state | 其他/内核 |
| 159 | `adjtimex` | tune kernel clock | 时间 |
| 160 | `setrlimit` | get/set resource limits | 身份/安全 |
| 161 | `chroot` | change root directory | 文件系统/元数据 |
| 162 | `sync` | commit filesystem caches to disk | 文件/描述符 |
| 163 | `acct` | switch process accounting on or off | 身份/安全 |
| 164 | `settimeofday` | get / set time | 时间 |
| 165 | `mount` | mount filesystem | 挂载/命名空间 |
| 166 | `umount2` | unmount filesystem | 挂载/命名空间 |
| 167 | `swapon` | start/stop swapping to file/device | 其他/内核 |
| 168 | `swapoff` | start/stop swapping to file/device | 其他/内核 |
| 169 | `reboot` | reboot or enable/disable Ctrl-Alt-Del | 其他/内核 |
| 170 | `sethostname` | get/set hostname | 其他/内核 |
| 171 | `setdomainname` | get/set NIS domain name | 其他/内核 |
| 172 | `iopl` | change I/O privilege level | 其他/内核 |
| 173 | `ioperm` | set port input/output permissions | 其他/内核 |
| 174 | `create_module` | create a loadable module entry | 其他/内核 |
| 175 | `init_module` | load a kernel module | 其他/内核 |
| 176 | `delete_module` | unload a kernel module | 其他/内核 |
| 177 | `get_kernel_syms` | retrieve exported kernel and module symbols | 其他/内核 |
| 178 | `query_module` | query the kernel for various bits pertaining to modules | 其他/内核 |
| 179 | `quotactl` | manipulate disk quotas | 身份/安全 |
| 180 | `nfsservctl` | syscall interface to kernel nfs daemon | 其他/内核 |
| 181 | `getpmsg` | afs_syscall, break, fattach, fdetach, ftime, getmsg, getpmsg, gtty, | 其他/内核 |
| 182 | `putpmsg` | afs_syscall, break, fattach, fdetach, ftime, getmsg, getpmsg, gtty, | 其他/内核 |
| 183 | `afs_syscall` | afs_syscall, break, fattach, fdetach, ftime, getmsg, getpmsg, gtty, | 其他/内核 |
| 184 | `tuxcall` | afs_syscall, break, fattach, fdetach, ftime, getmsg, getpmsg, gtty, | 其他/内核 |
| 185 | `security` | afs_syscall, break, fattach, fdetach, ftime, getmsg, getpmsg, gtty, | 其他/内核 |
| 186 | `gettid` | get thread identification | 进程/执行 |
| 187 | `readahead` | initiate file readahead into page cache | 其他/内核 |
| 188 | `setxattr` | set an extended attribute value | 其他/内核 |
| 189 | `lsetxattr` | set an extended attribute value | 其他/内核 |
| 190 | `fsetxattr` | set an extended attribute value | 文件系统 |
| 191 | `getxattr` | retrieve an extended attribute value | 其他/内核 |
| 192 | `lgetxattr` | retrieve an extended attribute value | 其他/内核 |
| 193 | `fgetxattr` | retrieve an extended attribute value | 其他/内核 |
| 194 | `listxattr` | list extended attribute names | 其他/内核 |
| 195 | `llistxattr` | list extended attribute names | 其他/内核 |
| 196 | `flistxattr` | list extended attribute names | 其他/内核 |
| 197 | `removexattr` | remove an extended attribute | 其他/内核 |
| 198 | `lremovexattr` | remove an extended attribute | 其他/内核 |
| 199 | `fremovexattr` | remove an extended attribute | 其他/内核 |
| 200 | `tkill` | send a signal to a thread | 信号 |
| 201 | `time` | get time in seconds | 时间 |
| 202 | `futex` | fast user-space locking | IPC/同步 |
| 203 | `sched_setaffinity` | set and get a thread's CPU | 进程/调度 |
| 204 | `sched_getaffinity` | set and get a thread's CPU | 进程/调度 |
| 205 | `set_thread_area` | manipulate thread-local storage in‐ | 其他/内核 |
| 206 | `io_setup` | create an asynchronous I/O context | I/O |
| 207 | `io_destroy` | destroy an asynchronous I/O context | I/O |
| 208 | `io_getevents` | read asynchronous I/O events from the completion queue | I/O |
| 209 | `io_submit` | submit asynchronous I/O blocks for processing | I/O |
| 210 | `io_cancel` | cancel an outstanding asynchronous I/O operation | I/O |
| 211 | `get_thread_area` | manipulate thread-local storage in‐ | 其他/内核 |
| 212 | `lookup_dcookie` | return a directory entry's path | 文件系统/元数据 |
| 213 | `epoll_create` | open an epoll file descriptor | 事件/多路复用 |
| 214 | `epoll_ctl_old` | 见 man 2 epoll_ctl_old | 事件 |
| 215 | `epoll_wait_old` | 见 man 2 epoll_wait_old | 事件 |
| 216 | `remap_file_pages` | create a nonlinear file mapping | 内存 |
| 217 | `getdents64` | get directory entries | 文件系统/元数据 |
| 218 | `set_tid_address` | set pointer to thread ID | 其他/内核 |
| 219 | `restart_syscall` | restart a system call after interruption by a stop | 其他/内核 |
| 220 | `semtimedop` | System V semaphore operations | IPC/同步 |
| 221 | `fadvise64` | predeclare an access pattern for file data | 其他/内核 |
| 222 | `timer_create` | create a POSIX per-process timer | 时间 |
| 223 | `timer_settime` | arm/disarm and fetch state of POSIX per- | 时间 |
| 224 | `timer_gettime` | arm/disarm and fetch state of POSIX per- | 时间 |
| 225 | `timer_getoverrun` | get overrun count for a POSIX per-process timer | 时间 |
| 226 | `timer_delete` | delete a POSIX per-process timer | 时间 |
| 227 | `clock_settime` | clock and time functions | 时间 |
| 228 | `clock_gettime` | clock and time functions | 时间 |
| 229 | `clock_getres` | clock and time functions | 时间 |
| 230 | `clock_nanosleep` | high-resolution sleep with specifiable clock | 时间 |
| 231 | `exit_group` | exit all threads in a process | 进程/执行 |
| 232 | `epoll_wait` | wait for an I/O event on an | 事件/多路复用 |
| 233 | `epoll_ctl` | control interface for an epoll file descriptor | 事件/多路复用 |
| 234 | `tgkill` | send a signal to a thread | 信号 |
| 235 | `utimes` | change file last access and modification times | 文件系统/元数据 |
| 236 | `vserver` | afs_syscall, break, fattach, fdetach, ftime, getmsg, getpmsg, gtty, | 其他/内核 |
| 237 | `mbind` | set memory policy for a memory range | 其他/内核 |
| 238 | `set_mempolicy` | set default NUMA memory policy for a thread and its | 其他/内核 |
| 239 | `get_mempolicy` | retrieve NUMA memory policy for a thread | 其他/内核 |
| 240 | `mq_open` | open a message queue | IPC/同步 |
| 241 | `mq_unlink` | remove a message queue | IPC/同步 |
| 242 | `mq_timedsend` | send a message to a message queue | IPC/同步 |
| 243 | `mq_timedreceive` | receive a message from a message queue | IPC/同步 |
| 244 | `mq_notify` | register for notification when a message is available | IPC/同步 |
| 245 | `mq_getsetattr` | get/set message queue attributes | IPC/同步 |
| 246 | `kexec_load` | load a new kernel for later execution | 其他/内核 |
| 247 | `waitid` | wait for process to change state | 进程/执行 |
| 248 | `add_key` | add a key to the kernel's key management facility | 身份/安全 |
| 249 | `request_key` | request a key from the kernel's key management facility | 身份/安全 |
| 250 | `keyctl` | manipulate the kernel's key management facility | 身份/安全 |
| 251 | `ioprio_set` | get/set I/O scheduling class and priority | 其他/内核 |
| 252 | `ioprio_get` | get/set I/O scheduling class and priority | 其他/内核 |
| 253 | `inotify_init` | initialize an inotify instance | 文件系统/元数据 |
| 254 | `inotify_add_watch` | add a watch to an initialized inotify instance | 文件系统/元数据 |
| 255 | `inotify_rm_watch` | remove an existing watch from an inotify instance | 文件系统/元数据 |
| 256 | `migrate_pages` | move all pages in a process to another set of nodes | 其他/内核 |
| 257 | `openat` | open and possibly create a file | 文件/描述符 |
| 258 | `mkdirat` | create a directory | 文件系统/元数据 |
| 259 | `mknodat` | create a special or ordinary file | 文件系统/元数据 |
| 260 | `fchownat` | change ownership of a file | 其他/内核 |
| 261 | `futimesat` | change timestamps of a file relative to a directory file | 文件系统/元数据 |
| 262 | `newfstatat` | get file status | 文件系统/元数据 |
| 263 | `unlinkat` | delete a name and possibly the file it refers to | 文件系统/元数据 |
| 264 | `renameat` | change the name or location of a file | 文件系统/元数据 |
| 265 | `linkat` | make a new name for a file | 文件系统/元数据 |
| 266 | `symlinkat` | make a new name for a file | 文件系统/元数据 |
| 267 | `readlinkat` | read value of a symbolic link | 文件系统/元数据 |
| 268 | `fchmodat` | change permissions of a file | 其他/内核 |
| 269 | `faccessat` | check user's permissions for a file | 文件系统/元数据 |
| 270 | `pselect6` | synchro‐ | 事件/多路复用 |
| 271 | `ppoll` | wait for some event on a file descriptor | 事件/多路复用 |
| 272 | `unshare` | disassociate parts of the process execution context | 进程/执行 |
| 273 | `set_robust_list` | get/set list of robust futexes | 其他/内核 |
| 274 | `get_robust_list` | get/set list of robust futexes | 其他/内核 |
| 275 | `splice` | splice data to/from a pipe | 文件/描述符 |
| 276 | `tee` | duplicating pipe content | 文件/描述符 |
| 277 | `sync_file_range` | sync a file segment with disk | 其他/内核 |
| 278 | `vmsplice` | splice user pages to/from a pipe | 文件/描述符 |
| 279 | `move_pages` | move individual pages of a process to another node | 其他/内核 |
| 280 | `utimensat` | change file timestamps with nanosecond precision | 文件系统/元数据 |
| 281 | `epoll_pwait` | wait for an I/O event on an | 事件/多路复用 |
| 282 | `signalfd` | create a file descriptor for accepting signals | 事件/多路复用 |
| 283 | `timerfd_create` | timers that notify | 事件/多路复用 |
| 284 | `eventfd` | create a file descriptor for event notification | 事件/多路复用 |
| 285 | `fallocate` | manipulate file space | 文件/描述符 |
| 286 | `timerfd_settime` | timers that notify | 事件/多路复用 |
| 287 | `timerfd_gettime` | timers that notify | 事件/多路复用 |
| 288 | `accept4` | accept a connection on a socket | 网络 |
| 289 | `signalfd4` | create a file descriptor for accepting signals | 事件/多路复用 |
| 290 | `eventfd2` | create a file descriptor for event notification | 事件/多路复用 |
| 291 | `epoll_create1` | open an epoll file descriptor | 事件/多路复用 |
| 292 | `dup3` | duplicate a file descriptor | 文件/描述符 |
| 293 | `pipe2` | create pipe | IPC/同步 |
| 294 | `inotify_init1` | initialize an inotify instance | 文件系统/元数据 |
| 295 | `preadv` | read or write data | 文件/描述符 |
| 296 | `pwritev` | read or write data | 文件/描述符 |
| 297 | `rt_tgsigqueueinfo` | queue a signal and data | 其他/内核 |
| 298 | `perf_event_open` | set up performance monitoring | 身份/安全 |
| 299 | `recvmmsg` | receive multiple messages on a socket | 网络 |
| 300 | `fanotify_init` | create and initialize fanotify group | 文件系统/元数据 |
| 301 | `fanotify_mark` | add, remove, or modify an fanotify mark on a filesystem | 文件系统/元数据 |
| 302 | `prlimit64` | get/set resource limits | 身份/安全 |
| 303 | `name_to_handle_at` | obtain handle for a pathname and | 其他/内核 |
| 304 | `open_by_handle_at` | obtain handle for a pathname and | 其他/内核 |
| 305 | `clock_adjtime` | tune kernel clock | 时间 |
| 306 | `syncfs` | commit filesystem caches to disk | 文件/描述符 |
| 307 | `sendmmsg` | send multiple messages on a socket | 网络 |
| 308 | `setns` | reassociate thread with a namespace | 进程/执行 |
| 309 | `getcpu` | determine CPU and NUMA node on which the calling thread is | 其他/内核 |
| 310 | `process_vm_readv` | transfer data between process ad‐ | 内存/进程 |
| 311 | `process_vm_writev` | transfer data between process ad‐ | 内存/进程 |
| 312 | `kcmp` | compare two processes to determine if they share a kernel re‐ | 其他/内核 |
| 313 | `finit_module` | load a kernel module | 其他/内核 |
| 314 | `sched_setattr` | set and get scheduling policy and at‐ | 进程/调度 |
| 315 | `sched_getattr` | set and get scheduling policy and at‐ | 进程/调度 |
| 316 | `renameat2` | change the name or location of a file | 文件系统/元数据 |
| 317 | `seccomp` | operate on Secure Computing state of the process | 身份/安全 |
| 318 | `getrandom` | obtain a series of random bytes | 身份/安全 |
| 319 | `memfd_create` | create an anonymous file | 内存 |
| 320 | `kexec_file_load` | load a new kernel for later execution | 其他/内核 |
| 321 | `bpf` | perform a command on an extended BPF map or program | 身份/安全 |
| 322 | `execveat` | execute program relative to a directory file descriptor | 进程/执行 |
| 323 | `userfaultfd` | create a file descriptor for handling page faults in user | 其他/内核 |
| 324 | `membarrier` | issue memory barriers on a set of threads | 内存 |
| 325 | `mlock2` | lock and unlock memory | 其他/内核 |
| 326 | `copy_file_range` | Copy a range of data from one file to another | 文件/描述符 |
| 327 | `preadv2` | read or write data | 文件/描述符 |
| 328 | `pwritev2` | read or write data | 文件/描述符 |
| 329 | `pkey_mprotect` | set protection on a region of memory | 内存 |
| 330 | `pkey_alloc` | allocate or free a protection key | 内存 |
| 331 | `pkey_free` | allocate or free a protection key | 内存 |
| 332 | `statx` | get file status (extended) | 文件系统/元数据 |
| 333 | `io_pgetevents` | 见 man 2 io_pgetevents | I/O |
| 334 | `rseq` | 见 man 2 rseq | 其他/内核 |
| 424 | `pidfd_send_signal` | send a signal to a process specified by a file de‐ | 进程/句柄 |
| 425 | `io_uring_setup` | 见 man 2 io_uring_setup | io_uring |
| 426 | `io_uring_enter` | 见 man 2 io_uring_enter | io_uring |
| 427 | `io_uring_register` | 见 man 2 io_uring_register | io_uring |
| 428 | `open_tree` | 见 man 2 open_tree | 挂载/命名空间 |
| 429 | `move_mount` | 见 man 2 move_mount | 挂载/命名空间 |
| 430 | `fsopen` | 见 man 2 fsopen | 挂载/命名空间 |
| 431 | `fsconfig` | 见 man 2 fsconfig | 挂载/命名空间 |
| 432 | `fsmount` | 见 man 2 fsmount | 挂载/命名空间 |
| 433 | `fspick` | 见 man 2 fspick | 挂载/命名空间 |
| 434 | `pidfd_open` | obtain a file descriptor that refers to a process | 进程/句柄 |
| 435 | `clone3` | create a child process | 进程/执行 |
| 436 | `close_range` | close all file descriptors in a given range | 文件/描述符 |
| 437 | `openat2` | open and possibly create a file (extended) | 文件/描述符 |
| 438 | `pidfd_getfd` | obtain a duplicate of another process's file descriptor | 进程/句柄 |
| 439 | `faccessat2` | check user's permissions for a file | 文件系统/元数据 |
| 440 | `process_madvise` | give advice about use of memory to a process | 内存 |
| 441 | `epoll_pwait2` | wait for an I/O event on an | 事件/多路复用 |
| 442 | `mount_setattr` | change properties of a mount or mount tree | 挂载/命名空间 |
| 443 | `quotactl_fd` | 见 man 2 quotactl_fd | 其他/内核 |
| 444 | `landlock_create_ruleset` | create a new Landlock ruleset | 其他/内核 |
| 445 | `landlock_add_rule` | add a new Landlock rule to a ruleset | 其他/内核 |
| 446 | `landlock_restrict_self` | enforce a Landlock ruleset | 其他/内核 |
| 447 | `memfd_secret` | create an anonymous RAM-based file to access secret mem‐ | 内存 |
| 448 | `process_mrelease` | 见 man 2 process_mrelease | 内存 |
| 449 | `futex_waitv` | 见 man 2 futex_waitv | IPC/同步 |
| 450 | `set_mempolicy_home_node` | 见 man 2 set_mempolicy_home_node | 其他/内核 |
| 451 | `cachestat` | 见 man 2 cachestat | 其他/内核 |
| 452 | `fchmodat2` | 见 man 2 fchmodat2 | 其他/内核 |
| 453 | `map_shadow_stack` | 见 man 2 map_shadow_stack | 内存 |
| 454 | `futex_wake` | 见 man 2 futex_wake | IPC/同步 |
| 455 | `futex_wait` | 见 man 2 futex_wait | IPC/同步 |
| 456 | `futex_requeue` | 见 man 2 futex_requeue | IPC/同步 |
| 457 | `statmount` | 见 man 2 statmount | 挂载/命名空间 |
| 458 | `listmount` | 见 man 2 listmount | 挂载/命名空间 |
| 459 | `lsm_get_self_attr` | 见 man 2 lsm_get_self_attr | 其他/内核 |
| 460 | `lsm_set_self_attr` | 见 man 2 lsm_set_self_attr | 其他/内核 |
| 461 | `lsm_list_modules` | 见 man 2 lsm_list_modules | 其他/内核 |

## 说明

- 表中编号是 x86-64 ABI；x86-32、x32、ARM64 的编号不同。
- `man 2 <name>` 是最终语义来源；本表只做导航。
- 共享页面的 syscall 可能共享短描述（如 `open/openat/creat`）。
- 新内核新增的调用在旧头文件中不存在；本表随头文件版本变化。
