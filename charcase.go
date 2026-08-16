package main

import (
	"strings"
	"unicode"
)

// Mode 决定怎么转。
type Mode int

const (
	Upper Mode = iota
	Lower
	Title
	Swap
	Toggle
)

// Convert 对一整段文本做转换。按行处理，每行独立转。
func Convert(text string, mode Mode) string {
	lines := strings.Split(text, "\n")
	for i, l := range lines {
		lines[i] = convertLine(l, mode)
	}
	return strings.Join(lines, "\n")
}

func convertLine(s string, mode Mode) string {
	switch mode {
	case Upper:
		return strings.ToUpper(s)
	case Lower:
		return strings.ToLower(s)
	case Title:
		return strings.Title(strings.ToLower(s))
	case Swap:
		return swapCase(s)
	case Toggle:
		return toggleCase(s)
	}
	return s
}

// swapCase 大写变小写、小写变大写，非字母不动。中文不受影响。
func swapCase(s string) string {
	return mapRunes(s, func(r rune) rune {
		if unicode.IsUpper(r) {
			return unicode.ToLower(r)
		}
		if unicode.IsLower(r) {
			return unicode.ToUpper(r)
		}
		return r
	})
}

// toggleCase 跟 swap 不一样：它只看首字母大小写切换整行。
// 这里做成「整行在大小写之间翻转」，跟 swap 的区别是它按词首字母。
func toggleCase(s string) string {
	if s == "" {
		return s
	}
	first := rune(s[0])
	if unicode.IsLower(first) {
		return strings.Title(s)
	}
	return strings.ToLower(s)
}

func mapRunes(s string, fn func(rune) rune) string {
	return strings.Map(fn, s)
}
