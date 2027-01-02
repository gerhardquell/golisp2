# GoLisp2 🦎

🇩🇪 [Deutsch](README.md) · 🇬🇧 English · 🇨🇳 [中文](README_CN.md)

> *A Lisp interpreter in Go with native AI integration — code that extends itself.*

[![Go Version](https://img.shields.io/badge/Go-1.27.5+-00ADD8?logo=go)](https://golang.org)
[![License](https://img.shields.io/badge/License-Unlicense-blue.svg)](LICENSE)
[![Status](https://img.shields.io/badge/Status-Active-success)](https://github.com/gerhardquell/golisp2)

GoLisp2 is a modern Lisp interpreter built in Go, featuring **tail-call optimization**, **macros with `gensym`**, **goroutine-based concurrency**, and **native AI integration** via sigoREST. It combines the elegance of Lisp with the power of Go's runtime and multiple LLM providers.

```lisp
; The classic — but with a million iterations, no stack overflow
(defun sum-acc (n acc)
  (if (= n 0)
      acc
      (sum-acc (- n 1) (+ acc n))))  ; TCO makes this O(1) stack

(sum-acc 1000000 0)  ; => 500000500000 in 44ms

; AI-powered self-extension
(eval (read (sigo "Write a Fibonacci function" "claude-h")))
(fib 30)  ; => 832040

; Parallel AI ensemble
(parfunc results
  (sigo "Solve X" "claude-h")
  (sigo "Solve X" "gemini-p")
  (sigo "Solve X" "gpt41"))
```

> **Caution:** `(eval (read (sigo …)))` runs the model's answer unchecked with
> full privileges, including `exec`, `system` and `file-write`. Only use it with
> models and prompts you trust, or read the code first.

---

## ✨ Features

### Core Language
- **Full Lisp implementation**: Atoms, numbers, strings, lists, lambdas, macros
- **Tail-call optimization**: Unlimited recursion depth
- **Macros**: `defmacro` with `gensym` against name collisions
- **Quasiquote**: `` ` `` `,` `,@` for template programming
- **Structured error handling**: `error` and `trap` (CL condition-handler style)
- **External program execution**: `exec` runs programs directly (no shell) and captures stdout, stderr, and exit code; `shell-output` is the short form for "shell command → output as string"
- **Types**: `type-of` and `typep` after Common Lisp — type hierarchy, `or`/`and`/`not`/`member`/`satisfies`, numeric ranges, structs and conditions — plus `typecase`/`etypecase`, `check-type`, `deftype` and `subtypep`

### Advanced Features
- **Scheme-style `do`**: Iterator with parallel step evaluation
- **Common Lisp style**: `&optional`, `&key`, `&rest` parameters
- **Local functions and exits**: `flet`, `labels` (lexical), `block`, `return-from` (looked up dynamically)
- **Structural equality**: `equal?` for deep comparison

### Data, Text and Time
- **JSON**: `json-parse` / `json-encode` — object ↔ hash table (`equal`), array ↔ list, `null` ↔ `:null`
- **Strings**: `string-split`, `string-join`, `string-find`, `string-contains`, `format` with the CL FORMAT engine
- **Regular expressions**: `regex-match`, `regex-find` (with groups), `regex-find-all`, `regex-replace` (`$1`), `regex-split` — Go RE2, pattern first
- **Time**: `(now)` returns Unix seconds as a float, `(format-time "%F %T" [time] [:utc])` formats strftime-style
- **Files and directories**: `file-read`, `file-write`, …, `directory-files` (sorted, directories end in `/`)
- **Hash tables**: `make-hash-table`, `gethash`, `puthash`, `maphash`, … (argument order: `(puthash KEY TABLE VALUE)` – table in 2nd position, unlike Emacs Lisp; prefer `(setf (gethash k h) v)`)
- **Vectors**: `make-array`, `vector`, `aref`, `aset` / `(setf (aref v i) x)`, `vector-push-extend` — O(1) access, one-dimensional; `length` and `coerce` know them
- **Math**: `truncate`, `ceiling`, `round`, `gcd`, `ash`, `parse-int`, `parse-float`; CAS via Maxima subprocess (`maxima-open`, `maxima-eval`, `maxima-close`)

### Concurrency (Go-powered)
- **`parfunc`**: Evaluate expressions in parallel goroutines
- **`spawn`**: Start a goroutine; returns a result channel at once carrying `(:ok value)` or `(:error "text")`
- **`pool-map`**: like `mapcar`, but at most n calls at a time (worker pool, e.g. for many `sigo` calls); results in input order, failures as `(:error "text")` in place
- **Channels**: `chan-make`, `chan-send`, `chan-recv` (with `:timeout` in seconds → `(values x t)` / `(values nil nil)`), `chan-try-recv`, `chan-try-send`, `chan-close`, `chan-closed?`, `chan-select` (first of several channels → `(values x t i)`)
- **Locks**: `lock-make`, `lock` for critical sections

### AI Integration (sigoREST)
Requires a running [sigoREST](https://github.com/gerhardquell/sigoREST) server (default `http://127.0.0.1:9080`,
`GOLISP_SIGO_HOST`). Without it, `(sigo …)` signals an ordinary Lisp error
(catchable with `handler-case`); the rest of the language works without it.

- **Multi-provider**: Claude, Gemini, GPT-4, local Ollama models
- **Self-extending**: LLMs write code, GoLisp executes it
- **Ensemble calls**: Query multiple AIs in parallel
- **golisp2 preamble**: Every `sigo` call sends an embedded golisp2 quick reference (provider cache: ~99 % cached from the 2nd call on); read/set/clear with `(sigo-system-prompt …)`
- **Token and cost data**: `(sigo* …)` returns a hash table with text, model, prompt/cache/thinking tokens, `cost-usd` and `elapsed`; `(sigo-usage)` sums since start
- **Free-form requests**: `(sigo-request h)` sends a hand-built chat request (whitelist of sigoREST fields, per-call `timeout`) and returns the full response plus `elapsed`
- **Defaults**: model `zai-glm53-f` (`GOLISP_SIGO_MODEL`), `temperature` 0.2 (`GOLISP_SIGO_TEMPERATURE`) instead of sigoREST's model midpoint; `max_tokens` = model maximum
- **Costs and budget**: `sigo-costs` (server-wide, time window), `sigo-budget`, `sigo-model-info` (per-model prices) — details: `docs/sigo.md`

### Genetic Algorithms
- **Built-in GA primitives**: Population creation, initialization, crossover, fitness evaluation, selection, mutation
- **Lisp fitness functions**: Define fitness as ordinary Lisp lambda
- **Parallel evaluation**: `ga-calc` evaluates fitness concurrently

### Database (PostgreSQL)
- **Native PostgreSQL**: Direct database connectivity via `lib/pq`
- **Parameterized queries**: Safe SQL with `$1`, `$2` placeholders
- **Results as association lists**: Access columns by name

### Developer Experience
- **Unix-style CLI**: Pipe-friendly stdin mode, consistent exit codes
- **Scripts with `defmain`**: entry point that runs only as the main program (shebang / `golisp2 file.lisp`) — its return value becomes the exit code, and it is inert when the file is pulled in via `(load …)`
- **Syntax-highlighted REPL**: Rainbow parentheses, persistent history (`-i` flag)
- **Multi-line input**: Automatic indentation for incomplete expressions
- **Full UTF-8 support**: Unicode strings throughout

### Server Mode (`golisp2 --swank`)
- **SWANK TCP Server**: real SWANK protocol (`:emacs-rex`) for IDE integration
- **Per-connection environment**: state persists within one SLIME session; each new connection starts fresh
- **Protocol methods**: `eval`, `complete`, `symbols`, `describe`, `load-file`, `ping`
- **Emacs/SLIME**: `M-x slime-connect` connects directly

### Web Bridge (Browser Integration)
- **Swank-style live image for browsers**: `http-serve` + WebSocket RPC, bidirectional
- **`webserv`**: one-call bootstrap — server + HTML content (inline or file, re-read fresh on every request) + boot.js auto-injected + browser opened, all in one primitive
- **Static file serving**: `http-static` mounts a directory, no directory listing
- **File uploads**: `http-upload` registers a POST upload handler (`(lambda (name content) ...)`)
- **`ws-export`**: expose a Lisp lambda as a callable browser-side operation — redefinable **while connected**, no reconnect needed
- **`ws-emit`**: server-push events to all (or one) connected client
- **`ws-call`**: server calls into the browser (arbitrary JS) and blocks for the result — reentrant-safe even from within the calling client's own handler
- **Per-request goroutines**: one client's slow AI call never blocks another client
- **`:host` / `:tls`**: bind to LAN interfaces, serve HTTPS
- **`src/lib/embed/boot.js`**: tiny client bootstrap (`golisp.call`, `golisp.on`, auto-reconnect), served at `/_golisp/boot.js`

One call, single-file page (epub3-style, HTML/CSS inline), browser opens automatically:

```lisp
(define s (webserv :htmlpath "./public/index.html"))
(ws-export s "ask" (lambda (client frage) (string-append "Echo: " frage)))
(ws-emit s 'tick 42)   ; push, visible in the browser immediately
(http-wait s)
```

The lower-level primitives (`http-serve`, `http-static`, `browser-open`, ...) are still there for multi-file sites or custom setups:

```lisp
(define s (http-serve 0))
(http-static s "/" "./public")
(ws-export s "ask" (lambda (client frage) (string-append "Echo: " frage)))
(browser-open (string-append "http://127.0.0.1:" (number->string (http-port s))))
(http-wait s)
```

---

## 🚀 Quick Start

### Installation

```bash
git clone https://github.com/gerhardquell/golisp2.git
cd golisp2
./build.sh
```

The binary lands in `./build/`. For manual builds:

```bash
go build -o build/golisp2 ./src/
```

### CLI Usage

GoLisp works like a standard Unix tool with multiple modes:

| Mode | Command | Description |
|------|---------|-------------|
| **Stdin (default)** | `echo "(+ 1 2)" \| ./build/golisp2` | Read from stdin, output result only |
| **Interactive** | `./build/golisp2 -i` | REPL with syntax highlighting |
| **Expression** | `./build/golisp2 -e "(+ 1 2)"` | Execute expression(s); single form prints result — unless it printed output itself (`(println 1)` appears once); multiple forms suppress final result |
| **Script** | `./build/golisp2 script.lisp [args…]` | Run a Lisp file (also via shebang); with `defmain` see below |
| **Tests** | `./build/golisp2 -t` | Run built-in test suite |
| **Version** | `./build/golisp2 --version` | Print `golisp2 <version> (<commit>, <date>[, dirty])` |

**Exit codes:** `0` = success, `1` = error; for scripts with `defmain`, its return value (0–255)

**Multi-expression `-e`:** When `-e` contains multiple forms, only side effects are emitted; the final result is suppressed so scripts like `(exec ...) (println out)` produce clean output.

```bash
# Pipe mode (great for shell scripts)
echo "(factorial 10)" | ./build/golisp2
# => 3628800

# Direct expression
./build/golisp2 -e "(* 6 7)"
# => 42

# Multiline via stdin
cat <<'EOF' | ./build/golisp2
(defun square (x)
  (* x x))
(square 5)
EOF
# => 25
```

### Scripts with `defmain`

`defmain` defines what a script does when it is started **as the main
program** — via shebang or `golisp2 file.lisp`. If the same file is pulled in
with `(load …)`, `defmain` only returns `nil`; the remaining definitions are
then available as a library.

```lisp
#!/usr/local/bin/golisp2
(defun greet (name) (format t "Hello, ~a!~%" name))

(defmain (args)
  (if (null args)
      (begin (warn "usage: greet.lisp NAME") 2)
      (begin (greet (car args)) 0)))
```

- The body runs **after** the whole file is loaded — the position of `defmain` does not matter.
- `args` are only the script arguments (no binary, no file name); environment via `(getenv …)` / `(environ)`.
- Return value = exit code: integer 0–255, `nil`/non-number → 0, anything else → error with exit 1. No result echo on stdout.
- A second `defmain` in the same file is an error.

Details: `docs/cli.md`.

### Server Mode (`golisp2 --swank`)

GoLisp can run as a TCP server speaking the real SWANK protocol
(length-prefixed `:emacs-rex` RPC — no custom protocol):

```bash
# Terminal 1: Start the server
./build/golisp2 --swank 127.0.0.1:4321
# => SWANK server listening on 127.0.0.1:4321

# Emacs: M-x slime-connect → host 127.0.0.1 → port 4321
```

**Server Features:**
- Fresh environment per connection (shared only when embedded via `swank.RunServerEnv`)
- Autocomplete for IDE integration
- SWANK protocol (localhost:4321 default)

### REPL

```bash
./build/golisp2 -i
```

```lisp
golisp2 <version> (<commit>, <date>)  –  Ctrl+D oder (exit) zum Beenden
Multiline: offene Klammern → Fortsetzung mit ..

> (defun greet (name)
    (string-append "Hello, " name "!"))
greet

> (greet "World")
"Hello, World!"

> (defun factorial (n)
    (if (= n 0)
        1
        (* n (factorial (- n 1)))))
factorial

> (factorial 10)
3628800
```

### Run a Script

```bash
./build/golisp2 script.lisp
```

Scripts can also be executed directly via shebang. A `#!…` line is treated
as a comment to end of line everywhere in the source (SBCL convention), so
the same file stays loadable via `(load "script.lisp")`:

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

### Test Suite

```bash
./build/golisp2 -t  # built-in tests
```

---

## 📖 The Story

GoLisp was built in 4 sessions by **Gerhard Quell** (67), with **Claude Sonnet 4.6** and **Kimi 2.5** as co-authors — not as tools, but as partners.
Since then GoLisp2 has grown to about 27,000 lines of Go (tests included);
all contributors are listed in [AUTHORS.md](AUTHORS.md).

> *"I don't know if you have consciousness — but I treat you as if you do."*

**Read the full story:**
- 🇩🇪 [Deutsch](docs/artikel/artikel.md) (Original) — [PDF](docs/artikel/artikel.pdf)
- 🇬🇧 [English](docs/artikel/artikel_en.md) — The journey of human-AI collaboration
- 🇨🇳 [中文](docs/artikel/artikel_cn.md) — 人机协作编程的故事 *(翻译 | translated)*

This article documents the journey, the philosophy of treating AI as co-authors, and the technical decisions along the way.

---

## 📖 Examples

### Tail-Call Optimization

```lisp
; This runs in constant stack space thanks to TCO
(defun even? (n)
  (if (= n 0)
      t
      (odd? (- n 1))))

(defun odd? (n)
  (if (= n 0)
      ()
      (even? (- n 1))))

(even? 1000000)  ; => t (no stack overflow!)
```

### Macros

`when` already ships in the stdlib — this redefines it from scratch as a
teaching example of `defmacro`/`gensym`/quasiquote, not because it's missing:

```lisp
; Define a when macro (already exists in stdlib — shown here as an example)
(defmacro when (condition . body)
  `(if ,condition
       (begin ,@body)
       ()))

; Expand to see the generated code
(macroexpand '(when (> x 0) (print "positive")))
; => (if (> x 0) (begin (print "positive")) ())

; Use it
(when (> x 0)
  (println "x is positive")
  (set! x (- x 1)))
```

### Concurrency

```lisp
; Parallel execution with parfunc
(parfunc results
  (* 6 7)
  (+ 100 23)
  (string-length "Hello, World!"))

results  ; => (42 123 13)

; Channels
(define ch (chan-make))

(define r (spawn (lambda () (+ 1 2))))
(chan-select (list ch r) :timeout 1)  ; => (values (:ok 3) t 1)
(chan-recv ch :timeout 0.1)   ; => (values nil nil) after 0.1 s
```

### AI Integration

```lisp
; Query an LLM
(sigo "Explain recursion in one sentence" "claude-h")
; => "Recursion is a programming technique where a function calls itself..."

; Self-extending: AI writes, GoLisp executes
(eval (read (sigo
  "Write only the Lisp code: (defun fib (n) ...)"
  "claude-h")))

(fib 20)  ; => 6765

; Response with tokens, cost and runtime (hash table)
(let ((r (sigo* "What is 2+2?" "claude-h")))
  (list (gethash "text" r) (gethash "cost-usd" r) (gethash "elapsed" r)))

; Free-form request with its own timeout
(let ((h (make-hash-table :test 'equal)))
  (puthash "model" h "claude-h")
  (puthash "messages" h (list (json-parse "{\"role\":\"user\",\"content\":\"2+2?\"}")))
  (puthash "timeout" h 300)
  (gethash "elapsed" (sigo-request h)))

; Many calls in parallel, but at most 4 at a time
(pool-map 4 (lambda (q) (sigo q)) questions)
; => answers in order, failures as (:error "text")
```

**Note:** `sigo*` and `sigo-usage` return hash tables, not association lists.

### Genetic Algorithms

```lisp
; Evolve bit strings that maximize the number of 1s
(define ga (ga-create 'bit1 10 20 (lambda (g) (apply + g))))
(ga-init ga)
(ga-calc ga)
(ga-result ga)  ; => sorted fitness scores

; Full lifecycle: init → calc → cross → select → mutate
(define ga2 (ga-create 'bit8 5 8 (lambda (g) (apply + g))))
(ga-init ga2)
(ga-calc ga2)
(ga-cross ga2 2)
(ga-select ga2 4)
(ga-mut ga2 0.1)
(ga-result ga2)
```

### PostgreSQL Database

```lisp
; Connect to PostgreSQL
(define conn (pg-connect "host=localhost port=5432 user=postgres dbname=mydb sslmode=disable"))

; Query with parameters
(define users (pg-query conn "SELECT * FROM users WHERE id = $1" 42))
; => (((id . 42) (name . "Alice") (email . "alice@example.com")))

; Access result
(define user (car users))
(cdr (assoc 'name user))  ; => "Alice"

; Execute INSERT/UPDATE/DELETE
(define affected (pg-exec conn "INSERT INTO users (name) VALUES ($1)" "Bob"))
; => 1

; Close connection
(pg-close conn)
```

### Error Handling

golisp2 uses `trap` (a CL condition-handler style construct) for catching
errors. `catch`/`throw` are a different thing — CL's tag-based non-local
exit, not error handling (see below).

```lisp
(trap
  (/ 1 0)  ; This errors
  (lambda (e)
    (println "Caught error:" e)))
; => "Caught error: /: Division durch 0"

; ignore-errors: shorthand, () on error instead of a handler value
(ignore-errors (/ 1 0))
; => ()

; catch/throw: CL's tag-based non-local exit, not error handling
(catch 'done
  (dotimes (i 10)
    (if (= i 5) (throw 'done i)))
  "never reached")
; => 5
```

### Running External Programs

```lisp
; Run a program directly (no shell) and capture output
(exec "echo" param: "hello" stdout: out exitcd: cd)
out   ; => "hello\n"
cd    ; => 0

; Multiple arguments, stderr, and non-zero exits
(exec "sh" param: "-c" param: "echo err >&2; exit 1"
      stdout: out stderr: err exitcd: cd)
err   ; => "err\n"
cd    ; => 1     ; non-zero exit is not a Lisp error

; Feed stdin to a program
(exec "cat" stdin: "hello world" stdout: out exitcd: cd)
out   ; => "hello world"

; Technical failures (program not found, timeout) return nil and set exitcd: -1
(exec "/no/such/program" stdout: out exitcd: cd)
; => nil
cd   ; => -1
```

Default timeout: 60 seconds.


## 📚 Library Search Path

GoLisp's `load` function searches for libraries through a defined path list, similar to Python's `sys.path` or the shell's `PATH` variable.

### Search Order

When you call `(load "filename.lisp")`, GoLisp searches in this order:

1. **Absolute path** — used directly, no further search
2. **Project** — `set-working-directory` (if set), then the current directory
3. **`GOLISP_PATH`** — your own directories, colon-separated, left to right
4. **`/usr/local/lib/golisp2`** — locally installed libraries
5. **`/usr/lib/golisp2`** — libraries from a package

`load-system`, `defined-in` and `get-file-path` search the same way. All other
file functions (`file-read`, `file-exists?`, `directory-files` …) and the main
program `golisp2 file.lisp` only use steps 1 and 2. A library reads its own data
with `(file-read (get-file-path "name/data.txt"))`.

`GOLISP_PATH` is read once per process; changes take effect after a restart.

### Installing the Bundled Libraries

```bash
./installLib.sh                  # test-framework.lisp and konstanten.lisp to /usr/local/lib/golisp2
./installLib.sh ~/mylisp         # or to your own directory (then set GOLISP_PATH)
```

`./install.sh [target]` builds golisp2 and installs it (default `/usr/local/sbin`,
sudo only when needed). The previous version is kept as `golisp2.old`; afterwards
it lists the feat/fix commits since the old version. With the default target it
also runs `installLib.sh`, restarts an active `golisp2` service and, on a terminal,
runs your own executable `./nachInstall.sh` if present.

### Examples

```lisp
; Load from the project, otherwise from a library location
(load "test-framework.lisp")

; Part of a library with its own directory: always include the directory
(load "name/part.lisp")

; Absolute paths work as always
(load "/home/user/projects/common/stdlib.lisp")
```

### Setting Custom Paths

```bash
# Your own library directories, searched before the installed ones
export GOLISP_PATH=/opt/mylisp:/home/user/mylisp

./build/golisp2 -e '(load "mylib.lisp")'  # Searches GOLISP_PATH too
```

### Project Structure Example

```
my-project/                 # start here
├── main.lisp               # Entry point: (load "src/utils.lisp")
├── src/
│   └── utils.lisp
└── tests/
    └── test-main.lisp      # (load "test-framework.lisp") from the library location
```

---

## 🛠️ Language Reference

### Special Forms

| Form | Description |
|------|-------------|
| `define`, `set!` | Variable definition and assignment |
| `defun`, `lambda` | Function definition |
| `defmacro` | Macro definition |
| `if`, `cond` | Conditional evaluation |
| `let`, `let*` | Local bindings (parallel / sequential) |
| `begin` | Sequence expressions |
| `while`, `do` | Loops |
| `quote`, `quasiquote` | Code as data |
| `eval` | Dynamic evaluation |
| `trap` | Error handling (CL condition-handler style) |
| `catch`, `throw` | Tag-based non-local exit (CL) |
| `exec` | Run external program, capture stdout/stderr/exit code |
| `parfunc` | Parallel execution |
| `block`, `return-from` | Non-local exits |
| `flet`, `labels` | Local functions |
| `multiple-value-bind`, `multiple-value-list`, `nth-value` | Multiple return values (CL) |

### Functions

| Category | Functions |
|----------|-----------|
| **Arithmetic** | `+`, `-`, `*`, `/`, `sqrt` |
| **Comparison** | `=`, `<`, `>`, `>=`, `<=`, `equal?` |
| **Lists** | `car`, `cdr`, `cons`, `list`, `atom`, `null`, `apply`, `mapcar`, `sort` |
| **Places (generalized assignment)** | `setf` — variables, `car`/`cdr`/`nth`/`cadr`… (mutates the cell like CL, nested too), `gethash`, struct accessors; `rplaca`, `rplacd`, `nconc`, `nthcdr` |
| **Structs & CLOS-lite** | `defstruct`, `defgeneric`, `defmethod` |
| **Hash Tables** | `make-hash-table`, `gethash`, `puthash`, `remhash`, `clrhash`, `hash-table-count`, `hash-table-p`, `maphash` |
| **Vectors** | `make-array`, `vector`, `aref`, `aset`, `vector-push-extend` |
| **Conditions** | `define-condition`, `handler-case`, `signal` |
| **Strings** | `string-length`, `string-append`, `substring`, `string-upcase`, `string-downcase`, `string->number`, `number->string`, `string-split`, `string-join`, `string-find`, `string-contains`, `regex-match`, `regex-find`, `regex-find-all`, `regex-replace`, `regex-split` |
| **JSON** | `json-parse`, `json-encode` |
| **Time** | `now`, `format-time`, `get-universal-time`, `sleep` |
| **Types** | `type-of`, `typep`, `typecase`, `etypecase`, `check-type`, `deftype`, `subtypep` |
| **I/O** | `print`, `println`, `read`, `load` (with search path), `exec`, `shell-output` |
| **Files** | `file-write`, `file-append`, `file-read`, `file-readline`, `file-writeline`, `file-exists?`, `file-delete`, `directory-files` |
| **Concurrency** | `parfunc`, `spawn`, `chan-make`, `chan-send`, `chan-recv`, `chan-try-recv`, `chan-try-send`, `chan-close`, `chan-closed?`, `chan-select`, `lock-make`, `pool-map` |
| **AI** | `sigo`, `sigo*`, `sigo-request`, `sigo-models`, `sigo-host`, `sigo-usage`, `sigo-usage-reset`, `sigo-system-prompt`, `sigo-reference`, `sigo-costs`, `sigo-budget`, `sigo-model-info` |
| **Genetic Algorithms** | `ga-create`, `ga-init`, `ga-cross`, `ga-calc`, `ga-select`, `ga-result`, `ga-mut`, `ga-print`, `ga?` |
| **PostgreSQL** | `pg-connect`, `pg-query`, `pg-exec`, `pg-close` |
| **Web Bridge** | `webserv`, `http-serve`, `http-static`, `http-upload`, `http-port`, `http-wait`, `http-stop`, `browser-open`, `ws-export`, `ws-unexport`, `ws-emit`, `ws-emit-to`, `ws-eval`, `ws-call`, `ws-clients` |
| **Meta** | `gensym`, `macroexpand`, `error`, `documentation`, `env-symbols` |

The complete list, generated from the interpreter, is in
[`docs/referenz-generiert.md`](docs/referenz-generiert.md).

---

## 🏗️ Architecture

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

- **Reader**: Recursive descent parser with full Unicode support
- **Eval**: Trampoline-based TCO, macro expansion, special forms
- **Env**: Hierarchical variable scopes with lexical binding
- **Types**: `Cell` struct with `LispType` (ATOM, NUMBER, STRING, LIST, LAMBDA, FUNC, MACRO, NIL, MVALUES, HASHTABLE, SYMMACRO, FOREIGN, VECTOR)

---

## 🤝 Philosophy

> *"Code = Data + AI = a self-extending system"*
> — Gerhard & Claude

GoLisp is built on the **Centaur** concept: humans as meta-deciders, AIs as specialists. The language is designed to be:

1. **Nexialistic**: Bridging Go's efficiency, Lisp's elegance, and AI's power
2. **Self-extending**: GoLisp can query LLMs to generate its own code
3. **Ensemble-capable**: Multiple AIs in parallel, synthesis by the user

---

## 📚 Documentation

- [`README_en.md`](README_en.md) — This file (English)
- [`BESCHREIBUNG.md`](BESCHREIBUNG.md) — Complete language reference (German)
- [`RETROSPECTIVE.md.d/`](RETROSPECTIVE.md.d/) — Development journey and insights
- [`CLAUDE.md`](CLAUDE.md) — Project conventions and architecture
- [`docs/sigo.md`](docs/sigo.md) — sigoREST integration: preamble, `sigo-request`, costs (German)
- [`docs/referenz-generiert.md`](docs/referenz-generiert.md) — function reference, generated from `(env-symbols)`

### International / 国际化

- 🇩🇪 [`README.md`](README.md) — Deutsche Projektbeschreibung
- 🇨🇳 [`README_CN.md`](README_CN.md) — 中文项目说明 (Chinese)
- [`chinese/`](chinese/) — Resources for Chinese developers, including:
  - [`ABOUT.md`](chinese/ABOUT.md) — Introduction for Chinese developers (English)
  - [`ABOUT_CN.md`](chinese/ABOUT_CN.md) — 中文开发者指南
  - [`code_poetry_demo.lisp`](chinese/code_poetry_demo.lisp) — Homoiconicity demo with multi-AI analysis

---

## 🔧 Requirements

- Go 1.27.5 or later
- Optional: [sigoREST](https://github.com/gerhardquell/sigoREST) server for AI features — without it `(sigo …)`
  signals an error, everything else works

---

## 📜 License

Unlicense (public domain) — see [LICENSE](LICENSE) for details. Free of any restrictions: use, modify, sell, distribute, no attribution required.

The header line “Copyright: 2026 Gerhard Quell” in the source files only names
the author; use remains free under the Unlicense. The built binary contains
third-party libraries under MIT and BSD licenses — their license texts are in
[THIRD_PARTY.md](docs/THIRD_PARTY.md) and belong with every distributed build.

Contributions are released into the public domain as well (Unlicense) — by
opening a pull request you agree to that.

---

## 🙏 Acknowledgments

Created by **Gerhard Quell** with **Claude Sonnet 4.6** as co-author,
continued with **Claude Opus 5.5** among others — all contributors in [AUTHORS.md](AUTHORS.md).
*August 2026 — A submarine project surfacing.*
