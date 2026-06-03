package util

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// ToInt 将字符串转为 int，转换失败返回默认值 0
func ToInt(s string) int {
	v, _ := strconv.Atoi(s)
	return v
}

// ToIntDefault 将字符串转为 int，转换失败返回指定默认值
func ToIntDefault(s string, defaultVal int) int {
	v, err := strconv.Atoi(s)
	if err != nil {
		return defaultVal
	}
	return v
}

// ToInt64 将字符串转为 int64，转换失败返回 0
func ToInt64(s string) int64 {
	v, _ := strconv.ParseInt(s, 10, 64)
	return v
}

// ToInt64Default 将字符串转为 int64，转换失败返回指定默认值
func ToInt64Default(s string, defaultVal int64) int64 {
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return defaultVal
	}
	return v
}

// ToFloat64 将字符串转为 float64，转换失败返回 0
func ToFloat64(s string) float64 {
	v, _ := strconv.ParseFloat(s, 64)
	return v
}

// ToFloat64Default 将字符串转为 float64，转换失败返回指定默认值
func ToFloat64Default(s string, defaultVal float64) float64 {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return defaultVal
	}
	return v
}

// ToBool 将字符串转为 bool（支持 "1","true","yes","on" 等）
func ToBool(s string) bool {
	v, _ := strconv.ParseBool(s)
	return v
}

// ToString 将任意类型转为字符串
func ToString(v any) string {
	switch val := v.(type) {
	case string:
		return val
	case int:
		return strconv.Itoa(val)
	case int64:
		return strconv.FormatInt(val, 10)
	case float64:
		return strconv.FormatFloat(val, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(val)
	case nil:
		return ""
	default:
		return fmt.Sprintf("%v", val)
	}
}

// ToJSON 将对象序列化为 JSON 字符串
func ToJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return string(b)
}

// ToJSONIndent 将对象序列化为格式化的 JSON 字符串
func ToJSONIndent(v any) string {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return ""
	}
	return string(b)
}

// FromJSON 将 JSON 字符串反序列化为指定类型
func FromJSON[T any](jsonStr string) (T, error) {
	var result T
	err := json.Unmarshal([]byte(jsonStr), &result)
	return result, err
}

// StructToMap 将结构体转为 map（通过 JSON 中转）
func StructToMap(v any) (map[string]any, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var result map[string]any
	err = json.Unmarshal(b, &result)
	return result, err
}

// MapToStruct 将 map 转为结构体（通过 JSON 中转）
func MapToStruct[T any](m map[string]any) (T, error) {
	var result T
	b, err := json.Marshal(m)
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(b, &result)
	return result, err
}

// Ternary 三元表达式
func Ternary[T any](condition bool, trueVal, falseVal T) T {
	if condition {
		return trueVal
	}
	return falseVal
}

// Ptr 返回值的指针（方便取常量地址）
func Ptr[T any](v T) *T {
	return &v
}

// DerefOr 解引用指针，如果为 nil 返回默认值
func DerefOr[T any](p *T, defaultVal T) T {
	if p == nil {
		return defaultVal
	}
	return *p
}
