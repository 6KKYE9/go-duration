package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	human := flag.Bool("cn", false, "用中文友好格式输出，如 1小时30分")
	flag.Parse()

	args := flag.Args()
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "用法: duration [-cn] <1h30m / 90s / 1小时30分 ...>")
		os.Exit(2)
	}

	var input string
	if len(args) == 1 {
		input = args[0]
	} else {
		// 支持把 "1h 30m" 这种分开写的拼回来。
		input = strings.Join(args, " ")
	}

	// 也允许从管道喂进来，一行一个。
	if input == "-" {
		sc := bufio.NewScanner(os.Stdin)
		for sc.Scan() {
			handle(sc.Text(), *human)
		}
		return
	}
	handle(input, *human)
}

func handle(s string, cn bool) {
	d, err := Parse(s)
	if err != nil {
		fmt.Fprintf(os.Stderr, "解析失败: %v\n", err)
		os.Exit(1)
	}
	if cn {
		fmt.Println(Human(d))
	} else {
		fmt.Println(Format(d))
	}
}
