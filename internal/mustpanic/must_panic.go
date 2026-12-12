// Package mustpanic writes the PANIC log at the code that calls the assertion, then panics with an error
// recover() gets an error back, not the log message string, so errors.Is and errors.As keep working
//
// mustpanic 在调用断言的业务代码处写 PANIC 日志，然后用 error panic
// recover() 拿到的是 error 而不是日志消息字符串，errors.Is 和 errors.As 照常可用
package mustpanic

import (
	"github.com/pkg/errors"
	"github.com/yylego/zaplog"
	"go.uber.org/zap"
)

// WithMessage panics with an error made from the message
// skip counts the frames above the assertion function to the code the log reports: 1 is the code that calls the assertion
//
// WithMessage 用由消息生成的 error panic
// skip 从断言函数往上数到日志要报告的那一层：1 就是调用断言的代码
func WithMessage(skip int, message string, fields ...zap.Field) {
	WithCause(skip+1, errors.New(message), message, fields...)
}

// WithCause panics with the cause itself, so recover() gets the same error the assertion got
// skip counts the frames as WithMessage does
//
// WithCause 直接用 cause 触发 panic，recover() 拿到的就是断言收到的那个错误
// skip 的数法跟 WithMessage 一样
func WithCause(skip int, cause error, message string, fields ...zap.Field) {
	zaplog.LOGS.Skip(skip+1).WithOptions(zaplog.WithPanicCause(cause)).Panic(message, fields...)
}
