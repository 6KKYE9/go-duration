package main

import (
	"testing"
	"time"
)

func TestParse(t *testing.T) {
	cases := []struct {
		in   string
		want time.Duration
	}{
		{"90s", 90 * time.Second},
		{"1h30m", time.Hour + 30*time.Minute},
		{"1.5h", 90 * time.Minute},
		{"1d2h", 26 * time.Hour},
		{"500", 500 * time.Second}, // 纯数字当秒
		{"0", 0},
		{"1小时30分", time.Hour + 30*time.Minute},
		{"2天", 48 * time.Hour},
		{"1周", 7 * 24 * time.Hour},
		{"-30m", -30 * time.Minute},
		{"1h 30m", time.Hour + 30*time.Minute},
	}
	for _, c := range cases {
		got, err := Parse(c.in)
		if err != nil {
			t.Errorf("Parse(%q) 报错: %v", c.in, err)
			continue
		}
		if got != c.want {
			t.Errorf("Parse(%q) = %v, 想要 %v", c.in, got, c.want)
		}
	}
}

func TestParseBad(t *testing.T) {
	for _, in := range []string{"", "abc", "1x2y", "1h30"} {
		if _, err := Parse(in); err == nil {
			t.Errorf("Parse(%q) 应该报错却没报", in)
		}
	}
}

func TestFormat(t *testing.T) {
	cases := []struct {
		in   time.Duration
		want string
	}{
		{0, "0s"},
		{time.Hour + 30*time.Minute + 15*time.Second, "1h30m15s"},
		{-time.Hour, "-1h0m0s"},
	}
	for _, c := range cases {
		if got := Format(c.in); got != c.want {
			t.Errorf("Format(%v) = %q, 想要 %q", c.in, got, c.want)
		}
	}
}

func TestHuman(t *testing.T) {
	cases := []struct {
		in   time.Duration
		want string
	}{
		{0, "0秒"},
		{time.Hour + 30*time.Minute + 5*time.Second, "1小时30分5秒"},
		{500 * time.Millisecond, "500毫秒"},
		{-time.Hour, "-1小时"},
	}
	for _, c := range cases {
		if got := Human(c.in); got != c.want {
			t.Errorf("Human(%v) = %q, 想要 %q", c.in, got, c.want)
		}
	}
}
