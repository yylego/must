// Package must2 provides assertion functions with Skip2 stack frame adjustment
// Implements panic-on-failure validation with 2-depth skip to produce accurate stack traces
// Used when assertions have one extra function invocation
// Reports the source location of the code that calls the wrapping assertion, see mustpanic
//
// must2 提供带 Skip2 栈帧调整的断言函数
// 实现带 2 层跳过的 panic-on-failure 验证，以生成准确的堆栈跟踪
// 当断言被一个额外的函数调用包装时使用
// 报告调用外层断言的代码位置，见 mustpanic
package must2

import (
	"github.com/yylego/must/internal/mustpanic"
	"github.com/yylego/must/internal/utils"
	"go.uber.org/zap"
)

// Nice validates non-zero value with Skip2 stack frame adjustment. Returns value if non-zero, panics if zero.
// Nice 使用 Skip2 栈帧调整验证非零值。如果非零则返回值，如果为零则触发 panic。
func Nice[V comparable](a V) V {
	if a == utils.Zero[V]() {
		mustpanic.WithMessage(2, "VALUE IS ZERO(SHOULD BE NON-ZERO)", zap.Any("a", a))
	}
	return a
}

// Same validates values match with Skip2 stack frame adjustment. Panics if not matching.
// Same 使用 Skip2 栈帧调整验证值相等。如果不相等则触发 panic。
func Same[V comparable](a, b V) {
	if a != b {
		mustpanic.WithMessage(2, "VALUES NOT SAME(SHOULD BE SAME)", zap.Any("a", a), zap.Any("b", b))
	}
}
