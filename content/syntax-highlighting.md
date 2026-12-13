---
title: 代码高亮示例
date: 2026-12-05
tags: [highlight, guide]
description: Mdssg 内置的零依赖语法高亮器，覆盖 Go、Rust、JavaScript、Python、JSON、YAML、Bash、Dockerfile、SQL、HTML/CSS、WAT、WIT、Diff 等常用语言。
draft: false
---

# 代码高亮示例

围栏代码块的语言标记会自动触发高亮，配色跟随明暗主题。

## Go

```go
package main

import "fmt"

func main() {
    msg := "hello, mdssg"
    fmt.Println(msg) // 行尾注释
}
```

## JavaScript / TypeScript

```js
const sum = (a, b) => a + b;
console.log(sum(1, 2)); // 3
```

## Python

```python
def greet(name):
    # 说你好
    print(f"Hello, {name}!")

greet("mdssg")
```

## JSON 与 YAML

```json
{
  "title": "mdssg",
  "tags": ["go", "markdown"],
  "draft": false
}
```

```yaml
site:
  title: mdssg
  build:
    drafts: false
  tags:
    - go
    - markdown
```

## Bash

```bash
#!/usr/bin/env bash
set -euo pipefail

for f in content/*.md; do
  echo "building $f"
done
```

## SQL

```sql
SELECT title, date
FROM posts
WHERE draft = false
ORDER BY date DESC
LIMIT 10;
```

## HTML 与 CSS

```html
<article class="post">
  <h1>Hello, mdssg</h1>
</article>
```

```css
.post h1 {
  color: #0b6bcb;
  margin: 1rem 0;
}
```

## Dockerfile

```dockerfile
# syntax=docker/dockerfile:1
FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/app ./cmd/app

FROM scratch
COPY --from=build /out/app /app
USER 65532:65532
ENTRYPOINT ["/app"]
```

## WebAssembly Text（WAT）

```wat
(module
  (import "env" "log" (func $log (param i32)))
  (func $add (param $a i32) (param $b i32) (result i32)
    local.get $a
    local.get $b
    i32.add)
  (export "add" (func $add))
)
```

## WebAssembly Interface Types（WIT）

```wit
package example:adder;

interface math {
  type point = record { x: u32, y: u32 }
  add: func(a: u32, b: u32) -> u32;
}

world adder {
  import wasi:clocks/wall-clock@0.2.0;
  export math;
}
```

## Diff

```diff
- old line
+ new line
```
