# 竞赛 C++ / 信奥自练速查手册

> 用途：刷题时贴在编辑器旁边，边写边扫。目标仅限 **"竞赛 AC"**，不覆盖工程 C++。
> 定位：**C 语法底子 + C++ STL 肌肉**，不碰现代 C++ 花活。

---

## 0. 开箱即用模板（每次新建文件直接贴）

```cpp
#include <bits/stdc++.h>
using namespace std;

int main() {
    ios::sync_with_stdio(false);
    cin.tie(nullptr);
    // freopen("a.in","r",stdin); freopen("a.out","w",stdout);  // 本地对拍时开
    return 0;
}
```

**保命线**：
- 用了 `cin/cout` 就一定要配 `ios::sync_with_stdio(false); cin.tie(nullptr);`，否则大输入会 TLE。
- 关了同步后 **别再混用 `scanf/printf`**，否则输入输出顺序会乱。选一派贯彻到底。
- 输出换行用 `'\n'`，**别用 `endl`**（`endl` 会强制 flush，拖慢输出）。

---

## 1. TLE 是什么

**TLE = Time Limit Exceeded（超出时间限制）**，程序跑得比判题机时间上限慢，被强制 kill 判错。

两种常见来源：
- **IO 层 TLE**：大输入时 `cin` 没关同步 → 用模板那两行解决。
- **算法层 TLE**：复杂度不够（如 O(n²) 跑 1e5 数据）→ 靠算法优化（前缀和、单调队列、DP 优化等）。

---

## 2. STL 必背清单（覆盖 90% 竞赛题）

### 0
ceil()
floor()
round()

### 2.1 容器

| 容器 | 关键 API | 什么时候用 |
|---|---|---|
| `vector<T>` | `push_back / size / empty / clear / resize / [] / front / back` | 代替原生动态数组，大小运行期才定时首选 |
| `string` | `size / length / substr / c_str / += / find / 遍历` | 代替 `char[]`，别用 `gets/scanf("%s")` |
| `pair<T1,T2>` | `make_pair / {a,b} / .first / .second` | 二元组合，排序默认先比 first 再比 second |
| `queue<T>` | `push / pop / front / empty / size` | BFS、单调队列 |
| `stack<T>` | `push / pop / top / empty` | DFS、括号匹配、单调栈 |
| `priority_queue<T>` | `push / pop / top` | **默认大顶堆**；小顶堆见下方 |
| `map<K,V>` | `[] / count / find / erase / size` | 有序映射，`O(log n)` |
| `set<T>` | `insert / count / find / erase` | 有序去重集合 |
| `unordered_map<K,V>` | 同 `map` | 哈希平均 `O(1)` 但不保序、最坏会被卡 |
| `bitset<N>` | `set / reset / count / 位运算` | 状态压缩、 DP 位运算 |
| `array<T,N>` / `tuple` | 偶尔用 | 编译期定长 / 多元组 |

**易错点**：
- 小顶堆：`priority_queue<int, vector<int>, greater<int>> pq;`
- 自定义结构进 `priority_queue`：重载 `<` 或写 cmp，注意“大顶堆的逻辑反直觉”（cmp 返回 true 表示 a 优先级低于 b）。
- `unordered_map` 被卡：数据可能构造哈希碰撞，安全场合用 `map`。

### 2.2 算法（`<algorithm>`）

| 函数 | 用法 | 说明 |
|---|---|---|
| `sort` | `sort(a.begin(), a.end())` 或 `sort(a, a+n, cmp)` | 不稳定排序，快 |
| `stable_sort` | 同上 | 稳定排序，慢一点 |
| `lower_bound` | `lower_bound(a.begin(),a.end(),x)` | 第一个 **≥x** 的位置，返回迭代器 |
| `upper_bound` | 同上 | 第一个 **>x** 的位置 |
| `reverse` | `reverse(a.begin(), a.end())` | 反转 |
| `unique` | 先 `sort` 再 `unique` | 返回“去重后尾”迭代器，配合 `erase` |
| `max / min / swap` | — | 别忘了 |
| `fill` | `fill(a, a+n, v)` 或 `fill(v.begin(),v.end(),v)` | 按**值**填充 |
| `memset` | `memset(a, 0x3f, sizeof a)` | 按**字节**填充，仅适合 0 / -1 / 0x3f |
| `next_permutation` | `do{...}while(next_permutation(a.begin(),a.end()))` | 全排列，需先 sort 才有全集 |

**去重标准写法**：
```cpp
sort(v.begin(), v.end());
v.erase(unique(v.begin(), v.end()), v.end());
```

**迭代器转下标**：
```cpp
int idx = lower_bound(a.begin(), a.end(), x) - a.begin();
```

### 2.3 其他常用头

- `<cmath>`：`abs / sqrt / pow / ceil / floor / fabs`
- `<cstring>`：`memset / memcpy / strcmp`（竞赛里少用裸 `char*`）
- `<sstream>`：`stringstream` 拆空格分隔输入偶尔救命
- `<iomanip>`：`setw / setprecision / fixed / setfill`（保留小数用）

---

## 3. 竞赛习惯（C 底子 + STL 肌肉）

### 3.1 数组 vs vector

- 编译期定长且小（`int a[105]`、`dp[105][105]`）：原生数组或 `vector` 都行。
- 运行期才定长 / 需要动态增删：一律 `vector<int> a(n)`。
- 多维：`vector<vector<int>> dp(n, vector<int>(m, 0))`，别手写 `int**`。

### 3.2 保命常量

```cpp
const int INF = 0x3f3f3f3f;      // ≈1e9，加法不溢出
const long long LLINF = 0x3f3f3f3f3f3f3f3fLL;
const int MOD = 1e9 + 7;         // 常见取模
```

`memset(a, 0x3f, sizeof a)` 把 int 数组填成 INF；填 -1 用 `memset(a, -1, sizeof a)`；填 0 用 `memset(a, 0, sizeof a)`。**别用 0xff**，那是 -1。

### 3.3 long long 边界

- 能开 `long long` 就开，累加/乘法前先想“会不会爆 int”。
- `1LL * a * b` 强制 64 位乘法。
- `cin/cout` 不用管格式；用 `printf` 时 `%lld` 对应 `long long`、`%d` 对应 `int`。

### 3.4 输出保留小数

```cpp
cout << fixed << setprecision(3) << ans << '\n';   // 保留 3 位
```

### 3.5 VLA 别用

`int a[n]`（n 是变量）是 GCC 扩展，非标准。用 `vector<int> a(n)`。

---

## 4. 该写和不该写

**写（C 风格子集 + STL）**：
- `for(int i=0;i<n;i++)` 朴素循环
- `int / long long / double` 基础类型
- `vector / string / map / sort / lower_bound` STL
- 结构体 + 重载 `<` 或自定义 cmp

**不写（现代 C++ 花活，调试慢、跟题解不同频）**：
- 智能指针、`shared_ptr / unique_ptr`
- 复杂 lambda 捕获、`auto` 满天飞
- `range-for` 嵌套（尤其带修改的）
- 模板元编程、`constexpr` 花活
- 面向对象继承多态（竞赛几乎不用）

> 定位：**"C with STL"** ≈ 99% 选手的真实写法。

---

## 5.  DP 梯度（你当前主攻方向）

按此顺序刷，每档 8–15 题巩固：

1. **线性 DP**：LIS、LCS、数字三角形 → 状态定义习惯
2. **背包**：01 / 完全 / 多重 / 分组 / 混合 → 闭眼写
3. **区间 DP**：石子合并、多边形三角剖分 → 枚举断点
4. **树形 DP**：没有上司的舞会、树的直径
5. **状压 DP**：TSP、铺砖 → 位运算 + DP
6. **数位 / 概率 / 期望 DP**：CSP-S 后期、NOIP 拔高
7. **优化**：前缀和、单调队列、斜率优化、四边形不等式

**二维 DP 标准写法**：
```cpp
vector<vector<int>> dp(n, vector<int>(m, 0));
// 或
int dp[105][105];
memset(dp, 0x3f, sizeof dp);
```

---

## 6. 平台分工（自练用）

| 平台 | 定位 | 你该怎么做 |
|---|---|---|
| **洛谷** | 中文主战场，题单/题解/讨论全 | **自练主力**，DP 梯度题单 |
| **一本通 OJ** | 配套教材 | 需要系统化时补充 |
| **AtCoder** | 日文/英文，ABC 层友好 | 每 1–2 周 1 道 ABC A/B/C |
| **Codeforces** | 英文，思维题神级 | 每 1–2 周 1 道 Div3/Div4，冲 rating 别急 |

**英文题面速通技巧**：
- Chrome 右键翻译整页，机翻够用。
- 高频 30 词记住：given / array / integer / maximum / minimum / prefix / suffix / substring / subsequence / operations / queries / construct / determine / whether / possible / exactly / at least / at most / distinct / pair / binary / prefix sum / modulo。
- **先看样例输入输出再读题**，很多时候样例+标题就能反推题意。

---

## 7. 3 天回热 + 2 周稳住节奏

- **Day 1（2h）**：第 2 节每个 STL 各手写 3–5 行小片段，跑通即可。
- **Day 2–3（每天 2h）**：洛谷“普及-/普及”难度，标签“模拟/字符串/排序/贪心”，每天 3–5 题，**强制只用 STL**。
- **Week 1 剩余**：切 DP 梯度题，用 `vector<vector<int>>` 代替 `int[][]`，练二维 vector 初始化与传参。
- **Week 2**：CF Div3/Div4 A/B/C，每道 20–40 分钟，卡住先看洛谷中文同类题。

---

## 8. 一页速查（忘了就扫）

```
数组        vector<int> a(n)
排序        sort(a.begin(), a.end(), cmp)
二分        lower_bound / upper_bound  → 减 begin() 得下标
去重        sort 后 unique + erase
堆          大顶 priority_queue<int>
            小顶 priority_queue<int,vector<int>,greater<int>>
映射        有序 map / 无序 unordered_map
全排列      do{...}while(next_permutation(...))
无穷大      0x3f3f3f3f，memset(a,0x3f,sizeof a)
IO 提速     ios::sync_with_stdio(false); cin.tie(nullptr);
换行        '\n'（不用 endl）
小数        cout << fixed << setprecision(k) << ans
```

---

## 9. 心态与长期

- **练的是“驾驭 AI 的脑子”，不是“和 AI 抢键盘的手”**。信奥内核（问题形式化、算法直觉、复杂度判断、对 AI 输出校验）在 AI 时代更贵。
- **家长型实践者定位**：自练是为了给娃留认知资产，不是为拿牌。CF rating 1500–1700 够用，别为英文较劲。
- **内驱力优先于路线**：娃 4 个月内不碰代码，只养“问题感+抗挫感”；6–9 岁玩逻辑；9–12 岁让他“选”信奥而不是你“给”。
- **教资+课后服务**：中文环境，与英文无关，按原计划走。

---

> 最后一句：你缺的不是知识，是手感。手感靠**约束自己只用竞赛子集写题**回来——每道题强制用 `vector`、强制关同步、强制 `lower_bound` 不手写二分，两周 API 就长在手上了。
