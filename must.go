// Package must provides panic-on-failure assertion utilities with structured logging
// Implements type-safe validation functions that panic with detailed context when expectations are not met
// Supports generic types enabling flexible value checking across different data types
// Integrates with zap logging to provide precise stack trace information
// Each panic comes with an error: the checks on an error panic with that error itself, the others with an error made from the log message
//
// must 提供带结构化日志的 panic-on-failure 断言工具
// 实现类型安全的验证函数，当期望不满足时 panic 并提供详细上下文
// 支持泛型类型，在不同数据类型间灵活检查值
// 与 zap 日志集成，提供精确的堆栈跟踪信息
// 每次 panic 都带 error：检查错误的函数用那个错误本身 panic，其它函数用日志消息生成的 error panic
package must

import (
	"slices"

	"github.com/pkg/errors"
	"github.com/yylego/must/internal/mustpanic"
	"github.com/yylego/must/internal/utils"
	"go.uber.org/zap"
)

// True expects the value to be true. Panics if the value is false.
// True 期望值为 true。如果值为 false，则触发 panic。
func True(v bool) {
	if !v {
		mustpanic.WithMessage(1, "VALUE IS FALSE(SHOULD BE TRUE)", zap.Bool("v", v))
	}
}

// Done expects no error. Panics with the error itself if the provided error is non-nil.
// Done 期望没有错误。如果提供的错误不为 nil，则用这个错误本身触发 panic。
func Done(err error) {
	if err != nil {
		mustpanic.WithCause(1, err, "EXPECTED NO ERROR(BUT HAS ERROR)", zap.Error(err))
	}
}

// Must expects no error. Panics with the error itself if the provided error is non-nil.
// Must 期望没有错误。如果提供的错误不为 nil，则用这个错误本身触发 panic。
func Must(err error) {
	if err != nil {
		mustpanic.WithCause(1, err, "HAS ERROR(SHOULD BE NO ERROR)", zap.Error(err))
	}
}

// Nice expects a non-zero value. Panics if the value is zero, returns the value if non-zero.
// Nice 期望一个非零值。如果值为零，则触发 panic；如果值非零，则返回该值。
func Nice[V comparable](a V) V {
	if a == utils.Zero[V]() {
		mustpanic.WithMessage(1, "VALUE IS ZERO(SHOULD BE NON-ZERO)", zap.Any("a", a))
	}
	return a
}

// Zero expects a zero value. Panics if the value is non-zero.
// Zero 期望值为零。如果值不为零，则触发 panic。
func Zero[V comparable](a V) {
	if a != utils.Zero[V]() {
		mustpanic.WithMessage(1, "VALUE IS NOT ZERO(SHOULD BE ZERO)", zap.Any("a", a))
	}
}

// None expects a zero value (vacant/absent). Panics if the value is non-zero.
// None 期望值为零（空）。如果值不为零，则触发 panic。
func None[V comparable](a V) {
	if a != utils.Zero[V]() {
		mustpanic.WithMessage(1, "VALUE IS NOT ZERO(SHOULD BE ZERO)", zap.Any("a", a))
	}
}

// Null expects the value to be nil. Panics if the value is non-nil.
// Null 期望值为 nil。如果值不为 nil，则触发 panic。
func Null[T any](v *T) {
	if v != nil {
		mustpanic.WithMessage(1, "VALUE PRESENT(SHOULD BE ABSENT)")
	}
}

// Full expects the value to be non-nil. Panics if the value is nil, returns the value otherwise.
// Full 期望值为非 nil。如果值为 nil，则触发 panic；否则返回该值。
func Full[T any](v *T) *T {
	if v == nil {
		mustpanic.WithMessage(1, "VALUE ABSENT(SHOULD BE PRESENT)")
	}
	return v
}

// Equals expects the values to be the same. Panics if not the same.
// Equals 期望值相等。如果值不相等，则触发 panic。
func Equals[V comparable](a, b V) {
	if a != b {
		mustpanic.WithMessage(1, "VALUES NOT SAME(SHOULD BE SAME)", zap.Any("a", a), zap.Any("b", b))
	}
}

// Same expects the values to be the same. Panics if not the same.
// Same 期望值相等。如果值不相等，则触发 panic。
func Same[V comparable](a, b V) {
	if a != b {
		mustpanic.WithMessage(1, "VALUES NOT SAME(SHOULD BE SAME)", zap.Any("a", a), zap.Any("b", b))
	}
}

// SameNice expects the values to match and be non-zero. Panics if not matching / when zero. Returns the value when conditions are met.
// SameNice 期望值相等且非零。如果值不相等/为零，则触发 panic。如果条件满足，则返回该值。
func SameNice[V comparable](a, b V) V {
	if a == utils.Zero[V]() {
		mustpanic.WithMessage(1, "VALUE IS ZERO(SHOULD BE NON-ZERO)", zap.Any("a", a))
	}
	if b == utils.Zero[V]() {
		mustpanic.WithMessage(1, "VALUE IS ZERO(SHOULD BE NON-ZERO)", zap.Any("b", b))
	}
	if a != b {
		mustpanic.WithMessage(1, "VALUES NOT SAME(SHOULD BE SAME)", zap.Any("a", a), zap.Any("b", b))
	}
	return a
}

// Sane means same && nice, the short name of SameNice.
// Sane 是 same && nice 的缩写，与 SameNice 相同：期望值相等且非零。如果值不相等/为零，则触发 panic。如果条件满足，则返回该值。
func Sane[V comparable](a, b V) V {
	if a == utils.Zero[V]() {
		mustpanic.WithMessage(1, "VALUE IS ZERO(SHOULD BE NON-ZERO)", zap.Any("a", a))
	}
	if b == utils.Zero[V]() {
		mustpanic.WithMessage(1, "VALUE IS ZERO(SHOULD BE NON-ZERO)", zap.Any("b", b))
	}
	if a != b {
		mustpanic.WithMessage(1, "VALUES NOT SAME(SHOULD BE SAME)", zap.Any("a", a), zap.Any("b", b))
	}
	return a
}

// Diff expects the values to be distinct. Panics if the values match.
// Diff 期望值不同。如果值相同，则触发 panic。
func Diff[V comparable](a, b V) {
	if a == b {
		mustpanic.WithMessage(1, "VALUES ARE SAME(SHOULD BE DIFFERENT)", zap.Any("a", a), zap.Any("b", b))
	}
}

// Different expects the values to be distinct. Panics if the values match.
// Different 期望值不同。如果值相同，则触发 panic。
func Different[V comparable](a, b V) {
	if a == b {
		mustpanic.WithMessage(1, "VALUES ARE SAME(SHOULD BE DIFFERENT)", zap.Any("a", a), zap.Any("b", b))
	}
}

// Is expects matching values, not the logic of errors.Is, but the logic of Equals. Panics if the values do not match.
// Is 期望相等，不是 errors.Is 的逻辑，而是 Equals 的逻辑。如果值不相等，则触发 panic。
func Is[V comparable](a, b V) {
	if a != b {
		mustpanic.WithMessage(1, "VALUES NOT SAME(SHOULD BE SAME)", zap.Any("a", a), zap.Any("b", b))
	}
}

// Ise expects the errors to match, using the logic of errors.Is. Panics if not matching.
// Ise 期望错误相等，类似于 errors.Is 的行为。如果错误不相等，则触发 panic。
func Ise(err, target error) {
	if !errors.Is(err, target) {
		mustpanic.WithMessage(1, "EXPECTED ERROR CHAIN TO MATCH TARGET", zap.NamedError("given", err), zap.NamedError("target", target))
	}
}

// Ok expects a non-zero value. Panics if the value is zero.
// Ok 期望一个非零值。如果值为零，则触发 panic。
func Ok[V comparable](a V) {
	if a == utils.Zero[V]() {
		mustpanic.WithMessage(1, "VALUE IS ZERO(SHOULD BE NON-ZERO)", zap.Any("a", a))
	}
}

// OK expects a non-zero value. Panics if the value is zero. Provides an alternative name based on preference.
// OK 期望一个非零值。如果值为零，则触发 panic。提供一个偏好的替代名称。
func OK[V comparable](a V) {
	if a == utils.Zero[V]() {
		mustpanic.WithMessage(1, "VALUE IS ZERO(SHOULD BE NON-ZERO)", zap.Any("a", a))
	}
}

// TRUE expects the value to be true. Panics if the value is false.
// TRUE 期望值为 true。如果值为 false，则触发 panic。
func TRUE(v bool) {
	if !v {
		mustpanic.WithMessage(1, "VALUE IS FALSE(SHOULD BE TRUE)", zap.Bool("v", v))
	}
}

// FALSE expects the value to be false. Panics if the value is true.
// FALSE 期望值为 false。如果值为 true，则触发 panic。
func FALSE(v bool) {
	if v {
		mustpanic.WithMessage(1, "VALUE IS TRUE(SHOULD BE FALSE)", zap.Bool("v", v))
	}
}

// False expects the value to be false. Panics if the value is true.
// False 期望值为 false。如果值为 true，则触发 panic。
func False(v bool) {
	if v {
		mustpanic.WithMessage(1, "VALUE IS TRUE(SHOULD BE FALSE)", zap.Bool("v", v))
	}
}

// Cause expects an error to be present. Panics if error is nil, returns the error.
// Cause 期望存在错误。如果错误为 nil，则触发 panic；否则返回该错误。
func Cause(err error) error {
	if err != nil {
		return err
	}
	mustpanic.WithMessage(1, "ERROR ABSENT(SHOULD BE PRESENT)")
	return nil
}

// Wrong expects an error to be present. Panics if error is nil.
// Wrong 期望存在错误。如果错误为 nil，则触发 panic。
func Wrong(err error) {
	if err != nil {
		return
	}
	mustpanic.WithMessage(1, "ERROR ABSENT(SHOULD BE PRESENT)")
}

// Have expects the slice to have items. Panics if the slice has none, returns the slice otherwise.
// Have 期望切片里有元素。如果切片为空，则触发 panic；否则返回该切片。
func Have[S ~[]T, T any](a S) S {
	if len(a) == 0 {
		mustpanic.WithMessage(1, "SLICE IS EMPTY(SHOULD HAVE ITEMS)")
	}
	return a
}

// Length expects the slice to have length n. Panics if the length is not n.
// Length 期望切片的长度为 n。如果长度不是 n，则触发 panic。
func Length[T any](a []T, n int) {
	if len(a) != n {
		mustpanic.WithMessage(1, "LENGTH MISMATCH(SHOULD BE N)", zap.Int("len", len(a)), zap.Int("n", n))
	}
}

// Len is an abbreviation of Length, serving the same purpose. Panics if the length is not n.
// Len 是 Length 的缩写，功能相同。如果长度不是 n，则触发 panic。
func Len[T any](a []T, n int) {
	if len(a) != n {
		mustpanic.WithMessage(1, "LENGTH MISMATCH(SHOULD BE N)", zap.Int("len", len(a)), zap.Int("n", n))
	}
}

// In checks if the value is in the slice. Panics if the value is not found.
// In 检查值是否在切片中。如果未找到该值，则触发 panic。
func In[T comparable](v T, a []T) {
	if !slices.Contains(a, v) {
		mustpanic.WithMessage(1, "VALUE NOT IN SLICE(SHOULD BE IN)", zap.Any("v", v), zap.Int("len", len(a)))
	}
}

// Contains checks if the slice contains the value. Panics if the value is not found.
// Contains 检查切片是否包含该值。如果未找到该值，则触发 panic。
func Contains[T comparable](a []T, v T) {
	if !slices.Contains(a, v) {
		mustpanic.WithMessage(1, "VALUE NOT IN SLICE(SHOULD BE IN)", zap.Int("len", len(a)), zap.Any("v", v))
	}
}

// NotContains checks if the slice does not contain the value. Panics if the value is found.
// NotContains 检查切片是否不包含该值。如果找到该值，则触发 panic。
func NotContains[T comparable](a []T, v T) {
	if slices.Contains(a, v) {
		mustpanic.WithMessage(1, "VALUE IN SLICE(SHOULD NOT BE IN)", zap.Int("len", len(a)), zap.Any("v", v))
	}
}
