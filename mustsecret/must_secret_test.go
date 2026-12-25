// Package mustsecret_test provides comprehensive testing of mustsecret assertion package
// Tests include secret value validation without logging sensitive data
// Checks each assertion functions with both success and failure cases
//
// mustsecret_test 为 mustsecret 断言包提供全面的测试
// 测试涵盖秘密值验证，不记录敏感数据
// 使用成功和失败案例验证所有断言函数
package mustsecret_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/must/mustsecret"
	"github.com/yylego/zaplog"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

// TestNice tests non-zero secret value assertion
// Validates Nice returns non-zero values and panics with zero values without logging data
//
// TestNice 测试非零秘密值断言
// 验证 Nice 返回非零值并在零值时 panic，不记录数据
func TestNice(t *testing.T) {
	require.Equal(t, int8(5), mustsecret.Nice(int8(5)))
	require.Equal(t, "hello", mustsecret.Nice("hello"))
	require.Equal(t, 1.23, mustsecret.Nice(1.23))

	require.Panics(t, func() {
		mustsecret.Nice("")
	})
}

// TestZero tests zero secret value assertion
// Validates Zero passes with zero values and panics with non-zero values without logging data
//
// TestZero 测试零秘密值断言
// 验证 Zero 在零值时通过，在非零值时 panic，不记录数据
func TestZero(t *testing.T) {
	mustsecret.Zero(uint32(0))
	mustsecret.Zero(float32(0))
	mustsecret.Zero("")

	require.Panics(t, func() {
		mustsecret.Zero("some-value")
	})
}

// TestSame tests secret value sameness assertion
// Validates Same passes when values match and panics on mismatch without logging data
//
// TestSame 测试秘密值相同断言
// 验证 Same 在值匹配时通过，在值不同时 panic，不记录数据
func TestSame(t *testing.T) {
	mustsecret.Same(true, true)
	mustsecret.Same(uint8(255), uint8(255))
	mustsecret.Same("hello", "hello")
	mustsecret.Same(float32(3.14), float32(3.14))

	require.Panics(t, func() {
		mustsecret.Same(100, 200)
	})

	require.Panics(t, func() {
		mustsecret.Same(false, true)
	})
}

// TestSane tests secret value sameness with non-zero check and return
// Validates Sane passes when values match and non-zero, panics on mismatch without logging data
//
// TestSane 测试秘密值相同且非零断言并返回
// 验证 Sane 在值匹配且非零时通过，在不匹配或为零时 panic，不记录数据
func TestSane(t *testing.T) {
	require.Equal(t, "abc", mustsecret.Sane("abc", "abc"))
	require.Equal(t, 123, mustsecret.Sane(123, 123))
	require.Equal(t, 0.8, mustsecret.Sane(0.8, 0.8))

	require.Panics(t, func() {
		mustsecret.Sane("abc", "xyz")
	})

	require.PanicsWithError(t, "VALUE IS ZERO(SHOULD BE NON-ZERO)", func() {
		mustsecret.Sane("", "xyz")
	})
}

// TestNoSecretInOutput checks the panic message and the log both leave the given values out
// TestNoSecretInOutput 检查传入的值既不出现在 panic 的 error 里，也不出现在日志里
func TestNoSecretInOutput(t *testing.T) {
	core, logs := observer.New(zapcore.DebugLevel)
	saved := zaplog.LOGS
	zaplog.LOGS = zaplog.NewSkipLogs(zap.New(core))
	t.Cleanup(func() { zaplog.LOGS = saved })

	require.PanicsWithError(t, "VALUE IS NOT ZERO(SHOULD BE ZERO)", func() { mustsecret.Zero("token-1") })
	require.PanicsWithError(t, "VALUES NOT SAME(SHOULD BE SAME)", func() { mustsecret.Same("token-1", "token-2") })
	require.PanicsWithError(t, "VALUES NOT SAME(SHOULD BE SAME)", func() { mustsecret.Sane("token-1", "token-2") })

	entries := logs.TakeAll()
	require.Len(t, entries, 3)

	require.Equal(t, "VALUE IS NOT ZERO(SHOULD BE ZERO)", entries[0].Message)
	require.Equal(t, map[string]any{}, entries[0].ContextMap())
	require.Equal(t, "VALUES NOT SAME(SHOULD BE SAME)", entries[1].Message)
	require.Equal(t, map[string]any{}, entries[1].ContextMap())
	require.Equal(t, "VALUES NOT SAME(SHOULD BE SAME)", entries[2].Message)
	require.Equal(t, map[string]any{}, entries[2].ContextMap())
}
