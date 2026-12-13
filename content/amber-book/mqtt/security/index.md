---
title: 07 TLS、认证与 ACL
date: 2026-12-13
tags: [mqtt, iot, 琥珀书]
description: 传输加密、客户端身份和主题权限；不要只依赖网络隔离。
---

> **问题**　broker 在公网，怎么保证设备只能发自己的主题？

```mermaid
flowchart TD
  A[Client] --> B[TLS]
  B --> C{认证}
  C -->|fail| D[拒绝连接]
  C -->|ok| E{ACL}
  E -->|deny| F[拒绝主题]
  E -->|allow| G[发布/订阅]
```

## TLS

```conf
listener 8883
cafile   /etc/mosquitto/ca.crt
certfile /etc/mosquitto/server.crt
keyfile  /etc/mosquitto/server.key
require_certificate true
```

- 客户端验证 broker 证书（防中间人）
- 双向 TLS 用客户端证书认证设备
- MQTT 5 支持 ALPN？通常直接 TLS
- 证书过期/时钟错误会导致连接失败

## 认证

- username/password（简单，需 TLS）
- 客户端证书（设备身份更强）
- JWT/外部认证插件（broker 支持时）
- 不要用 client id 当唯一身份

## ACL

```conf
user device-42
topic readwrite devices/42/#
topic read commands/42/#
```

- 默认拒绝；显式允许
- 通配符权限要小心，`#` 可能越权
- 共享订阅也要受 ACL 限制
- 管理接口单独认证

## 结论

- 公网必须 TLS；内网也不要把明文当默认
- 认证回答“是谁”，ACL 回答“能做什么”
- 设备被攻破时，ACL 是最后一道边界
- 证书/密钥轮换要设计

## 验证

用错误证书、无证书、越权 topic 连接 broker，确认都被拒绝；用 `openssl s_client` 检查 TLS。
