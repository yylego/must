// Package mustboolean provides boolean assertion utilities with panic-on-failure semantics
// Checks one boolean, and checks that at most one of the given booleans is true
//
// mustboolean 提供布尔值断言工具，带 panic-on-failure 语义
// 检查单个布尔值，或检查给定的布尔值里最多只有一个为 true
package mustboolean

import (
	"github.com/yylego/must/internal/mustpanic"
	"go.uber.org/zap"
)

// True expects the value to be true. Panics if the value is false.
// True 期望值为 true。如果值为 false，则触发 panic。
func True(v bool) {
	if !v {
		mustpanic.WithMessage(1, "VALUE IS FALSE(SHOULD BE TRUE)", zap.Bool("v", v))
	}
}

// False expects the value to be false. Panics if the value is true.
// False 期望值为 false。如果值为 true，则触发 panic。
func False(v bool) {
	if v {
		mustpanic.WithMessage(1, "VALUE IS TRUE(SHOULD BE FALSE)", zap.Bool("v", v))
	}
}

// Conflict ensures at most one boolean is true. Panics if multiple are true.
// Conflict 确保最多只有一个布尔值为 true。如果有多个为 true，则触发 panic。
func Conflict(bs ...bool) {
	firstIndex := -1
	for idx, b := range bs {
		if b {
			if firstIndex >= 0 {
				mustpanic.WithMessage(1, "CONFLICT: MULTIPLE TRUE VALUES", zap.Int("first", firstIndex), zap.Int("second", idx))
			}
			firstIndex = idx
		}
	}
}
