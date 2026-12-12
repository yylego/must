package mustpanic_test

import (
	"io"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yylego/must/internal/mustpanic"
	"github.com/yylego/zaplog"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

// TestWithMessage checks the panic comes with an error made from the message, and the log points at the line skip selects
// TestWithMessage 检查用消息生成的 error 触发 panic，日志指向 skip 选定的那一行
func TestWithMessage(t *testing.T) {
	core, logs := observer.New(zapcore.DebugLevel)
	saved := zaplog.LOGS
	zaplog.LOGS = zaplog.NewSkipLogs(zap.New(core, zap.AddCaller()))
	t.Cleanup(func() { zaplog.LOGS = saved })

	// skip 0 is the line that uses WithMessage // skip 传 0 就是调用 WithMessage 的这一行
	_, path, line, ok := runtime.Caller(0)
	require.PanicsWithError(t, "VALUE IS ZERO", func() { mustpanic.WithMessage(0, "VALUE IS ZERO", zap.Int("size", 3)) })
	require.True(t, ok)

	entries := logs.TakeAll()
	require.Len(t, entries, 1)
	require.Equal(t, zapcore.PanicLevel, entries[0].Level)
	require.Equal(t, "VALUE IS ZERO", entries[0].Message)
	require.Equal(t, map[string]any{"size": int64(3)}, entries[0].ContextMap())
	require.Equal(t, path, entries[0].Caller.File)
	require.Equal(t, line+1, entries[0].Caller.Line)
}

// TestWithCause checks the panic comes with the cause itself, and the log shows the message
// TestWithCause 检查直接用 cause 触发 panic，日志里写的是消息
func TestWithCause(t *testing.T) {
	core, logs := observer.New(zapcore.DebugLevel)
	saved := zaplog.LOGS
	zaplog.LOGS = zaplog.NewSkipLogs(zap.New(core, zap.AddCaller()))
	t.Cleanup(func() { zaplog.LOGS = saved })

	_, path, line, ok := runtime.Caller(0)
	require.PanicsWithValue(t, io.ErrUnexpectedEOF, func() { mustpanic.WithCause(0, io.ErrUnexpectedEOF, "ERROR", zap.Error(io.ErrUnexpectedEOF)) })
	require.True(t, ok)

	entries := logs.TakeAll()
	require.Len(t, entries, 1)
	require.Equal(t, zapcore.PanicLevel, entries[0].Level)
	require.Equal(t, "ERROR", entries[0].Message)
	require.Equal(t, map[string]any{"error": "unexpected EOF"}, entries[0].ContextMap())
	require.Equal(t, path, entries[0].Caller.File)
	require.Equal(t, line+1, entries[0].Caller.Line)
}
