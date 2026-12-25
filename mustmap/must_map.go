// Package mustmap provides map-specific assertion utilities with panic-on-failure semantics
// Implements type-safe map validation functions using Go generics and standard maps package
// Supports comparison operations, length validation, and element existence checking on map types
// Integrates with zap structured logging to provide detailed context when assertions are not met
//
// mustmap 提供 map 特定的断言工具，带 panic-on-failure 语义
// 使用 Go 泛型和标准 maps 包实现类型安全的 map 验证函数
// 支持 map 类型的比较操作、长度验证和元素存在性检查
// 与 zap 结构化日志集成，当断言不满足时提供详细上下文
package mustmap

import (
	"maps"

	"github.com/yylego/must/internal/mustpanic"
	"go.uber.org/zap"
)

// Equals checks if two maps match. If not, it panics. The log shows both lengths when these mismatch, and one mismatched item when these match.
// Equals 比较两个 map 是否相等，如果不相等，则触发 panic。长度不同时日志写两个长度，长度相同时写其中一个不同的键。
func Equals[K, V comparable](a, b map[K]V) {
	if len(a) != len(b) {
		mustpanic.WithMessage(1, "MAPS NOT SAME(SHOULD BE SAME)", zap.Int("len_a", len(a)), zap.Int("len_b", len(b)))
	}
	for k, v := range a {
		value, exists := b[k]
		if !exists {
			mustpanic.WithMessage(1, "MAPS NOT SAME(KEY OF A NOT IN B)", zap.Any("k", k))
		}
		if v != value {
			mustpanic.WithMessage(1, "MAPS NOT SAME(SHOULD BE SAME)", zap.Any("k", k), zap.Any("a", v), zap.Any("b", value))
		}
	}
}

// Diff compares two maps to ensure distinction. If matching, it panics.
// Diff 比较两个 map 是否不相等，如果相等，则触发 panic。
func Diff[K, V comparable](a, b map[K]V) {
	if maps.Equal(a, b) {
		mustpanic.WithMessage(1, "MAPS ARE SAME(SHOULD BE DIFFERENT)", zap.Int("len_a", len(a)), zap.Int("len_b", len(b)))
	}
}

// Different compares two maps to ensure distinction. If matching, it panics.
// Different 比较两个 map 是否不相等，如果相等，则触发 panic。
func Different[K, V comparable](a, b map[K]V) {
	if maps.Equal(a, b) {
		mustpanic.WithMessage(1, "MAPS ARE SAME(SHOULD BE DIFFERENT)", zap.Int("len_a", len(a)), zap.Int("len_b", len(b)))
	}
}

// Have checks if a map is non-vacant and returns it. If vacant, it panics.
// Have 检查一个 map 是否非空并返回它，如果为空，则触发 panic。
func Have[M ~map[K]V, K comparable, V any](a M) M {
	if len(a) == 0 {
		mustpanic.WithMessage(1, "MAP IS EMPTY(SHOULD HAVE ITEMS)")
	}
	return a
}

// Nice checks if a map is non-vacant and returns it. If vacant, it panics.
// Nice 检查一个 map 是否非空并返回它，如果为空，则触发 panic。
func Nice[M ~map[K]V, K comparable, V any](a M) M {
	if len(a) == 0 {
		mustpanic.WithMessage(1, "MAP IS EMPTY(SHOULD HAVE ITEMS)")
	}
	return a
}

// Zero ensures the map is vacant, panics if contains entries.
// Zero 确保 map 为空，若有条目则触发 panic。
func Zero[K comparable, V any](a map[K]V) {
	if len(a) != 0 {
		mustpanic.WithMessage(1, "MAP NOT EMPTY(SHOULD BE EMPTY)", zap.Int("len", len(a)))
	}
}

// None ensures the map is vacant, panics if not.
// None 确保 map 内容为空，若有元素则 panic。
func None[K comparable, V any](a map[K]V) {
	if len(a) != 0 {
		mustpanic.WithMessage(1, "MAP NOT EMPTY(SHOULD BE EMPTY)", zap.Int("len", len(a)))
	}
}

// Length checks if the length of a map matches n. If not, it panics.
// Length 检查一个 map 的长度是否等于 n，如果不等，则触发 panic。
func Length[K comparable, V any](a map[K]V, n int) {
	if len(a) != n {
		mustpanic.WithMessage(1, "LENGTH MISMATCH(SHOULD BE N)", zap.Int("len", len(a)), zap.Int("n", n))
	}
}

// Len checks if the length of a map matches n. If not, it panics.
// Len 是 Length 的简写版本，检查一个 map 的长度是否等于 n，如果不等，则触发 panic。
func Len[K comparable, V any](a map[K]V, n int) {
	if len(a) != n {
		mustpanic.WithMessage(1, "LENGTH MISMATCH(SHOULD BE N)", zap.Int("len", len(a)), zap.Int("n", n))
	}
}

// Contains checks if the map has k. Panics if the map does not have k. Use Get when the value is needed too.
// Contains 检查 map 是否有键 k，没有则触发 panic。要同时取值就用 Get。
func Contains[K comparable, V any](a map[K]V, k K) {
	if _, exists := a[k]; !exists {
		mustpanic.WithMessage(1, "KEY NOT IN MAP(SHOULD BE IN)", zap.Any("k", k))
	}
}

// NotContains checks if the map does not have k, such as before adding a new item. Panics if the map has k.
// NotContains 检查 map 是否没有键 k，例如在添加新条目之前检查。有则触发 panic。
func NotContains[K comparable, V any](a map[K]V, k K) {
	if _, exists := a[k]; exists {
		mustpanic.WithMessage(1, "KEY IN MAP(SHOULD NOT BE IN)", zap.Any("k", k))
	}
}

// Get returns the value stored at k in the map. Panics if the map does not have k.
// Get 根据给定的键从 map 中检索值，如果键不存在，则触发 panic。
func Get[K comparable, V any](a map[K]V, k K) V {
	value, exists := a[k]
	if !exists {
		mustpanic.WithMessage(1, "KEY NOT IN MAP(SHOULD BE IN)", zap.Any("k", k))
	}
	return value
}
