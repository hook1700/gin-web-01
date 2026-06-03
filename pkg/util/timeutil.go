package util

import (
	"fmt"
	"time"
)

const (
	// 常用时间格式
	DateTimeFormat    = "2006-01-02 15:04:05"
	DateFormat        = "2006-01-02"
	TimeFormat        = "15:04:05"
	DateTimeNoSep     = "20060102150405"
	DateNoSep         = "20060102"
	DateTimeMillisFmt = "2006-01-02 15:04:05.000"
)

// 中国时区
var ChinaLocation = time.FixedZone("CST", 8*3600)

// Now 获取当前时间（中国时区）
func Now() time.Time {
	return time.Now().In(ChinaLocation)
}

// NowDateTimeStr 获取当前时间字符串 (yyyy-MM-dd HH:mm:ss)
func NowDateTimeStr() string {
	return Now().Format(DateTimeFormat)
}

// NowDateStr 获取当前日期字符串 (yyyy-MM-dd)
func NowDateStr() string {
	return Now().Format(DateFormat)
}

// NowTimeStr 获取当前时间字符串 (HH:mm:ss)
func NowTimeStr() string {
	return Now().Format(TimeFormat)
}

// NowUnix 获取当前秒级时间戳
func NowUnix() int64 {
	return Now().Unix()
}

// NowUnixMilli 获取当前毫秒级时间戳
func NowUnixMilli() int64 {
	return Now().UnixMilli()
}

// UnixToTime 秒级时间戳转 time.Time
func UnixToTime(timestamp int64) time.Time {
	return time.Unix(timestamp, 0).In(ChinaLocation)
}

// UnixMilliToTime 毫秒级时间戳转 time.Time
func UnixMilliToTime(timestampMs int64) time.Time {
	return time.UnixMilli(timestampMs).In(ChinaLocation)
}

// UnixToDateTimeStr 秒级时间戳转日期时间字符串
func UnixToDateTimeStr(timestamp int64) string {
	return UnixToTime(timestamp).Format(DateTimeFormat)
}

// UnixMilliToDateTimeStr 毫秒级时间戳转日期时间字符串
func UnixMilliToDateTimeStr(timestampMs int64) string {
	return UnixMilliToTime(timestampMs).Format(DateTimeFormat)
}

// ParseDateTime 解析日期时间字符串 (yyyy-MM-dd HH:mm:ss)
func ParseDateTime(str string) (time.Time, error) {
	return time.ParseInLocation(DateTimeFormat, str, ChinaLocation)
}

// ParseDate 解析日期字符串 (yyyy-MM-dd)
func ParseDate(str string) (time.Time, error) {
	return time.ParseInLocation(DateFormat, str, ChinaLocation)
}

// FormatTime 将时间格式化为指定格式
func FormatTime(t time.Time, layout string) string {
	return t.In(ChinaLocation).Format(layout)
}

// StartOfDay 获取指定时间的当天起始时间 00:00:00
func StartOfDay(t time.Time) time.Time {
	y, m, d := t.In(ChinaLocation).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, ChinaLocation)
}

// EndOfDay 获取指定时间的当天结束时间 23:59:59
func EndOfDay(t time.Time) time.Time {
	y, m, d := t.In(ChinaLocation).Date()
	return time.Date(y, m, d, 23, 59, 59, 999999999, ChinaLocation)
}

// DaysBetween 计算两个时间之间相差的天数（绝对值）
func DaysBetween(t1, t2 time.Time) int {
	d := t1.Sub(t2).Hours() / 24
	if d < 0 {
		d = -d
	}
	return int(d)
}

// IsToday 判断时间是否是今天
func IsToday(t time.Time) bool {
	now := Now()
	y1, m1, d1 := now.Date()
	y2, m2, d2 := t.In(ChinaLocation).Date()
	return y1 == y2 && m1 == m2 && d1 == d2
}

// IsSameDay 判断两个时间是否是同一天
func IsSameDay(t1, t2 time.Time) bool {
	y1, m1, d1 := t1.In(ChinaLocation).Date()
	y2, m2, d2 := t2.In(ChinaLocation).Date()
	return y1 == y2 && m1 == m2 && d1 == d2
}

// FormatDuration 将 time.Duration 格式化为可读字符串，如 "2小时30分15秒"
func FormatDuration(d time.Duration) string {
	if d < 0 {
		d = -d
	}
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	s := int(d.Seconds()) % 60

	if h > 0 {
		return fmt.Sprintf("%d小时%d分%d秒", h, m, s)
	}
	if m > 0 {
		return fmt.Sprintf("%d分%d秒", m, s)
	}
	return fmt.Sprintf("%d秒", s)
}

// AddDays 在指定时间上增加天数
func AddDays(t time.Time, days int) time.Time {
	return t.AddDate(0, 0, days)
}

// AddMonths 在指定时间上增加月数
func AddMonths(t time.Time, months int) time.Time {
	return t.AddDate(0, months, 0)
}
