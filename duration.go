package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// 单位换算表，键是前后缀都认的写法。
// 中文单位放在 cjk 里单独匹配，避免和英文混在一起。
var units = map[string]time.Duration{
	"ns": time.Nanosecond,
	"us": time.Microsecond,
	"µs": time.Microsecond,
	"ms": time.Millisecond,
	"s":  time.Second,
	"m":  time.Minute,
	"h":  time.Hour,
	"d":  24 * time.Hour,
	"w":  7 * 24 * time.Hour,
}

// 中文单位，单独一套，方便 "1小时30分" 这种写法。
var cjkUnits = map[string]time.Duration{
	"纳秒": time.Nanosecond,
	"微秒": time.Microsecond,
	"毫秒": time.Millisecond,
	"秒":  time.Second,
	"分":  time.Minute,
	"分钟": time.Minute,
	"时":  time.Hour,
	"小时": time.Hour,
	"天":  24 * time.Hour,
	"日":  24 * time.Hour,
	"周":  7 * 24 * time.Hour,
}

// Parse 把各种时长写法解析成 time.Duration。
// 支持：1h30m15s、90m、1.5h、1d2h、1小时30分、纯数字(当秒)。
func Parse(s string) (time.Duration, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, fmt.Errorf("空字符串没法解析成时长")
	}
	// 纯数字当秒处理，最常见也最省事。
	if d, err := strconv.ParseFloat(s, 64); err == nil {
		return time.Duration(d * float64(time.Second)), nil
	}

	// 先试中文单位。
	if d, ok, err := parseCJK(s); ok {
		return d, err
	}

	// 再试英文/符号单位。
	if d, err := parseUnits(s); err == nil {
		return d, nil
	}
	return 0, fmt.Errorf("看不懂的时长写法: %q", s)
}

// parseUnits 处理 1h30m、90m、1.5h、1d2h 这种。
// 用正则把 "数字+单位" 一段段抠出来。
var unitRe = regexp.MustCompile(`(-?\d+(?:\.\d+)?)\s*([a-zµ]+)`)

func parseUnits(s string) (time.Duration, error) {
	// 把空格去掉，这样 "1h 30m" 和 "1h30m" 同样处理。
	lower := strings.ToLower(strings.ReplaceAll(s, " ", ""))
	matches := unitRe.FindAllStringSubmatch(lower, -1)
	if len(matches) == 0 {
		return 0, fmt.Errorf("没有匹配到任何单位")
	}
	var total time.Duration
	consumed := 0
	for _, m := range matches {
		num, err := strconv.ParseFloat(m[1], 64)
		if err != nil {
			return 0, fmt.Errorf("数字解析失败: %s", m[1])
		}
		u, ok := units[m[2]]
		if !ok {
			return 0, fmt.Errorf("不认识的单位: %s", m[2])
		}
		total += time.Duration(num * float64(u))
		consumed += len(m[0])
	}
	// 要求整个字符串都被吃干净，否则说明有垃圾字符。
	if consumed != len(lower) && strings.TrimSpace(lower[consumed:]) != "" {
		return 0, fmt.Errorf("时长里混进了看不懂的内容: %q", lower[consumed:])
	}
	return total, nil
}

// parseCJK 处理中文单位，逻辑和英文版一样，只是单位表不同。
var cjkRe = regexp.MustCompile(`(-?\d+(?:\.\d+)?)\s*(纳秒|微秒|毫秒|秒|分|分钟|时|小时|天|日|周)`)

func parseCJK(s string) (time.Duration, bool, error) {
	matches := cjkRe.FindAllStringSubmatch(s, -1)
	if len(matches) == 0 {
		return 0, false, nil
	}
	var total time.Duration
	for _, m := range matches {
		num, err := strconv.ParseFloat(m[1], 64)
		if err != nil {
			return 0, true, fmt.Errorf("数字解析失败: %s", m[1])
		}
		u, ok := cjkUnits[m[2]]
		if !ok {
			return 0, true, fmt.Errorf("不认识的单位: %s", m[2])
		}
		total += time.Duration(num * float64(u))
	}
	return total, true, nil
}

// Format 输出标准的 1h30m15s 写法，0 值给 0s。
func Format(d time.Duration) string {
	if d == 0 {
		return "0s"
	}
	neg := d < 0
	if neg {
		d = -d
	}
	// Go 自己的 String 已经满足 1h30m15s，但 d 小于 1s 时它会给 500ms，
	// 这里保持原样即可。
	out := d.String()
	if neg {
		out = "-" + out
	}
	return out
}

// Human 给出中文友好描述，比如 "1小时30分5秒"。
// 只用到 时/分/秒/毫秒，避免周天太长。
func Human(d time.Duration) string {
	if d == 0 {
		return "0秒"
	}
	neg := d < 0
	if neg {
		d = -d
	}
	var parts []string
	add := func(n int64, unit string) {
		if n > 0 {
			parts = append(parts, fmt.Sprintf("%d%s", n, unit))
		}
	}
	h := int64(d / time.Hour)
	add(h, "小时")
	rem := d % time.Hour
	m := int64(rem / time.Minute)
	add(m, "分")
	rem %= time.Minute
	sec := int64(rem / time.Second)
	add(sec, "秒")
	rem %= time.Second
	if rem > 0 && len(parts) == 0 {
		// 不足一秒才露毫秒，否则太啰嗦。
		parts = append(parts, fmt.Sprintf("%d毫秒", rem/time.Millisecond))
	}
	out := strings.Join(parts, "")
	if neg {
		out = "-" + out
	}
	return out
}
