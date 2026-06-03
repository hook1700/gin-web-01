package util

import (
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"math/rand"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// IsEmpty 判断字符串是否为空（含空白字符串）
func IsEmpty(s string) bool {
	return strings.TrimSpace(s) == ""
}

// IsNotEmpty 判断字符串是否非空
func IsNotEmpty(s string) bool {
	return !IsEmpty(s)
}

// DefaultIfEmpty 如果字符串为空则返回默认值
func DefaultIfEmpty(s, defaultVal string) string {
	if IsEmpty(s) {
		return defaultVal
	}
	return s
}

// SubString 安全截取字符串（支持中文等多字节字符）
func SubString(s string, start, length int) string {
	runes := []rune(s)
	runeLen := len(runes)
	if start >= runeLen {
		return ""
	}
	if start < 0 {
		start = 0
	}
	end := start + length
	if end > runeLen {
		end = runeLen
	}
	return string(runes[start:end])
}

// RuneLen 获取字符串的字符长度（非字节长度）
func RuneLen(s string) int {
	return utf8.RuneCountInString(s)
}

// Reverse 反转字符串
func Reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// CamelToSnake 驼峰转下划线 (e.g., "userName" -> "user_name")
func CamelToSnake(s string) string {
	var result strings.Builder
	for i, r := range s {
		if unicode.IsUpper(r) {
			if i > 0 {
				result.WriteRune('_')
			}
			result.WriteRune(unicode.ToLower(r))
		} else {
			result.WriteRune(r)
		}
	}
	return result.String()
}

// SnakeToCamel 下划线转驼峰 (e.g., "user_name" -> "userName")
func SnakeToCamel(s string) string {
	parts := strings.Split(s, "_")
	var result strings.Builder
	for i, part := range parts {
		if len(part) == 0 {
			continue
		}
		if i == 0 {
			result.WriteString(strings.ToLower(part))
		} else {
			result.WriteString(strings.ToUpper(part[:1]) + strings.ToLower(part[1:]))
		}
	}
	return result.String()
}

// SnakeToPascal 下划线转大驼峰 (e.g., "user_name" -> "UserName")
func SnakeToPascal(s string) string {
	parts := strings.Split(s, "_")
	var result strings.Builder
	for _, part := range parts {
		if len(part) == 0 {
			continue
		}
		result.WriteString(strings.ToUpper(part[:1]) + strings.ToLower(part[1:]))
	}
	return result.String()
}

// MaskPhone 手机号脱敏 (e.g., "13812345678" -> "138****5678")
func MaskPhone(phone string) string {
	if len(phone) != 11 {
		return phone
	}
	return phone[:3] + "****" + phone[7:]
}

// MaskEmail 邮箱脱敏 (e.g., "test@example.com" -> "t***@example.com")
func MaskEmail(email string) string {
	at := strings.Index(email, "@")
	if at <= 0 {
		return email
	}
	prefix := email[:at]
	if len(prefix) <= 1 {
		return prefix + "***" + email[at:]
	}
	return prefix[:1] + "***" + email[at:]
}

// MaskIDCard 身份证号脱敏 (e.g., "110101199001011234" -> "110***********1234")
func MaskIDCard(idCard string) string {
	if len(idCard) < 7 {
		return idCard
	}
	return idCard[:3] + strings.Repeat("*", len(idCard)-7) + idCard[len(idCard)-4:]
}

// IsPhone 判断是否是合法手机号
func IsPhone(phone string) bool {
	matched, _ := regexp.MatchString(`^1[3-9]\d{9}$`, phone)
	return matched
}

// IsEmail 判断是否是合法邮箱
func IsEmail(email string) bool {
	matched, _ := regexp.MatchString(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`, email)
	return matched
}

// IsIDCard 判断是否是合法身份证号（简单校验18位）
func IsIDCard(idCard string) bool {
	matched, _ := regexp.MatchString(`^\d{17}[\dXx]$`, idCard)
	return matched
}

// MD5 计算字符串的 MD5 值
func MD5(s string) string {
	h := md5.Sum([]byte(s))
	return hex.EncodeToString(h[:])
}

// SHA256 计算字符串的 SHA256 值
func SHA256(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

// RandomString 生成指定长度的随机字符串（字母+数字）
func RandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}

// RandomNumString 生成指定长度的随机数字字符串
func RandomNumString(length int) string {
	const charset = "0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}

// TruncateWithEllipsis 截取字符串并加省略号
func TruncateWithEllipsis(s string, maxLen int) string {
	if RuneLen(s) <= maxLen {
		return s
	}
	return SubString(s, 0, maxLen) + "..."
}

// ContainsAny 判断字符串是否包含给定子串中的任意一个
func ContainsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

// ContainsAll 判断字符串是否包含所有给定子串
func ContainsAll(s string, subs ...string) bool {
	for _, sub := range subs {
		if !strings.Contains(s, sub) {
			return false
		}
	}
	return true
}

// RemoveWhitespace 移除字符串中所有空白字符
func RemoveWhitespace(s string) string {
	var result strings.Builder
	for _, r := range s {
		if !unicode.IsSpace(r) {
			result.WriteRune(r)
		}
	}
	return result.String()
}
