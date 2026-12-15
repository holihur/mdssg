---
title: 设计检查清单与术语表
date: 2026-12-14
tags: [电子, 硬件, 琥珀书]
description: 打板前/上电前/量产前检查清单，以及电子电路常用中英文术语。
---

## 打板前清单

- [ ] 需求/接口/电平/电源/结构约束已确认；最小系统/模块先验证过高风险部分。
- [ ] 电源树电流/峰值/发热/保护已算；LDO 压差、DC-DC 电感饱和/布局确认。
- [ ] 去耦、复位、时钟、BOOT、调试口正确；连接器线序/1 脚/方向明确。
- [ ] 接口电平/上下拉/ESD/保护匹配；测试点/跳线/0Ω 可调试。
- [ ] 封装/焊盘/极性/1 脚/BOM/替代料核对；首板选好焊封装。
- [ ] DRC 0 错误、DFM/板厂规则匹配；丝印不压焊盘；Gerber/BOM/坐标/装配图完整。
- [ ] 板框/安装孔/限高/外壳 3D 干涉检查；测试治具/烧录接口可触达。

## 上电前清单

- [ ] 目检连锡/缺件/极性/IC 方向；断电测电源对地/关键网络通断。
- [ ] 限流电源/电流表设置；输入电压/极性确认；不接负载先上电。
- [ ] 各级电压/电流/发热正常后再接 MCU/外设；异常立即断电。
- [ ] 调试口/串口/复位/BOOT 正确；能烧录/输出日志。
- [ ] 最小固件验证 GPIO/UART/I2C/SPI/ID 寄存器；记录版本/测试结果。

## 量产前清单

- [ ] BOM/替代料/生命周期/交期/成本已确认；关键器件有第二来源/验证计划。
- [ ] 测试点/烧录/校准/产测固件/治具/SOP/序列号/结果记录完成。
- [ ] 外壳/连接器/包装/散热/防护/应力消除；首件装配/跌落/振动评估。
- [ ] 认证/安规/EMC/环保/无线/电池要求确认并预测试；标签/说明书合规。
- [ ] 版本/变更/文档/测试报告/返修路径齐全；小批良率/失效分析流程明确。

## 术语表

| 术语 | 英文 | 解释 |
| --- | --- | --- |
| 原理图 | Schematic | 用符号/网络描述电气连接的图 |
| PCB | Printed Circuit Board | 印制电路板，承载并连接元件 |
| Gerber | Gerber | 板厂制造用的各层光绘/钻孔文件 |
| BOM | Bill of Materials | 物料清单：位号/型号/封装/数量等 |
| DRC | Design Rule Check | 检查线宽/间距/孔径等制造规则 |
| DFM | Design for Manufacture | 面向制造的设计（可焊/可测/可装配） |
| LDO | Low-Dropout Regulator | 线性稳压器，简单低噪声但压差发热 |
| Buck/Boost | Step-down/up Converter | 降压/升压开关电源 |
| 去耦 | Decoupling | 芯片电源旁电容提供瞬态电流/旁路噪声 |
| TVS | Transient Voltage Suppressor | 瞬态电压抑制二极管，用于 ESD/浪涌保护 |
| ESD | Electrostatic Discharge | 静电放电 |
| EMI/EMC | Electromagnetic Interference/Compatibility | 电磁干扰/电磁兼容 |
| 上拉/下拉 | Pull-up/Pull-down | 把悬空信号拉到确定高/低电平的电阻 |
| 开漏 | Open-Drain | 只能拉低、靠上拉拉高的输出结构 |
| 回流路径 | Return Path | 电流返回源头的路径；高频沿地平面下方回流 |
| 差分 | Differential | 用两根互补信号传输，抗共模干扰 |
| 封装 | Package | 器件外形/焊盘尺寸，如 0603、SOT-23、QFN |
| 焊盘 | Pad/Land Pattern | PCB 上焊接器件的铜区 |
| 丝印 | Silkscreen | PCB 表面文字/极性/位号标记 |
| 测试点 | Test Point | 供探针/治具接触的焊盘/点 |
| 首件 | First Article | 首批/首块装配后检查确认 |
| HIL | Hardware-in-the-Loop | 真实硬件参与的自动化测试 |
| OTA | Over-the-Air Update | 远程/现场固件升级 |
| ITE/安规 | Safety Compliance | 防触电/防火/绝缘/温升等安全要求 |
| RoHS/REACH | RoHS/REACH | 环保有害物质限制法规 |

下一章：[电子电路目录](/posts/amber-book/electronics/)。
