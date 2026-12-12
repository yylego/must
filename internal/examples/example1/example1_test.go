package example1

import (
	"testing"

	"github.com/yylego/must"
)

// Example 1: Basic value checks and operation validation
// Example 1: 基础值检查和操作验证

func TestBasicOperationCheck(t *testing.T) {
	// Demo: Check operation completes without issues
	// 演示：检查操作完成无问题
	issue := performOperation()
	must.Done(issue)

	t.Log("Operation completed without issues")
}

func TestValueAssertion(t *testing.T) {
	// Demo: Check non-zero value
	// 演示：检查非零值
	outcome := calculateOutcome()
	must.Nice(outcome)

	t.Logf("Got valid outcome: %d", outcome)
}

func TestConditionCheck(t *testing.T) {
	// Demo: Check condition passes
	// 演示：检查条件通过
	passes := checkCondition()
	must.True(passes)

	t.Log("Condition check passed")
}

func TestMatchCheck(t *testing.T) {
	// Demo: Check two values match
	// 演示：检查两个值匹配
	expected := "success"
	outcome := getOutcome()
	must.Equals(expected, outcome)

	t.Log("Status check passed")
}

// Supporting functions used in tests
// 测试中使用的辅助函数

func performOperation() (issue error) {
	// Simulate operation that completes without issues
	// 模拟无问题完成的操作
	return nil
}

func calculateOutcome() int {
	// Simulate computation
	// 模拟计算
	return 42
}

func checkCondition() bool {
	// Simulate condition check
	// 模拟条件检查
	return true
}

func getOutcome() string {
	// Simulate status check
	// 模拟状态检查
	return "success"
}
