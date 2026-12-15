---
title: 电子电路：从入门到画板到产品
date: 2026-12-14
tags: [电子, 硬件, PCB, 琥珀书]
description: 写给不懂硬件的软件工程师和初学者：从电压电流、元器件和焊接开始，一步步走到原理图、PCB、调试、量产和产品化。
---

> **这套内容的产出**：你不只会“照着开发板接线”，而是能读懂原理图、算清电源和电平、画出可制造的 PCB、上电调试，并把一个电子小产品从想法推进到小批量。

很多人学硬件卡在三个断层：

1. **看不懂**：电阻、电容、三极管、MOS 管、LDO、DC-DC 到底是什么关系。
2. **画不出**：会抄开发板，但自己画原理图就漏电源、漏复位、漏保护，PCB 一打样就错。
3. **做不成**：板子能亮，但装不进外壳、过不了测试、买不到料、无法小批量。

这套书按“能看懂 → 能画板 → 能调试 → 能做产品”分卷。

```mermaid
flowchart LR
  A["入门<br/>电路与工具"] --> B["画板<br/>原理图与 PCB"]
  B --> C["调试<br/>上电与测量"]
  C --> D["产品<br/>结构/认证/量产"]
```

## 卷目结构

### 第一卷：入门（看懂电路）

从电与安全开始，建立电压、电流、电阻、功率的直觉；然后认识电容、电感、二极管、三极管、MOS、电源、数字电平和单片机；最后学会读原理图、识别元器件、焊接与面包板实验。

| 章节 | 主题 | 完成后你带走 |
| --- | --- | --- |
| [01 电、安全与工具](/posts/amber-book/electronics/basics/safety-tools/) | 电压/电流/接地、低压安全、工具清单 | 敢安全地碰低压电路 |
| [02 电压、电流、电阻与欧姆定律](/posts/amber-book/electronics/basics/ohm-law/) | 欧姆定律、功率、串并联、分压 | 能算限流电阻和分压 |
| [03 电容、电感与去耦](/posts/amber-book/electronics/basics/capacitor-inductor/) | 储能、RC/RL、滤波、去耦电容 | 看懂电源旁的 0.1 µF/10 µF |
| [04 二极管、三极管与 MOSFET](/posts/amber-book/electronics/basics/diode-transistor-mos/) | 单向导电、开关、放大、MOS 驱动 | 能设计 LED/继电器/负载开关 |
| [05 电源：LDO、DC-DC 与电池](/posts/amber-book/electronics/basics/power/) | 线性/开关电源、效率、电池保护 | 能选电源方案并算发热 |
| [06 数字逻辑、电平与单片机](/posts/amber-book/electronics/basics/digital-mcu/) | 高低电平、GPIO、ADC/PWM、通信接口 | 能和固件同事对齐电气参数 |
| [07 读原理图与识别元器件](/posts/amber-book/electronics/basics/schematic-components/) | 符号、网络标号、封装、参数 | 能独立看懂一块开发板原理图 |
| [08 面包板、洞洞板与焊接](/posts/amber-book/electronics/basics/breadboard-soldering/) | 接线、焊接、短路检查、拆焊 | 能搭出第一个可靠的小电路 |

### 第二卷：画板（从原理图到 PCB）

从 EDA 工程开始，学符号与封装、MCU 最小系统、电源树、接口保护、布局布线、地平面、DRC/DFM，最终生成 Gerber 打样。

| 章节 | 主题 | 完成后你带走 |
| --- | --- | --- |
| [01 EDA 与原理图工程](/posts/amber-book/electronics/design/eda-schematic/) | KiCad/EDA 流程、层次图、网络标号、版本 | 能建一个规范原理图工程 |
| [02 元件封装与选型](/posts/amber-book/electronics/design/package-selection/) | 封装/焊盘、耐压/电流/温度、生命周期 | 能避开“买不到/焊不上” |
| [03 MCU 最小系统](/posts/amber-book/electronics/design/mcu-minimal/) | 供电去耦、复位、时钟、BOOT、调试口 | 能画出最小可用 MCU 板 |
| [04 电源树与保护电路](/posts/amber-book/electronics/design/power-tree-protection/) | 电源树、LDO/DC-DC 布局、TVS/保险丝/反接 | 能设计可靠供电入口 |
| [05 接口、通信与电平转换](/posts/amber-book/electronics/design/interfaces-levels/) | UART/I2C/SPI/USB、3.3/5 V、隔离 | 能连接不同电压的模块 |
| [06 PCB 布局布线基础](/posts/amber-book/electronics/design/pcb-layout/) | 层叠、分区、环路、线宽/过孔、去耦摆放 | 能完成第一块 2/4 层板布局 |
| [07 地、电源完整性与信号完整性](/posts/amber-book/electronics/design/ground-si/) | 地平面、回流路径、差分、时钟/高速线 | 能避免常见“能亮但不稳” |
| [08 DRC/DFM、Gerber 与打样](/posts/amber-book/electronics/design/drc-dfm-gerber/) | 设计规则、丝印、拼板、制板参数、BOM | 能安全下单并验收打样 |

### 第三卷：调试（让板子稳定工作）

从首次上电前的检查开始，用万用表、示波器、逻辑分析仪定位电源、时钟、复位、接口和固件联调问题，建立故障排查方法。

| 章节 | 主题 | 完成后你带走 |
| --- | --- | --- |
| [01 上电前检查与首次上电](/posts/amber-book/electronics/bringup/pre-power/) | 短路/极性/限流、上电顺序 | 不炸板地第一次上电 |
| [02 电源、时钟与复位调试](/posts/amber-book/electronics/bringup/power-clock-reset/) | 电压纹波、晶振、复位、BOOT | 能让 MCU 稳定启动 |
| [03 万用表、示波器与逻辑分析仪](/posts/amber-book/electronics/bringup/instruments/) | 测量方法、探头、地夹、数字协议 | 能看见并解释真实波形 |
| [04 接口与固件联调](/posts/amber-book/electronics/bringup/firmware-bringup/) | 串口/I2C/SPI、日志、联合定位 | 能区分硬件还是软件问题 |
| [05 EMC/ESD、可靠性与故障排查](/posts/amber-book/electronics/bringup/emc-reliability/) | 静电、浪涌、地弹、环境与排查案例 | 能把“偶发故障”变成可复现问题 |

### 第四卷：产品（从小板到小批量）

把“能工作的板子”变成“能交付的产品”：需求规格、器件选型、BOM 成本、外壳结构、认证安规、测试治具、小批量产线、版本和综合项目。

| 章节 | 主题 | 完成后你带走 |
| --- | --- | --- |
| [01 需求、规格与风险](/posts/amber-book/electronics/product/requirements/) | 功能/环境/成本/合规、接口定义 | 能写出可验收的硬件规格 |
| [02 选型、BOM、成本与供应链](/posts/amber-book/electronics/product/bom-supply/) | 关键器件、替代料、MOQ、生命周期 | 能管理 BOM 与停产风险 |
| [03 外壳、结构与连接器](/posts/amber-book/electronics/product/enclosure-connectors/) | 3D/装配、接口位置、散热、防护 | 让板子装得进、用得久 |
| [04 认证、安规与合规](/posts/amber-book/electronics/product/certification/) | EMC/安规/环保/无线、预测试 | 知道产品上市前要过什么 |
| [05 测试治具、小批量与产线](/posts/amber-book/electronics/product/test-fixture-production/) | 测试点、烧录、校准、SMT/手工 | 能设计可测试、可生产的板 |
| [06 版本、文档与综合项目](/posts/amber-book/electronics/product/version-project/) | 原理图/PCB/BOM 版本、项目复盘 | 交付可维护的硬件作品 |

### 参考速查

| 篇目 | 内容 |
| --- | --- |
| [公式、单位与常用电路](/posts/amber-book/electronics/reference/formulas/) | 欧姆定律、功率、RC、分压、LED 限流、LDO 发热 |
| [封装、接口与电平速查](/posts/amber-book/electronics/reference/packages-interfaces/) | 常见封装、UART/I2C/SPI/USB、3.3/5 V |
| [仪表与调试速查](/posts/amber-book/electronics/reference/instruments/) | 万用表/示波器/逻辑分析仪怎么用 |
| [设计检查清单与术语表](/posts/amber-book/electronics/reference/checklist-glossary/) | 打板前/上电前/量产前清单与术语 |

## 默认路线与安全边界

- **从低压直流开始**：5 V/3.3 V USB 供电、电池、开发板；不要一开始碰市电 220 V。
- **市电/高压**：必须有人指导、使用隔离措施、遵守当地法规；本书不提供可独立操作的市电搭建步骤。
- **工具**：数字万用表、可调限流电源（或 USB 电流表）、示波器/逻辑分析仪（可选）、恒温烙铁、镊子、助焊剂、吸锡带、防静电手环。
- **EDA**：示例默认 KiCad（免费、跨平台、库完整）；流程可迁移到 Altium/嘉立创 EDA 等。
- **目标**：第一块板做 2 层、低速、5 V/3.3 V、USB 供电、带测试点的小板；不要一上来做高速/射频/大功率。

## 怎么读

1. **完全零基础**：按入门 01–08 顺序，每个概念都在面包板或开发板上验证。
2. **会写软件想懂硬件**：入门 02–06 → 画板 01–08 → 调试 01–04；每章画一张“电气参数/接口图”。
3. **准备打第一块板**：直接读画板 01–08，并严格用打板检查清单；先做最小系统。
4. **要做小产品**：读产品 01–06，把认证/供应链/测试治具放到项目早期考虑。
5. **调试现场**：先读调试 01–05 和参考仪表篇，按“先电源后信号、先前级后后级”的顺序排查。

下一章：[01 电、安全与工具](/posts/amber-book/electronics/basics/safety-tools/)。
