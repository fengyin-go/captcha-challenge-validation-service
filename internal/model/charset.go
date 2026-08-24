package model

import "strings"

// NormalizeCharset 去除首尾空白并按首次出现顺序去重，返回规范化字符集。
func NormalizeCharset(s string) string {
	s = strings.TrimSpace(s)
	seen := make(map[rune]bool)
	var b strings.Builder
	for _, r := range s {
		if r == ' ' || r == '\t' {
			continue
		}
		if !seen[r] {
			seen[r] = true
			b.WriteRune(r)
		}
	}
	return b.String()
}

// ValidateCharset 校验字符集合法：非空、不含重复字符。
func ValidateCharset(s string) error {
	s = strings.TrimSpace(s)
	if s == "" {
		return NewValidationError("char_set", "字符集不能为空")
	}
	seen := make(map[rune]bool)
	for _, r := range s {
		if seen[r] {
			return NewValidationError("char_set", "字符集存在重复字符")
		}
		seen[r] = true
	}
	return nil
}

// ValidateLength 校验验证码长度在合法区间内。
func ValidateLength(n int) error {
	if n <= 0 {
		return NewValidationError("length", "验证码长度必须为正数")
	}
	if n > 32 {
		return NewValidationError("length", "验证码长度不能超过 32")
	}
	return nil
}
