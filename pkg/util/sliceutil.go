package util

import "sort"

// SliceUnique 切片去重（保持原有顺序）
func SliceUnique[T comparable](slice []T) []T {
	seen := make(map[T]struct{}, len(slice))
	result := make([]T, 0, len(slice))
	for _, v := range slice {
		if _, ok := seen[v]; !ok {
			seen[v] = struct{}{}
			result = append(result, v)
		}
	}
	return result
}

// SliceContains 判断切片是否包含指定元素
func SliceContains[T comparable](slice []T, item T) bool {
	for _, v := range slice {
		if v == item {
			return true
		}
	}
	return false
}

// SliceContainsAny 判断切片是否包含给定元素中的任意一个
func SliceContainsAny[T comparable](slice []T, items ...T) bool {
	set := make(map[T]struct{}, len(items))
	for _, item := range items {
		set[item] = struct{}{}
	}
	for _, v := range slice {
		if _, ok := set[v]; ok {
			return true
		}
	}
	return false
}

// SliceContainsAll 判断切片是否包含所有给定元素
func SliceContainsAll[T comparable](slice []T, items ...T) bool {
	set := make(map[T]struct{}, len(slice))
	for _, v := range slice {
		set[v] = struct{}{}
	}
	for _, item := range items {
		if _, ok := set[item]; !ok {
			return false
		}
	}
	return true
}

// SliceRemove 从切片中移除指定元素（返回新切片）
func SliceRemove[T comparable](slice []T, item T) []T {
	result := make([]T, 0, len(slice))
	for _, v := range slice {
		if v != item {
			result = append(result, v)
		}
	}
	return result
}

// SliceFilter 根据条件过滤切片
func SliceFilter[T any](slice []T, fn func(T) bool) []T {
	result := make([]T, 0, len(slice))
	for _, v := range slice {
		if fn(v) {
			result = append(result, v)
		}
	}
	return result
}

// SliceMap 对切片中的每个元素执行映射操作
func SliceMap[T any, R any](slice []T, fn func(T) R) []R {
	result := make([]R, len(slice))
	for i, v := range slice {
		result[i] = fn(v)
	}
	return result
}

// SliceReduce 对切片进行归约操作
func SliceReduce[T any, R any](slice []T, initial R, fn func(R, T) R) R {
	result := initial
	for _, v := range slice {
		result = fn(result, v)
	}
	return result
}

// SliceGroupBy 对切片进行分组
func SliceGroupBy[T any, K comparable](slice []T, fn func(T) K) map[K][]T {
	result := make(map[K][]T)
	for _, v := range slice {
		key := fn(v)
		result[key] = append(result[key], v)
	}
	return result
}

// SliceDiff 求两个切片的差集（在 a 中但不在 b 中的元素）
func SliceDiff[T comparable](a, b []T) []T {
	set := make(map[T]struct{}, len(b))
	for _, v := range b {
		set[v] = struct{}{}
	}
	result := make([]T, 0)
	for _, v := range a {
		if _, ok := set[v]; !ok {
			result = append(result, v)
		}
	}
	return result
}

// SliceIntersect 求两个切片的交集
func SliceIntersect[T comparable](a, b []T) []T {
	set := make(map[T]struct{}, len(b))
	for _, v := range b {
		set[v] = struct{}{}
	}
	result := make([]T, 0)
	for _, v := range a {
		if _, ok := set[v]; ok {
			result = append(result, v)
		}
	}
	return SliceUnique(result)
}

// SliceUnion 求两个切片的并集（去重）
func SliceUnion[T comparable](a, b []T) []T {
	return SliceUnique(append(a, b...))
}

// SliceChunk 将切片按指定大小分块
func SliceChunk[T any](slice []T, size int) [][]T {
	if size <= 0 {
		return nil
	}
	var result [][]T
	for i := 0; i < len(slice); i += size {
		end := i + size
		if end > len(slice) {
			end = len(slice)
		}
		result = append(result, slice[i:end])
	}
	return result
}

// SliceReverse 反转切片（返回新切片）
func SliceReverse[T any](slice []T) []T {
	n := len(slice)
	result := make([]T, n)
	for i, v := range slice {
		result[n-1-i] = v
	}
	return result
}

// SliceToMap 将切片转换为 map，key 由函数生成
func SliceToMap[T any, K comparable](slice []T, keyFn func(T) K) map[K]T {
	result := make(map[K]T, len(slice))
	for _, v := range slice {
		result[keyFn(v)] = v
	}
	return result
}

// SliceIndex 查找元素在切片中的索引，不存在返回 -1
func SliceIndex[T comparable](slice []T, item T) int {
	for i, v := range slice {
		if v == item {
			return i
		}
	}
	return -1
}

// SliceSortBy 根据自定义函数排序切片（原地排序）
func SliceSortBy[T any](slice []T, less func(a, b T) bool) {
	sort.Slice(slice, func(i, j int) bool {
		return less(slice[i], slice[j])
	})
}

// SliceFirst 返回切片中第一个满足条件的元素，找不到返回零值和 false
func SliceFirst[T any](slice []T, fn func(T) bool) (T, bool) {
	for _, v := range slice {
		if fn(v) {
			return v, true
		}
	}
	var zero T
	return zero, false
}
