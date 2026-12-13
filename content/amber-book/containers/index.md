---
title: 容器实现与原理
date: 2026-12-13
tags: [container, docker, 琥珀书]
description: 镜像、层、namespace、cgroup、runc、网络、存储和安全：容器到底怎么隔离一个进程，Docker 只是其中一种实现。
---

Docker 不是轻量虚拟机。它是**用 Linux 内核能力隔离进程，再用镜像和运行时把进程包装成可分发单元**。

理解 Docker，先把它拆成四层：

```text
Dockerfile → 镜像（层 + config） → 容器（进程 + namespace/cgroup） → 运行时（runc）
```

## 1. 镜像不是文件系统快照

镜像由 OCI manifest 描述：

```text
manifest
├── config（环境变量、入口、工作目录、层 diff_id）
└── layers（只读 tar 层，按内容寻址）
```

- 每层是只读的
- 容器启动时在层上叠加一个可写层（copy-on-write）
- 镜像层可跨镜像共享
- `docker history` 看层，`docker image inspect` 看 config

```bash
docker image inspect nginx:alpine
docker history nginx:alpine
```

## 2. 容器是受约束的进程

容器不是“启动一个小虚拟机”，而是：

```text
宿主机进程
  + namespaces（看不见别的进程/网络/挂载）
  + cgroups（限制 CPU/内存/IO）
  + capabilities/seccomp/LSM（限制权限）
  + rootfs（镜像层 + 可写层）
```

查看：

```bash
docker run --rm -it alpine sh
# 容器内
ps aux
cat /proc/1/cgroup
cat /proc/self/status | grep Cap
```

宿主机：

```bash
docker inspect <container> | grep -i pid
lsns -p <pid>
cat /proc/<pid>/cgroup
```

## 3. namespace：看见什么

| namespace | 隔离 |
| --- | --- |
| PID | 进程号、父子关系 |
| NET | 网卡、路由、端口 |
| MNT | 挂载点 |
| UTS | hostname/domain |
| IPC | SysV IPC/消息队列 |
| USER | uid/gid 映射 |
| CGROUP | cgroup 视图 |
| TIME | 时钟偏移（较新内核） |

namespace 不是安全边界本身。共享内核意味着内核漏洞可能穿透。

## 4. cgroup：能用多少

cgroup v2 控制：

- CPU 权重/配额
- 内存上限/swap
- IO 带宽
- pids 数量

```bash
docker run --memory=256m --cpus=1 --pids-limit=128 ...
```

cgroup 限制的是资源，不是权限。容器里仍然可能是 root。

## 5. runc、containerd、dockerd

```mermaid
flowchart LR
  A[docker CLI] --> B[dockerd]
  B --> C[containerd]
  C --> D[containerd-shim]
  D --> E[runc]
  E --> F[容器进程]
```

- `dockerd`：API、镜像、网络、卷
- `containerd`：镜像/容器生命周期
- `runc`：按 OCI runtime spec 创建 namespace/cgroup，exec 进程
- shim：让容器进程脱离 containerd 生命周期

`docker` 不是唯一入口；Kubernetes 用 CRI → containerd/CRI-O。

## 6. rootfs 与 overlayfs

Docker 把镜像层挂成 overlay：

```text
lowerdir: 只读镜像层
upperdir: 容器可写层
merged:   容器看到的 /
```

- 读：从上层到下层找
- 写：copy-up 到可写层
- 删除：whiteout
- 容器删除后可写层消失，除非用 volume

```bash
docker run --rm -v data:/data alpine sh
docker volume ls
```

## 7. 网络

默认 bridge：

```text
容器 veth ↔ docker0 bridge ↔ 宿主机路由/NAT
```

- 端口发布：`-p 8080:80` 通过 iptables/nftables DNAT
- 容器间通过 bridge 通信
- `host` 共享宿主网络；`none` 无网络
- overlay 用于多主机（Swarm/K8s CNI）

```bash
docker network inspect bridge
iptables -t nat -L -n -v | grep 8080
```

## 8. Dockerfile 与构建

多阶段构建是默认姿势：

```dockerfile
FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/app ./cmd/app

FROM scratch
COPY --from=build /out/app /app
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
USER 65532:65532
ENTRYPOINT ["/app"]
```

静态站点：

```dockerfile
FROM nginx:alpine
COPY public/ /usr/share/nginx/html/
```

要点：

- 先 COPY 依赖文件，利用缓存
- 多阶段减小镜像
- 非 root 运行
- 固定基础镜像 tag/digest
- 不把密钥写进镜像层
- `.dockerignore` 排除 `.git`、`node_modules`、`public`

## 9. 安全边界

Docker 默认不是强沙箱：

- 共享宿主内核
- 默认 root（容器内）
- 默认 capabilities 仍有一组
- 镜像供应链风险
- 卷可能暴露宿主目录

加固：

```bash
docker run \
  --user 65532:65532 \
  --cap-drop ALL \
  --security-opt no-new-privileges \
  --read-only \
  --tmpfs /tmp \
  --memory 256m --pids-limit 128 \
  ...
```

- 不需要特权就不要 `--privileged`
- 不挂 `docker.sock`
- 限制 seccomp/AppArmor
- 只读根文件系统 + 明确 tmpfs/volume
- 签名/扫描镜像，固定 digest

## 10. 常见误解

- **“容器是虚拟机”**：不是，共享内核
- **“镜像是一个 tar”**：是 manifest + layers + config
- **“容器删除数据就没了”**：volume 还在
- **“端口映射是应用监听”**：是 DNAT/代理，容器内仍监听容器端口
- **“root 在容器里没关系”**：要配合 user namespace/capabilities/只读
- **“Docker 一定安全隔离”**：不是，强隔离用 VM/gVisor/Kata

## 11. 排障

```bash
docker ps -a
docker logs --tail 100 <container>
docker inspect <container>
docker exec -it <container> sh
docker stats
docker network inspect bridge
docker system df
```

容器启动失败：

1. `docker logs`
2. `docker inspect` 的 State/ExitCode
3. 入口命令是否存在/可执行
4. 端口/卷/权限
5. 基础镜像架构（arm64/amd64）

## 结论

Docker 的价值不是“虚拟化”，是**把进程、rootfs、资源限制和分发格式标准化**。

理解 namespace/cgroup/overlay/runc 之后，很多“玄学问题”会变成可检查的边界：进程看得见什么、能用多少资源、文件从哪层来、网络包怎么走、谁有权限。
