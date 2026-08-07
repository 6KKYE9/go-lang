# go-lang

一个用 Go 标准库写的迷你编程语言解释器：词法分析 → 语法分析 → 树遍历求值，零依赖。

支持的特性：

- 整数、浮点数、字符串、布尔
- 变量 `let x = ...`
- 算术与比较：`+ - * / % == != < > <= >=`
- 逻辑短路：`&& || !`
- 字符串拼接与 `len()`
- `if / else` 表达式（有值）
- `while` 循环
- 一等公民函数 `fn (a, b) -> expr` 或 `fn (a) { ... }`
- 闭包（捕获外层变量）
- 递归（函数可调用自身）
- 高阶函数（函数当参数传）
- 内置：`print println len int float sqrt pow str`

## 用法

```bash
# REPL
go run .

# 执行一行
go run . -e "let f = fn(n) -> if n<=1 {1} else {n*f(n-1)}; f(5)"

# 执行脚本文件
go run . demo.gl
```

## 语法示例

```
let fact = fn(n) -> if n <= 1 { 1 } else { n * fact(n - 1) };
print(fact(10));

let makeAdder = fn(x) -> fn(y) -> x + y;
let add100 = makeAdder(100);
print(add100(23));

let i = 0;
let s = 0;
while i < 100 {
    s = s + i;
    i = i + 1;
}
print(s);
```

## 代码结构

| 文件 | 作用 |
|------|------|
| `lexer.go` | 把源码切成 token，处理注释 `#`、字符串转义 |
| `ast.go`   | 抽象语法树节点定义 |
| `parser.go`| 递归下降解析，按运算符优先级构建 AST |
| `eval.go`  | 树遍历求值，环境链做作用域，闭包用捕获环境实现 |
| `main.go`  | REPL / `-e` 单行 / 文件执行三种入口 |

## 实现说明

- 数值统一 `float64` 参与运算，整数相除结果如果是整数也保留为浮点显示（`10/4` 得 `2.5`）。
- `return` 和 `break` 用专门的信号值穿过调用栈，避免 panic 式的非局部跳转。
- 闭包就是「函数 + 定义时的环境指针」，调用时以该环境为外层新建调用环境，自然支持嵌套捕获。

## 测试

```bash
go test ./...
```

覆盖算术优先级、字符串拼接、if/while、闭包、递归、高阶函数、内置函数，以及除零/未定义变量两类错误路径。
