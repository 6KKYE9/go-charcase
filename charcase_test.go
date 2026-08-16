package main

import "testing"

func TestConvert(t *testing.T) {
	cases := []struct {
		in   string
		mode Mode
		want string
	}{
		{"hello", Upper, "HELLO"},
		{"HELLO", Lower, "hello"},
		{"hello world", Title, "Hello World"},
		{"Hello", Swap, "hELLO"},
		{"hello", Toggle, "Hello"},
		{"Hello", Toggle, "hello"},
		{"中文ABC", Upper, "中文ABC"},
	}
	for _, c := range cases {
		if got := Convert(c.in, c.mode); got != c.want {
			t.Errorf("Convert(%q,%d)=%q want %q", c.in, c.mode, got, c.want)
		}
	}
}

func TestConvertKeepsNewline(t *testing.T) {
	// 多行各自独立转换
	got := Convert("a\nb", Upper)
	if got != "A\nB" {
		t.Errorf("got %q", got)
	}
}

func TestSwapCJK(t *testing.T) {
	// 中文不应被改动
	if got := swapCase("你好Ab"); got != "你好aB" {
		t.Errorf("got %q", got)
	}
}
