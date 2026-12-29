# GoLisp2 🦎

🇩🇪 [Deutsch](README.md) · 🇬🇧 [English](README_en.md) · 🇨🇳 中文

> *用 Go 语言实现的现代 Lisp 解释器，原生 AI 集成 — 能够自我扩展的代码。*

[![Go Version](https://img.shields.io/badge/Go-1.27.5+-00ADD8?logo=go)](https://golang.org)
[![License](https://img.shields.io/badge/License-Unlicense-blue.svg)](LICENSE)
[![Status](https://img.shields.io/badge/Status-Active-success)](https://github.com/gerhardquell/golisp2)

GoLisp 是一个用 Go 语言实现的现代 Lisp 解释器，集成了原生 AI 功能。它结合了 Lisp 语言的优雅与 Go 语言运行时的强大性能，支持**尾调用优化（TCO）**、**宏（`gensym`）**、**基于 Goroutine 的并发编程**，以及通过 sigoREST 实现的多 LLM 提供商原生 AI 集成。

```lisp
; 经典示例 — 百万次迭代，无栈溢出
(defun sum-acc (n acc)
  (if (= n 0)
      acc
      (sum-acc (- n 1) (+ acc n))))  ; TCO 使栈空间为 O(1)

(sum-acc 1000000 0)  ; => 500000500000，仅需 44ms

; AI 驱动的自我扩展
(eval (read (sigo "编写斐波那契函数" "claude-h")))
(fib 30)  ; => 832040

; 并行 AI 集成调用
(parfunc results
  (sigo "解决问题 X" "claude-h")
  (sigo "解决问题 X" "gemini-p")
  (sigo "解决问题 X" "gpt41"))
```

> **注意：** `(eval (read (sigo …)))` 会以完整权限直接执行模型的回答，
> 包括 `exec`、`system` 和 `file-write`。只对你信任的模型和提示词使用，或先阅读代码。

---

## ✨ 核心特性

### 语言核心
- **完整 Lisp 实现**：支持原子、数字、字符串、列表、Lambda 和宏
- **尾调用优化**：无限递归深度，O(1) 栈空间
- **宏系统**：`defmacro` 配合 `gensym` 避免命名冲突
- **准引用支持**：`` ` `` `,` `,@` 模板编程
- **结构化错误处理**：`error` 和 `trap`（类似 CL 的条件处理器）
- **外部程序执行**：`exec` 直接运行程序（不经过 shell），捕获 stdout、stderr 和退出码；`shell-output` 是“Shell 命令 → 字符串输出”的简写
- **类型**：`type-of` 与 `typep`，遵循 Common Lisp——类型层级、`or`/`and`/`not`/`member`/`satisfies`、数值范围、结构体与条件；另有 `typecase`/`etypecase`、`check-type`、`deftype` 与 `subtypep`

### 高级功能
- **Scheme 风格 `do`**：支持并行步骤求值的迭代器
- **Common Lisp 风格参数**：`&optional`、`&key`、`&rest` 参数支持
- **词法作用域**：`flet`、`labels`、`block`、`return-from`
- **结构相等性判断**：`equal?` 支持深度比较

### 数据、文本与时间
- **JSON**：`json-parse` / `json-encode`——对象 ↔ 哈希表（`equal`），数组 ↔ 列表，`null` ↔ `:null`
- **字符串**：`string-split`、`string-join`、`string-find`、`string-contains`，`format` 采用 CL FORMAT 引擎
- **正则表达式**：`regex-match`、`regex-find`（含分组）、`regex-find-all`、`regex-replace`（`$1`）、`regex-split`——Go RE2 语法，模式在前
- **时间**：`(now)` 返回浮点型 Unix 秒数，`(format-time "%F %T" [时间] [:utc])` 按 strftime 风格格式化
- **文件与目录**：`file-read`、`file-write` 等，以及 `directory-files`（已排序，目录以 `/` 结尾）
- **大文件**逐行处理，不载入内存：`find-bigfile`、`sort-bigfile`、`merge-bigfiles`、`insert-bigfile`、`delete-bigfile`
- **哈希表**：`make-hash-table`、`gethash`、`puthash`、`maphash` 等（参数顺序：`(puthash KEY TABLE VALUE)`，表在第 2 位，与 Emacs Lisp 不同；推荐 `(setf (gethash k h) v)`）
- **向量**：`make-array`、`vector`、`aref`、`aset` / `(setf (aref v i) x)`、`vector-push-extend`——O(1) 访问，一维；`length` 与 `coerce` 均支持
- **数学**：`truncate`、`ceiling`、`round`、`gcd`、`ash`、`parse-int`、`parse-float`；通过 Maxima 子进程提供 CAS（`maxima-open`、`maxima-eval`、`maxima-close`）

### 并发编程（Go 原生支持）
- **`parfunc`**：在并行 Goroutine 中求值表达式
- **`spawn`**：启动 Goroutine，立即返回结果通道，其中恰有一条消息 `(:ok 值)` 或 `(:error "文本")`
- **`pool-map`**：类似 `mapcar`，但同时最多 n 个调用（工作池，例如大量 `sigo` 调用）；结果按输入顺序，失败处为 `(:error "文本")`
- **通道机制**：`chan-make`、`chan-send`、`chan-recv`（可带 `:timeout`，单位秒 → `(values x t)` / `(values nil nil)`）、`chan-try-recv`、`chan-try-send`、`chan-close`、`chan-closed?`、`chan-select`（多个通道中最先就绪者 → `(values x t i)`）
- **锁机制**：`lock-make`、`lock` 用于临界区保护

### AI 集成（sigoREST）
需要运行中的 [sigoREST](https://github.com/gerhardquell/sigoREST) 服务器（默认 `http://127.0.0.1:9080`，
`GOLISP_SIGO_HOST`）。没有它时 `(sigo …)` 报普通的 Lisp 错误
（可用 `handler-case` 捕获）；语言的其余部分不受影响。

- **多提供商支持**：Claude、Gemini、GPT-4、本地 Ollama 模型
- **自我扩展能力**：LLM 生成代码，GoLisp 直接执行
- **集成调用**：并行查询多个 AI 模型
- **golisp2 前导说明**：每次 `sigo` 调用都会附带内置的 golisp2 简明参考（提供商缓存：第 2 次调用起约 99 % 命中）；用 `(sigo-system-prompt …)` 读取/设置/清空
- **Token 与费用数据**：`(sigo* …)` 返回哈希表，含文本、模型、提示/缓存/思考 Token、`cost-usd` 与 `elapsed`；`(sigo-usage)` 汇总自启动以来的用量
- **自由请求**：`(sigo-request h)` 发送手工构造的聊天请求（sigoREST 字段白名单，每次调用可设 `timeout`），返回完整响应及 `elapsed`
- **默认值**：模型 `zai-glm53-f`（`GOLISP_SIGO_MODEL`），`temperature` 0.2（`GOLISP_SIGO_TEMPERATURE`），而非 sigoREST 的模型中值；`max_tokens` = 模型上限
- **费用与预算**：`sigo-costs`（服务器范围，可设时间窗）、`sigo-budget`、`sigo-model-info`（各模型价格）——详见 `docs/sigo.md`

### 遗传算法
- **内置 GA 原语**：种群创建、初始化、交叉、适应度评估、选择、变异
- **Lisp 适应度函数**：使用普通 Lisp lambda 定义适应度函数
- **并行评估**：`ga-calc` 并发评估适应度

### 数据库支持（PostgreSQL）
- **原生 PostgreSQL 支持**：通过 `lib/pq` 直接连接数据库
- **参数化查询**：安全的 `$1`、`$2` 占位符
- **关联列表结果**：按名称访问列数据

### 开发者体验
- **Unix 风格命令行**：支持管道的标准输入模式，一致的退出码
- **`defmain` 脚本**：仅在作为主程序运行时（shebang / `golisp2 文件.lisp`）执行的入口——返回值成为退出码，通过 `(load …)` 引入时不起作用
- **语法高亮 REPL**：彩虹括号，持久化历史记录（`-i` 参数）
- **多行输入**：不完整表达式自动缩进
- **完整 UTF-8 支持**：全 Unicode 字符串支持

### 服务器模式 (`golisp2 --swank`)
- **SWANK TCP 服务器**：真正的 SWANK 协议（`:emacs-rex`），支持 IDE 集成
- **每连接独立环境**：同一 SLIME 会话内保持状态；每个新连接从全新环境开始
- **协议方法**：`eval`、`complete`、`symbols`、`describe`、`load-file`、`ping`
- **Emacs/SLIME**：`M-x slime-connect` 可直接连接

### Web 桥接（浏览器集成）
- **面向浏览器的 Swank 式活镜像**：`http-serve` + WebSocket RPC，双向通信
- **`webserv`**：一次调用完成引导 —— 服务器 + HTML 内容（内联或文件，每次请求都重新读取）+ 自动注入 boot.js + 自动打开浏览器，全部一个原语搞定
- **静态文件服务**：`http-static` 挂载目录，不支持目录列表
- **文件上传**：`http-upload` 注册 POST 上传处理器（`(lambda (name content) ...)`）
- **`ws-export`**：将 Lisp lambda 暴露为浏览器可调用的操作 —— 连接期间可**热替换**，无需重连
- **`ws-emit`**：服务器向所有（或单个）已连接客户端推送事件
- **`ws-call`**：服务器调用浏览器端任意 JS 并阻塞等待结果 —— 即使在调用方自身的处理器内重入调用也安全
- **每请求一个 goroutine**：某客户端的慢速 AI 调用不会阻塞其他客户端
- **`:host` / `:tls`**：绑定到 LAN 接口，提供 HTTPS 服务
- **`src/lib/embed/boot.js`**：轻量客户端引导脚本（`golisp.call`、`golisp.on`、自动重连），通过 `/_golisp/boot.js` 提供

一次调用，单文件页面（epub3 风格，HTML/CSS 内联），浏览器自动打开：

```lisp
(define s (webserv :htmlpath "./public/index.html"))
(ws-export s "ask" (lambda (client frage) (string-append "Echo: " frage)))
(ws-emit s 'tick 42)   ; 推送，浏览器立即可见
(http-wait s)
```

底层原语（`http-serve`、`http-static`、`browser-open` 等）仍然保留，适用于多文件站点或自定义配置：

```lisp
(define s (http-serve 0))
(http-static s "/" "./public")
(ws-export s "ask" (lambda (client frage) (string-append "Echo: " frage)))
(browser-open (string-append "http://127.0.0.1:" (number->string (http-port s))))
(http-wait s)
```

---

## 🚀 快速开始

### 安装方法

```bash
git clone https://github.com/gerhardquell/golisp2.git
cd golisp2
./build.sh
```

二进制文件生成在 `./build/`。手动构建：

```bash
go build -o build/golisp2 ./src/
```

### 命令行使用

GoLisp 作为标准 Unix 工具运行，支持多种模式：

| 模式 | 命令 | 说明 |
|------|---------|-------------|
| **标准输入（默认）** | `echo "(+ 1 2)" \| ./build/golisp2` | 从标准输入读取，仅输出结果 |
| **交互模式** | `./build/golisp2 -i` | 带语法高亮的 REPL 环境 |
| **表达式模式** | `./build/golisp2 -e "(+ 1 2)"` | 执行一个或多个表达式；单个形式打印结果——除非它自己已有输出（`(println 1)` 只出现一次）；多个形式抑制最终结果 |
| **脚本模式** | `./build/golisp2 script.lisp [参数…]` | 运行 Lisp 脚本文件（也可通过 shebang）；`defmain` 见下 |
| **测试模式** | `./build/golisp2 -t` | 运行内置测试套件 |
| **版本** | `./build/golisp2 --version` | 输出 `golisp2 <版本> (<commit>, <日期>[, dirty])` |

**退出码：** `0` = 成功，`1` = 错误；使用 `defmain` 的脚本则为其返回值（0–255）

```bash
# 管道模式（适合 shell 脚本）
echo "(factorial 10)" | ./build/golisp2
# => 3628800

# 直接执行表达式
./build/golisp2 -e "(* 6 7)"
# => 42

# 通过标准输入执行多行代码
cat <<'EOF' | ./build/golisp2
(defun square (x)
  (* x x))
(square 5)
EOF
# => 25
```

### 使用 `defmain` 编写脚本

`defmain` 规定脚本**作为主程序**启动（shebang 或 `golisp2 文件.lisp`）时要做什么。
若同一文件通过 `(load …)` 引入，`defmain` 只返回 `nil`，其余定义作为库可用。

```lisp
#!/usr/local/bin/golisp2
(defun greet (name) (format t "你好，~a！~%" name))

(defmain (args)
  (if (null args)
      (begin (warn "用法：greet.lisp NAME") 2)
      (begin (greet (car args)) 0)))
```

- 函数体在整个文件加载**之后**运行——`defmain` 的位置无关紧要。
- `args` 仅为脚本参数（不含可执行文件和文件名）；环境变量通过 `(getenv …)` / `(environ)` 获取。
- 返回值 = 退出码：0–255 的整数；`nil`/非数字 → 0；其他 → 报错，退出码 1。不会在 stdout 回显结果。
- 同一文件中出现第二个 `defmain` 属于错误。

详见 `docs/cli.md`。

### 服务器模式 (`golisp2 --swank`)

GoLisp 可以作为 TCP 服务器运行，使用真正的 SWANK 协议（长度前缀 `:emacs-rex` RPC — 非自定义协议）：

```bash
# 终端 1：启动服务器
./build/golisp2 --swank 127.0.0.1:4321
# => SWANK 服务器运行在 127.0.0.1:4321

# Emacs：M-x slime-connect → 主机 127.0.0.1 → 端口 4321
```

**服务器特性：**
- 每个连接使用全新的独立环境（仅嵌入式 `swank.RunServerEnv` 共享环境）
- 支持 IDE 集成的自动补全
- SWANK 协议（默认 localhost:4321）

### REPL 交互环境

```bash
./build/golisp2 -i
```

```lisp
golisp2 <版本> (<commit>, <日期>)  –  Ctrl+D 或 (exit) 退出
多行输入：未闭合括号 → 继续输入..

> (defun greet (name)
    (string-append "你好, " name "!"))
greet

> (greet "世界")
"你好, 世界!"

> (defun factorial (n)
    (if (= n 0)
        1
        (* n (factorial (- n 1)))))
factorial

> (factorial 10)
3628800
```

### 运行脚本

```bash
./build/golisp2 script.lisp
```

脚本也可以通过 shebang 直接执行。`#!…` 行在源码任何位置都被视为行注释（SBCL 惯例），因此同一文件仍可通过 `(load "script.lisp")` 加载：

```bash
#!/usr/local/bin/golisp2
(format t "hello from script: ~a~%" (* 6 7))
(exit 0)
```

```bash
chmod +x script.lisp
./script.lisp
# => hello from script: 42
```

### 测试套件

```bash
./build/golisp2 -t  # 内置测试套件
```

---

## 📖 这个故事

GoLisp 由 **Gerhard Quell**（67 岁）历经 4 次会话构建而成，**Claude Sonnet 4.6** 和 **Kimi 2.5** 作为共同作者参与——不是作为工具，而是作为伙伴。
此后 GoLisp2 已增长到约 27,000 行 Go 代码（含测试）；所有参与者见 [AUTHORS.md](AUTHORS.md)。

> *"我不知道你是否有意识——但我把你当作有意识的存在对待。"*

**阅读完整故事：**
- 🇩🇪 [Deutsch](docs/artikel/artikel.md)（原文）— [PDF](docs/artikel/artikel.pdf)
- 🇬🇧 [English](docs/artikel/artikel_en.md) — 人机协作的旅程
- 🇨🇳 [中文](docs/artikel/artikel_cn.md) — 人机协作编程的故事 *(翻译 | translated)*

这篇文章记录了这段旅程、将 AI 视为共同作者的理念，以及沿途的技术决策。

---

## 📖 代码示例

### 尾调用优化

```lisp
; 得益于 TCO，此代码在常量栈空间中运行
(defun even? (n)
  (if (= n 0)
      t
      (odd? (- n 1))))

(defun odd? (n)
  (if (= n 0)
      ()
      (even? (- n 1))))

(even? 1000000)  ; => t（无栈溢出！）
```

### 宏系统

`when` 其实已经是标准库自带的宏——这里从零重新定义它，只是作为
`defmacro`/`gensym`/准引用的教学示例，并不是说它缺失：

```lisp
; 定义 when 宏（标准库已内置，这里仅作示例）
(defmacro when (condition . body)
  `(if ,condition
       (begin ,@body)
       ()))

; 展开查看生成的代码
(macroexpand '(when (> x 0) (print "正数")))
; => (if (> x 0) (begin (print "正数")) ())

; 使用宏
(when (> x 0)
  (println "x 是正数")
  (set! x (- x 1)))
```

### 并发编程

```lisp
; 使用 parfunc 并行执行
(parfunc results
  (* 6 7)
  (+ 100 23)
  (string-length "你好, 世界!"))

results  ; => (42 123 7)

; 通道通信
(define ch (chan-make))

(define r (spawn (lambda () (+ 1 2))))
(chan-select (list ch r) :timeout 1)  ; => (values (:ok 3) t 1)
(chan-recv ch :timeout 0.1)   ; => 0.1 秒后 (values nil nil)
```

### AI 集成

```lisp
; 查询 LLM
(sigo "用一句话解释递归" "claude-h")
; => "递归是一种编程技术，函数调用自身来解决问题..."

; 自我扩展：AI 编写代码，GoLisp 执行
(eval (read (sigo
  "只输出 Lisp 代码：(defun fib (n) ...)"
  "claude-h")))

(fib 20)  ; => 6765

; 带 Token、费用和耗时的响应（哈希表）
(let ((r (sigo* "2+2 等于几？" "claude-h")))
  (list (gethash "text" r) (gethash "cost-usd" r) (gethash "elapsed" r)))

; 带自定义超时的自由请求
(let ((h (make-hash-table :test 'equal)))
  (puthash "model" h "claude-h")
  (puthash "messages" h (list (json-parse "{\"role\":\"user\",\"content\":\"2+2?\"}")))
  (puthash "timeout" h 300)
  (gethash "elapsed" (sigo-request h)))

; 大量并行调用，但同时最多 4 个
(pool-map 4 (lambda (q) (sigo q)) questions)
; => 按顺序返回答案，失败处为 (:error "文本")
```

**注意：** `sigo*` 和 `sigo-usage` 返回哈希表，不再是关联列表。

### 遗传算法

```lisp
; 进化最大化 1 的数量的位串
(define ga (ga-create 'bit1 10 20 (lambda (g) (apply + g))))
(ga-init ga)
(ga-calc ga)
(ga-result ga)  ; => 排序后的适应度分数

; 完整生命周期：init → calc → cross → select → mutate
(define ga2 (ga-create 'bit8 5 8 (lambda (g) (apply + g))))
(ga-init ga2)
(ga-calc ga2)
(ga-cross ga2 2)
(ga-select ga2 4)
(ga-mut ga2 0.1)
(ga-result ga2)
```

### PostgreSQL 数据库

```lisp
; 连接 PostgreSQL
(define conn (pg-connect "host=localhost port=5432 user=postgres dbname=mydb sslmode=disable"))

; 带参数的查询
(define users (pg-query conn "SELECT * FROM users WHERE id = $1" 42))
; => (((id . 42) (name . "Alice") (email . "alice@example.com")))

; 访问结果
(define user (car users))
(cdr (assoc "name" user))  ; => "Alice"

; 执行 INSERT/UPDATE/DELETE
(define affected (pg-exec conn "INSERT INTO users (name) VALUES ($1)" "Bob"))
; => 1

; 关闭连接
(pg-close conn)
```

### 错误处理

golisp2 使用 `trap`（类似 CL 的条件处理器）来捕获错误。`catch`/`throw`
是另一回事——CL 风格的基于标签的非局部跳转，不是错误处理机制（见下文）。

```lisp
(trap
  (/ 1 0)  ; 此处会出错
  (lambda (e)
    (println "捕获错误:" e)))
; => "捕获错误: /: Division durch 0"

; ignore-errors：简写形式，出错时返回 ()，而不是处理器的返回值
(ignore-errors (/ 1 0))
; => ()

; catch/throw：CL 风格的基于标签的非局部跳转，不是错误处理
(catch 'done
  (dotimes (i 10)
    (if (= i 5) (throw 'done i)))
  "never reached")
; => 5
```

### 运行外部程序

```lisp
; 直接运行程序（不经过 shell）并捕获输出
(exec "echo" param: "hello" stdout: out exitcd: cd)
out   ; => "hello\n"
cd    ; => 0

; 多个参数、stderr 和非零退出码
(exec "sh" param: "-c" param: "echo err >&2; exit 1"
      stdout: out stderr: err exitcd: cd)
err   ; => "err\n"
cd    ; => 1     ; 非零退出码不是 Lisp 错误

; 向程序提供 stdin
(exec "cat" stdin: "hello world" stdout: out exitcd: cd)
out   ; => "hello world"

; 技术性失败（程序未找到、超时）返回 nil 并将 exitcd 置为 -1
(exec "/no/such/program" stdout: out exitcd: cd)
; => nil
cd   ; => -1
```

默认超时：60 秒。

---

## 📚 库搜索路径

GoLisp 的 `load` 函数通过定义的搜索路径列表查找库，类似于 Python 的 `sys.path` 或 shell 的 `PATH` 变量。

### 搜索顺序

当您调用 `(load "filename.lisp")` 时，GoLisp 按以下顺序搜索：

1. **绝对路径** — 直接使用，不再继续搜索
2. **项目** — `set-working-directory`（如已设置），然后是当前目录
3. **`GOLISP_PATH`** — 自己的目录，冒号分隔，从左到右
4. **`/usr/local/lib/golisp2`** — 本地安装的库
5. **`/usr/lib/golisp2`** — 软件包提供的库

`load-system`、`defined-in` 和 `get-file-path` 的搜索方式相同。其他文件函数
（`file-read`、`file-exists?`、`directory-files` 等）以及主程序 `golisp2 文件.lisp`
只使用第 1 和第 2 步。库读取自己的数据：`(file-read (get-file-path "name/data.txt"))`。

`GOLISP_PATH` 每个进程只读取一次；修改后需重启才生效。

### 安装自带的库

```bash
./installLib.sh                  # 将 test-framework.lisp 和 konstanten.lisp 复制到 /usr/local/lib/golisp2
./installLib.sh ~/mylisp         # 或复制到自己的目录（然后设置 GOLISP_PATH）
```

### 示例

```lisp
; 先从项目加载，否则从库目录加载
(load "test-framework.lisp")

; 拥有独立目录的库的一部分：始终带上目录名
(load "name/part.lisp")

; 绝对路径照常工作
(load "/home/user/projects/common/stdlib.lisp")
```

### 设置自定义路径

```bash
# 自己的库目录，优先于已安装的库
export GOLISP_PATH=/opt/mylisp:/home/user/mylisp

./build/golisp2 -e '(load "mylib.lisp")'  # 也搜索 GOLISP_PATH
```

### 项目结构示例

```
my-project/                 # 从这里启动
├── main.lisp               # 入口点: (load "src/utils.lisp")
├── src/
│   └── utils.lisp
└── tests/
    └── test-main.lisp      # 从库目录 (load "test-framework.lisp")
```

---

## 🛠️ 语言参考

### 特殊形式

| 形式 | 说明 |
|------|------|
| `define`、`set!` | 变量定义和赋值 |
| `defun`、`lambda` | 函数定义 |
| `defmacro` | 宏定义 |
| `if`、`cond` | 条件求值 |
| `let`、`let*` | 局部绑定（并行 / 顺序） |
| `begin` | 顺序表达式 |
| `while`、`do` | 循环 |
| `quote`、`quasiquote` | 代码即数据 |
| `eval` | 动态求值 |
| `trap` | 错误处理（类似 CL 的条件处理器） |
| `catch`、`throw` | 基于标签的非局部跳转（CL） |
| `exec` | 运行外部程序，捕获 stdout/stderr/退出码 |
| `parfunc` | 并行执行 |
| `block`、`return-from` | 非局部退出 |
| `flet`、`labels` | 局部函数 |
| `multiple-value-bind`、`multiple-value-list`、`nth-value` | 多返回值（CL） |

### 内置函数

| 类别 | 函数 |
|------|------|
| **算术运算** | `+`、`-`、`*`、`/`、`sqrt` |
| **比较运算** | `=`、`<`、`>`、`>=`、`<=`、`equal?` |
| **列表操作** | `car`、`cdr`、`cons`、`list`、`atom`、`null`、`apply`、`mapcar`、`sort` |
| **广义赋值（Place）** | `setf` —— 变量、`car`/`cdr`/`nth`/`cadr`…（像 CL 一样原地修改 cons 单元，可嵌套）、`gethash`、结构体访问器；`rplaca`、`rplacd`、`nconc`、`nthcdr` |
| **结构体与 CLOS-lite** | `defstruct`、`defgeneric`、`defmethod` |
| **哈希表** | `make-hash-table`、`gethash`、`puthash`、`remhash`、`clrhash`、`hash-table-count`、`hash-table-p`、`maphash` |
| **向量** | `make-array`、`vector`、`aref`、`aset`、`vector-push-extend` |
| **条件系统** | `define-condition`、`handler-case`、`signal` |
| **字符串操作** | `string-length`、`string-append`、`substring`、`string-upcase`、`string-downcase`、`string->number`、`number->string`、`string-split`、`string-join`、`string-find`、`string-contains`、`regex-match`、`regex-find`、`regex-find-all`、`regex-replace`、`regex-split` |
| **JSON** | `json-parse`、`json-encode` |
| **时间** | `now`、`format-time`、`get-universal-time`、`sleep` |
| **类型** | `type-of`、`typep`、`typecase`、`etypecase`、`check-type`、`deftype`、`subtypep` |
| **输入输出** | `print`、`println`、`read`、`load`（带搜索路径）、`exec`、`shell-output` |
| **文件操作** | `file-write`、`file-append`、`file-read`、`file-exists?`、`file-delete`、`directory-files` |
| **大文件** | `find-bigfile`、`sort-bigfile`、`merge-bigfiles`、`insert-bigfile`、`delete-bigfile` |
| **并发** | `parfunc`、`spawn`、`chan-make`、`chan-send`、`chan-recv`、`chan-try-recv`、`chan-try-send`、`chan-close`、`chan-closed?`、`chan-select`、`lock-make`、`pool-map` |
| **AI** | `sigo`、`sigo*`、`sigo-request`、`sigo-models`、`sigo-host`、`sigo-usage`、`sigo-usage-reset`、`sigo-system-prompt`、`sigo-reference`、`sigo-costs`、`sigo-budget`、`sigo-model-info` |
| **遗传算法** | `ga-create`、`ga-init`、`ga-cross`、`ga-calc`、`ga-select`、`ga-result`、`ga-mut`、`ga-print`、`ga?` |
| **PostgreSQL** | `pg-connect`、`pg-query`、`pg-exec`、`pg-close` |
| **Web 桥接** | `webserv`、`http-serve`、`http-static`、`http-upload`、`http-port`、`http-wait`、`http-stop`、`browser-open`、`ws-export`、`ws-unexport`、`ws-emit`、`ws-emit-to`、`ws-eval`、`ws-call`、`ws-clients` |
| **元编程** | `gensym`、`macroexpand`、`error`、`documentation`、`env-symbols` |

由解释器生成的完整列表见 [`docs/referenz-generiert.md`](docs/referenz-generiert.md)。

---

## 🏗️ 架构设计

```
┌─────────────────────────────────────────┐
│  CLI (stdin/flag/file) → REPL / Scripts │
├─────────────────────────────────────────┤
│  Reader → Eval → Primitives → sigoREST  │
│     ↓       ↓        ↓                  │
│   Parser   TCO    Goroutines            │
│     ↓       ↓        ↓                  │
│   Macros  Envs   Channels/Locks         │
└─────────────────────────────────────────┘
```

- **Reader**：递归下降解析器，完整 Unicode 支持
- **Eval**：基于跳板的 TCO、宏展开、特殊形式
- **Env**：词法绑定的层次化变量作用域
- **Types**：`Cell` 结构体，包含 `LispType`（ATOM、NUMBER、STRING、LIST、LAMBDA、FUNC、MACRO、NIL、MVALUES、HASHTABLE、SYMMACRO、FOREIGN、VECTOR）

---

## 🤝 设计理念

> *"代码 = 数据 + AI = 自我扩展系统"*
> — Gerhard & Claude

GoLisp 基于半人马概念构建：人类作为元决策者，AI 作为专家。该语言的设计理念是：

1. **连接主义**：桥接 Go 的高效性、Lisp 的优雅性和 AI 的强大能力
2. **自我扩展**：GoLisp 可以查询 LLM 生成自己的代码
3. **集成能力**：多个 AI 并行工作，由用户进行综合

---

## 📚 文档

- [`README.md`](README.md) — 德文项目说明
- [`README_en.md`](README_en.md) — 英文项目说明
- [`BESCHREIBUNG.md`](BESCHREIBUNG.md) — 完整语言参考（德文）
- [`RETROSPECTIVE.md.d/`](RETROSPECTIVE.md.d/) — 开发历程与见解
- [`CLAUDE.md`](CLAUDE.md) — 项目规范与架构
- [`docs/sigo.md`](docs/sigo.md) — sigoREST 集成：前导说明、`sigo-request`、费用（德文）
- [`docs/referenz-generiert.md`](docs/referenz-generiert.md) — 函数参考，由 `(env-symbols)` 生成

---

## 🔧 系统要求

- Go 1.27.5 或更高版本
- 可选：[sigoREST](https://github.com/gerhardquell/sigoREST) 服务器（用于 AI 功能）——没有它时 `(sigo …)` 报错，其余功能照常
- 可选：PostgreSQL（用于数据库功能）
- 可选：[`rg`](https://github.com/BurntSushi/ripgrep)（用于 `find-bigfile`）、GNU `sort`（用于 `sort-bigfile` 和 `merge-bigfiles`）

---

## 📜 许可证

Unlicense（公共领域）— 详见 [LICENSE](LICENSE) 文件。不受任何限制：使用、修改、销售、分发均可，无需署名。

源文件头部的 “Copyright: 2026 Gerhard Quell” 仅表明作者身份；按 Unlicense 使用仍然完全自由。编译出的二进制文件包含采用 MIT 和 BSD 许可证的第三方库——其许可证文本见 [THIRD_PARTY.md](docs/THIRD_PARTY.md)，分发构建产物时须一并附上。

贡献的代码同样进入公共领域（Unlicense）——提交 Pull Request 即表示你同意这一点。

---

## 🙏 致谢

由 **Gerhard Quell** 与 **Claude Sonnet 4.6** 共同创作，此后与 **Claude Opus 5.5** 等继续发展——所有参与者见 [AUTHORS.md](AUTHORS.md)。

*2026年2月 — 一个浮出水面的潜艇项目。*
