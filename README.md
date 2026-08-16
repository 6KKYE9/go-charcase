# go-charcase

改大小写这种小事，编辑器里也能做，但写到脚本里批量处理一堆文件时就得有个趁手的命令行工具。支持全大写、全小写、标题化、大小写互换：

```bash
echo "hello world" | go-charcase                 # HELLO WORLD
echo "HELLO" | go-charcase -mode lower           # hello
echo "hello world" | go-charcase -mode title     # Hello World
echo "Hello" | go-charcase -mode swap            # hELLO
echo "hello" | go-charcase -mode toggle          # Hello
```

## 用法

```bash
go-charcase [选项] < 文本
  -mode upper   转换模式：upper / lower / title / swap / toggle
```

从标准输入读，结果打到标准输出。

## 几个模式说明

- `title`：先整体转小写再每个词首字母大写，比直接 `strings.Title` 稳，不会出现 "HELLO World" 这种半吊子。
- `swap`：大写变小写、小写变大写，符号和**中文完全不动**（Go 的 `ToUpper` 对中文没影响，这点很安全）。
- `toggle`：看首字母，是小写就整个标题化，是大写就整个转小写。跟 swap 不一样，swap 是逐字符翻。

## 当库用

`Convert(text, mode)` 一次转整段，`Mode` 用 `Upper/Lower/Title/Swap/Toggle` 常量。
