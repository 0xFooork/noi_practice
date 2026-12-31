# C 语言常用字符串 API 速查（`<string.h>`）

> 按功能分类整理，方便查阅与复习。带 ⚠️ 的是易踩坑点。

---

## 一、查找类（重点）

| 函数 | 作用 | 返回值 | 示例 |
|------|------|--------|------|
| `strchr` | 查找**字符**首次出现位置 | 指向该字符的指针，找不到 `NULL` | `strchr("hello",'l')` → 指向第一个 `l` |
| `strrchr` | 查找**字符**最后一次出现位置 | 同上（r = reverse） | `strrchr("hello",'l')` → 指向第二个 `l` |
| `strstr` | 查找**子串**首次出现位置 | 指向子串起始指针，找不到 `NULL` | `strstr("hello world","wor")` → 指向 `world` |
| `strpbrk` | 查找**字符集合中任意一个**首次出现 | 指向匹配字符指针 | `strpbrk("hello","aeiou")` → 指向 `e` |
| `strspn` | 开头**连续属于**集合的长度 | 长度 `size_t` | `strspn("abc123","abc")` → 3 |
| `strcspn` | 开头**连续不属于**集合的长度 | 长度 | `strcspn("abc123","123")` → 3 |
| `strtok` | **按分隔符切分**字符串 | 下一个 token 指针 | 见下方 |

> ⚠️ 标准库**没有** `strrstr`（查子串最后位置），需自己实现。
>
> 📌 记忆：`chr`=找字符，`str`=找子串，前缀 `r`=从后往前。

```c
// strchr / strstr
char *p = strchr("hello", 'l');         // 指向第一个 'l'
char *q = strstr("hello world", "wor"); // 指向 "world"
if (p) printf("%s\n", p);               // "llo"

// strtok 切分（⚠️ 会修改原字符串，且非线程安全）
char s[] = "a,b,c";
char *tok = strtok(s, ",");
while (tok) { printf("%s\n", tok); tok = strtok(NULL, ","); }
// 多线程用 strtok_r
```

---

## 二、长度 / 拷贝 / 拼接类

| 函数 | 作用 | 注意 |
|------|------|------|
| `strlen` | 返回长度（不含 `\0`） | 遇 `\0` 停止 |
| `strcpy` | 拷贝字符串（含 `\0`） | ⚠️ 易溢出，空间要够 |
| `strncpy` | 拷贝最多 n 个字符 | ⚠️ 可能**不补 `\0`**，需手动补 |
| `strcat` | 拼接字符串到末尾 | ⚠️ dest 空间要够 |
| `strncat` | 最多拼接 n 个字符 | 相对安全 |

```c
char d[20];
strcpy(d, "Hi");         // d = "Hi"
strncpy(d, "Hello", 3);  // d 前3字节 = "Hel"，⚠️ 没 \0
strcat(d, "!");          // 拼接到末尾
```

---

## 三、比较类

| 函数 | 作用 | 返回值 |
|------|------|--------|
| `strcmp` | 比较两字符串（区分大小写） | `0`相等，`<0` s1小，`>0` s1大 |
| `strncmp` | 比较前 n 个字符 | 同上 |
| `strcasecmp` | 忽略大小写比较 | ⚠️ 非标准；Windows 下为 `stricmp` |

```c
strcmp("abc", "abc") == 0;   // 相等
strcmp("abc", "abd") <  0;   // 'c' < 'd'
```

---

## 四、内存操作类（`<string.h>`，按字节处理，不关心 `\0`）

| 函数 | 作用 | 特点 |
|------|------|------|
| `memcpy` | 拷贝 n 字节 | ⚠️ 内存**不可重叠** |
| `memmove` | 拷贝 n 字节 | ✅ 内存**可重叠**（更安全） |
| `memset` | 前 n 字节设为某值 | 常用清零 `memset(s,0,sizeof(s))` |
| `memcmp` | 比较前 n 字节 | 返回 0 / <0 / >0 |
| `memchr` | 前 n 字节中找字符 | 返回指针或 NULL |

```c
char buf[10];
memset(buf, 0, sizeof(buf));   // 清零
memcpy(buf, "hi", 2);          // 拷贝
memmove(buf + 1, buf, 4);      // 重叠拷贝也安全
```

---

## 五、速查总表（按字母序）

```
长度:  strlen
拷贝:  strcpy  strncpy  memcpy  memmove
拼接:  strcat  strncat
比较:  strcmp  strncmp  strcasecmp  memcmp
查找:  strchr  strrchr  strstr  strpbrk  strspn  strcspn  memchr
切分:  strtok
设置:  memset
```

---

## 六、三个最易踩的坑

1. **`strncpy` 不保证 `\0` 结尾**：拷贝长度 ≥ n 时不补结束符，手动加 `dest[n-1]='\0'`。
2. **`strtok` 破坏原字符串**：把分隔符替换成 `\0`，且用静态缓冲区非线程安全，多线程用 `strtok_r`。
3. **不带 n 的函数**（`strcpy`/`strcat`/`strcmp`）需确保目标空间足够，否则缓冲区溢出。

---

## 七、原型速览

```c
// 查找
char *strchr(const char *s, int c);
char *strrchr(const char *s, int c);
char *strstr(const char *haystack, const char *needle);
char *strpbrk(const char *s, const char *accept);
size_t strspn(const char *s, const char *accept);
size_t strcspn(const char *s, const char *reject);
char *strtok(char *str, const char *delim);

// 长度/拷贝/拼接
size_t strlen(const char *s);
char *strcpy(char *dest, const char *src);
char *strncpy(char *dest, const char *src, size_t n);
char *strcat(char *dest, const char *src);
char *strncat(char *dest, const char *src, size_t n);

// 比较
int strcmp(const char *s1, const char *s2);
int strncmp(const char *s1, const char *s2, size_t n);

// 内存
void *memcpy(void *dest, const void *src, size_t n);
void *memmove(void *dest, const void *src, size_t n);
void *memset(void *s, int c, size_t n);
int   memcmp(const void *s1, const void *s2, size_t n);
void *memchr(const void *s, int c, size_t n);
```
