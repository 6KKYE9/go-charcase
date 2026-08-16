package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	mode := flag.String("mode", "upper", "转换模式: upper / lower / title / swap / toggle")
	flag.Parse()

	var m Mode
	switch *mode {
	case "lower":
		m = Lower
	case "title":
		m = Title
	case "swap":
		m = Swap
	case "toggle":
		m = Toggle
	default:
		m = Upper
	}

	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	out := Convert(string(data), m)

	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	fmt.Fprint(w, out)
	// 输入没换行结尾时补一个，方便管道接后续命令。
	if !strings.HasSuffix(out, "\n") {
		fmt.Fprintln(w)
	}
}
