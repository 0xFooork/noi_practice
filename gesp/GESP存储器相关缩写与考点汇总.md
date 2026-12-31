# GESP 存储器相关缩写与考点汇总

> 适用：GESP 一级～四级「计算机基础 / 存储系统」常识题
> 核心结论：**RAM 断电丢数据（易失），ROM 断电不丢（非易失）**

---

## 一、核心缩写全称表（必背）

| 缩写 | 英文全称 | 中文 | 一句话性质 |
|------|----------|------|------------|
| RAM | **Random Access Memory** | 随机存取存储器 | 可读可写，**断电丢失**（易失性） |
| ROM | **Read Only Memory** | 只读存储器 | 一般只读，**断电不丢**（非易失性） |
| DRAM | **Dynamic Random Access Memory** | 动态随机存取存储器 | RAM 的一种，需**刷新**，做**内存条** |
| SRAM | **Static Random Access Memory** | 静态随机存取存储器 | RAM 的一种，**不需刷新**，做 **Cache** |
| PROM | **Programmable Read Only Memory** | 可编程只读存储器 | ROM，只能写**一次** |
| EPROM | **Erasable Programmable Read Only Memory** | 可擦除可编程只读存储器 | ROM，紫外线擦除后可重写 |
| EEPROM | **Electrically Erasable Programmable Read Only Memory** | 电可擦除可编程只读存储器 | ROM，电信号擦除重写 |
| Flash | **Flash Memory** | 闪存 | EEPROM 演进，U盘/SSD/SD卡 |
| Cache | **Cache Memory** | 高速缓存 | 多用 SRAM，CPU 与主存之间 |
| CPU | **Central Processing Unit** | 中央处理器 | 运算器+控制器 |
| ALU | **Arithmetic Logic Unit** | 算术逻辑单元 | CPU 内做运算 |
| CU | **Control Unit** | 控制单元 | CPU 内指挥调度 |
| PC | **Program Counter** | 程序计数器 | 存下一条指令地址 |
| IR | **Instruction Register** | 指令寄存器 | 存当前执行指令 |
| MAR | **Memory Address Register** | 存储器地址寄存器 | 存要访问的地址 |
| MDR | **Memory Data Register** | 存储器数据寄存器 | 存要读写的数据 |
| I/O | **Input / Output** | 输入/输出 | 外设与主机交换数据 |

---

## 二、RAM 深入：DRAM vs SRAM

| 对比项 | DRAM（动态） | SRAM（静态） |
|--------|--------------|--------------|
| 存储原理 | 电容电荷 | 触发器（双稳态电路） |
| 是否需要刷新 | **需要**定期刷新 | **不需要** |
| 速度 | 较慢 | 快 |
| 集成度 | 高 | 低 |
| 成本 | 低 | 高 |
| 常见用途 | **内存条（主存）** | **Cache（高速缓存）** |
| 断电后 | 数据丢失 | 数据丢失 |

> ⚠️ **关键考点**：DRAM 和 SRAM **都是 RAM，都是易失性存储器，断电后信息都会丢失**。
> 区别只在“要不要刷新、快慢、成本、用途”，**不在“断电丢不丢”**。

---

## 三、ROM 家族（断电不丢）

| 类型 | 能否写 | 擦除方式 | 备注 |
|------|--------|----------|------|
| ROM（掩膜） | 出厂写死 | 不可改 | 成本最低 |
| PROM | 写一次 | 不可擦 | 一次性编程 |
| EPROM | 可重写 | **紫外线**照射擦除 | 有石英窗口 |
| EEPROM | 可重写 | **电信号**擦除 | 可字节级擦写 |
| Flash（闪存） | 可重写 | 电信号块擦除 | U盘、SSD、SD卡 |

> ⚠️ **关键考点**：EPROM、EEPROM 虽然“可改写”，但本质仍是 **ROM，不是 RAM**。
> 选项“EPROM 是随机存储器的一种”是**错的**。

---

## 四、存储层次（速度/容量/价格金字塔）

```
CPU 寄存器  ← 最快、最小、最贵
    ↓
Cache (SRAM)
    ↓
主存 (DRAM)  ← 内存条
    ↓
辅存 (Flash/硬盘/SSD)  ← 最慢、最大、最便宜
```

- 离 CPU 越近：**越快、越小、越贵、越易失**
- 离 CPU 越远：**越慢、越大、越便宜、越持久**

---

## 五、经典真题与解析

### 真题 1（对应截图题）
> 关于存储器的说法正确的是（ ）
> A. 动态 RAM 信息可读可写，且断电后仍能保持记忆
> B. 动态 RAM 是易失性 RAM，而静态 RAM 中的存储信息是不易失的
> C. 动态 RAM 和静态 RAM 都是易失性存储器，断电后所存信息会丢失
> D. EPROM 是可改写的，因而也是随机存储器的一种

**答案：C**
- A 错：DRAM 断电丢数据
- B 错：SRAM 也是易失的
- C ✅：两者都是易失性
- D 错：EPROM 属 ROM，不是 RAM

### 真题 2（变式预测）
> 断电后数据不会丢失的是（ ）
> A. DRAM　B. SRAM　C. Cache　D. Flash

**答案：D**（Flash 属 ROM 类，非易失）

### 真题 3（变式预测）
> 关于 Cache 的说法，正确的是（ ）
> A. 多用 DRAM 实现
> B. 多用 SRAM 实现
> C. 断电数据不丢
> D. 比主存慢

**答案：B**（Cache 用 SRAM，快但贵，断电丢）

### 真题 4（变式预测）
> RAM 和 ROM 的主要区别是（ ）
> A. RAM 快，ROM 慢
> B. RAM 断电丢数据，ROM 断电不丢
> C. RAM 只能读，ROM 能读写
> D. RAM 容量大，ROM 容量小

**答案：B**

---

## 六、易错陷阱清单（GESP 常考）

1. ❌ “静态 RAM 断电不丢” → ✅ **SRAM 也是易失的**
2. ❌ “EPROM 可改写所以是 RAM” → ✅ **可改写 ≠ RAM，EPROM 是 ROM**
3. ❌ “ROM 绝对不能写” → ✅ **EPROM/EEPROM/Flash 都可重写，只是正常运行时主要读**
4. ❌ “内存条是 ROM” → ✅ **内存条是 DRAM（RAM），断电丢**
5. ❌ “Cache 用 DRAM” → ✅ **Cache 用 SRAM（更快）**
6. ❌ “U盘是 RAM” → ✅ **U盘是 Flash（ROM 类），断电不丢**

---

## 七、速记口诀

> **RAM：随机读写，断电全丢；DRAM 做内存，SRAM 做缓存。**
> **ROM：只读为主，断电不丢；EPROM 紫外线，EEPROM 电擦除，Flash 做U盘。**
> **可改写 ≠ RAM，EPROM 再怎么改也是 ROM。**

---

## 八、关联考点（常一起考）

- **冯·诺依曼**“存储程序”原理：程序和数据都以二进制存存储器，CPU 自动取指执行
- **1 字节 (Byte) = 8 位 (bit)**；1KB=1024B，1MB=1024KB…
- **地址总线**决定寻址空间；**数据总线**决定一次传输位数
- **输入/输出设备**：键盘、鼠标、扫描仪=输入；显示器、打印机、音箱=输出；磁盘/网卡=既输入又输出

---

*整理日期：2026-12-30｜配套：GESP 计算机常识题汇总*
