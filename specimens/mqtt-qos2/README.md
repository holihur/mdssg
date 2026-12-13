# 翻车标本：弱网下的 MQTT QoS 2

用 Mosquitto + 一个定向丢帧代理复现：

- 订阅者已经收到消息
- 发布者因为 PUBCOMP 丢失而超时
- 如果发布者按业务重试，消息可能重复

运行：

```bash
# 终端 1：broker
mosquitto -p 1883 -v

# 终端 2：丢弃 broker -> client 的 PUBCOMP（type 7）
python3 proxy.py 7 b2c

# 终端 3：订阅
mosquitto_sub -p 1884 -t 'weak/test' -q 2 -C 1 -v

# 终端 4：发布，4 秒后超时
timeout 4 mosquitto_pub -p 1884 -t 'weak/test' -m 'hello-qos2' -q 2 -d
echo "exit=$?"
```

实测：

```text
# 订阅端
weak/test hello-qos2

# 发布端
exit=124

# proxy.py 日志（节选）
c2b type=3 PUBLISH
b2c type=5 PUBREC
c2b type=6 PUBREL
b2c type=3 PUBLISH
b2c type=7 PUBCOMP drop=True
c2b type=5 PUBREC
b2c type=6 PUBREL
c2b type=7 PUBCOMP
```

QoS 2 的“恰好一次”是协议会话内的交付语义，不是业务操作在任意超时/重试下的幂等保证。
