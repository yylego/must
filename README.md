<!-- TEMPLATE (EN) BEGIN: BADGES -->

[![GitHub Workflow Status (branch)](https://img.shields.io/github/actions/workflow/status/yylego/must/release.yml?branch=main&label=BUILD)](https://github.com/yylego/must/actions/workflows/release.yml?query=branch%3Amain)
[![GoDoc](https://pkg.go.dev/badge/github.com/yylego/must)](https://pkg.go.dev/github.com/yylego/must)
[![Coverage Status](https://img.shields.io/coveralls/github/yylego/must/main.svg)](https://coveralls.io/github/yylego/must?branch=main)
[![Supported Go Versions](https://img.shields.io/badge/Go-1.22%2B-lightgrey.svg)](https://go.dev/)
[![GitHub Release](https://img.shields.io/github/release/yylego/must.svg)](https://github.com/yylego/must/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/yylego/must)](https://goreportcard.com/report/github.com/yylego/must)

<!-- TEMPLATE (EN) CLOSE: BADGES -->

# must

Simple assertion utilities with panic-on-failure semantics designed to reduce boilerplate code in Go.

---

<!-- TEMPLATE (EN) BEGIN: LANGUAGE NAVIGATION -->

## CHINESE README

[中文说明](README.zh.md)

<!-- TEMPLATE (EN) CLOSE: LANGUAGE NAVIGATION -->

## Main Features

- 🎯 **Assertions**: Failed checks log context and panic.
- ⚡ **Go Generics**: Typed assertions support a range of input types.
- 🔄 **Stack Frame Adjustment**: Skip settings locate the calling code.
- 🌍 **Structured Logging**: Zap records panic context.
- 📋 **Domain-Specific Packages**: Packages include assertions on numbers, strings, slices, maps, booleans, and secrets.

---

## Usage Notes

- Failed assertions log context and panic. Use them when a violated condition should stop the current operation; handle expected failures with returned errors.
- Each panic comes with an error, so `recover()` gets an error back: `Done` and `Must` panic with the error passed in, so `errors.Is` finds it; the rest of the checks panic with an error made from the log message.
- Logs can include input values. Use `mustsecret` assertions to omit sensitive values from logs.
- `Null` and `Full` accept typed pointers (`*T`). String lengths use bytes, not Unicode code points.
- Each `mustnum` assertion rejects NaN. `Num` accepts named types based on its listed numeric types.
- `mustmap.Get` places no constraint on the value type. It checks that the requested map item exists; a present nil value is valid.

## Installation

```bash
go get github.com/yylego/must
```

---

## Quick Start

### Example 1: Basic Assertions

```go
package main

import (
	"fmt"

	"github.com/yylego/must"
)

func main() {
	fmt.Println("=== Demo 1: Basic Assertions ===")

	// Boolean assertion
	must.True(checkCondition())
	fmt.Println("✓ Boolean check passed")

	// Validate no errors
	must.Done(performOperation())
	fmt.Println("✓ No error")

	// Non-zero value
	count := getCount()
	must.Nice(count)
	fmt.Printf("✓ Valid count: %d\n", count)

	// Values match
	must.Equals("success", getStatus())
	fmt.Println("✓ Values match")

	// Slice operations
	items := getItems()
	must.Have(items)
	must.Length(items, 3)
	must.In("banana", items)
	fmt.Printf("✓ Slice validated: %v\n", items)

	// Check non-nil data
	account := getAccount()
	must.Full(account)
	fmt.Printf("✓ Account valid: %s\n", account.Name)

	fmt.Println("\n=== Checks passed! ===")
}

type Account struct {
	Name string
}

func checkCondition() bool    { return true }
func performOperation() error { return nil }
func getStatus() string       { return "success" }
func getCount() int           { return 42 }
func getItems() []string      { return []string{"apple", "banana", "orange"} }
func getAccount() *Account {
	return &Account{
		Name: "test",
	}
}
```

⬆️ **Source:** [Source](internal/demos/demo1x/main.go)

---

### Example 2: Checking Results

To take the value and check the error in one line, such as `rese.V1(readConfig())`, use [rese](https://github.com/yylego/rese).

```go
package main

import (
	"fmt"

	"github.com/yylego/must"
)

func main() {
	fmt.Println("=== Demo 2: Checking Results ===")

	// Done - the error must be nil
	config, err := readConfig()
	must.Done(err)
	fmt.Printf("✓ Config: %s\n", config)

	// Full - the result must not be nil
	admin, err := findAdmin()
	must.Done(err)
	must.Full(admin)
	fmt.Printf("✓ Admin: %s\n", admin.Name)

	// Nice - the result must not be zero
	num, err := getNum()
	must.Done(err)
	must.Nice(num)
	fmt.Printf("✓ Num: %d\n", num)

	// Combined validations
	data := getData()
	must.Full(data)
	must.Nice(data.Score)
	must.Same(data.Status, "active")
	fmt.Printf("✓ Data: score=%d, status=%s\n", data.Score, data.Status)

	fmt.Println("\n=== Checks passed! ===")
}

type Admin struct {
	Name string
}

type Data struct {
	Score  int
	Status string
}

func readConfig() (string, error) { return "v1.0", nil }
func getNum() (int, error)        { return 123, nil }
func findAdmin() (*Admin, error) {
	return &Admin{
		Name: "Alice",
	}, nil
}
func getData() *Data {
	return &Data{
		Score:  95,
		Status: "active",
	}
}
```

⬆️ **Source:** [Source](internal/demos/demo2x/main.go)

---

### Example 3: Advanced Specialized Packages

```go
package main

import (
	"fmt"

	"github.com/yylego/must"
	"github.com/yylego/must/mustmap"
	"github.com/yylego/must/mustnum"
	"github.com/yylego/must/mustslice"
	"github.com/yylego/must/muststrings"
)

func main() {
	fmt.Println("=== Demo 3: Advanced Packages ===")

	// Numeric validations
	score := getScore()
	mustnum.Positive(score)
	mustnum.NonNegative(0)  // Accept zero; reject negative values and NaN
	mustnum.NonPositive(0)  // Accept zero and negative values; reject NaN
	mustnum.ZeroPositive(0) // Same check as NonNegative
	mustnum.ZeroNegative(0) // Same check as NonPositive
	mustnum.Gt(score, 60)
	fmt.Printf("✓ Score: %d\n", score)

	// Slice validations
	tags := getTags()
	mustslice.Have(tags)
	mustslice.Contains(tags, "go")
	fmt.Printf("✓ Tags: %v\n", tags)

	// Map validations
	config := getConfig()
	mustmap.Have(config)
	timeout := mustmap.Get(config, "timeout")
	fmt.Printf("✓ Timeout: %d\n", timeout)

	// String validations
	filename := getFilename()
	muststrings.HasSuffix(filename, ".pdf")
	muststrings.Contains(filename, "report")
	fmt.Printf("✓ Filename: %s\n", filename)

	// Complex scenario
	data := getAnalytics()
	must.Full(data)
	mustmap.Have(data.Metrics)
	fmt.Printf("✓ Analytics: %d metrics\n", len(data.Metrics))

	fmt.Println("\n=== Checks passed! ===")
}

type Analytics struct {
	Metrics map[string]float64
}

func getScore() int             { return 85 }
func getTags() []string         { return []string{"go", "test"} }
func getConfig() map[string]int { return map[string]int{"timeout": 30} }
func getFilename() string       { return "report.pdf" }
func getAnalytics() *Analytics {
	return &Analytics{
		Metrics: map[string]float64{"score": 87.5},
	}
}
```

⬆️ **Source:** [Source](internal/demos/demo3x/main.go)

---

## Core Assertions

Here are the core assertions in `must`, summarized in a table:

| **Function**                  | **Description**                                                 | **Example**                      | **Notes**                           |
| ----------------------------- | --------------------------------------------------------------- | -------------------------------- | ----------------------------------- |
| **`True(v bool)`**            | Panics if `v` is false.                                         | `must.True(isValid)`             | Validates if `v` is `true`.         |
| **`Done(err error)`**         | Panics if `err` is not nil.                                     | `must.Done(err)`                 | Ensures no error occurred.          |
| **`Must(err error)`**         | Panics if `err` is not nil.                                     | `must.Must(err)`                 | Same as `Done`.                     |
| **`Nice(a V) V`**             | Panics if `a` is zero; returns `a` otherwise.                   | `must.Nice(value)`               | Ensures `a` is non-zero.            |
| **`Zero(a V)`**               | Panics if `a` is not zero.                                      | `must.Zero(value)`               | Ensures `a` is zero.                |
| **`None(a V)`**               | Panics if `a` is non-zero.                                      | `must.None(value)`               | Ensures `a` is zero.                |
| **`Null[T any](v *T)`**       | Panics if `v` is not `nil`.                                     | `must.Null(data)`                | Checks typed nil.                   |
| **`Full[T any](v *T) *T`**    | Panics if `v` is `nil`; returns `v` otherwise.                  | `must.Full(value)`               | Checks non-nil data.                |
| **`Equals(a, b V)`**          | Panics if `a` and `b` are not the same.                         | `must.Equals(a, b)`              | Checks if `a` equals `b`.           |
| **`Same(a, b V)`**            | Panics if `a` and `b` are not the same.                         | `must.Same(a, b)`                | Alias of `Equals`.                  |
| **`SameNice(a, b V) V`**      | Requires matching non-zero values; panics if a condition fails. | `must.SameNice(a, b)`            | Returns the matching value.         |
| **`Sane(a, b V) V`**          | Requires matching non-zero values; panics if a condition fails. | `must.Sane(a, b)`                | Alias of `SameNice`.                |
| **`Diff(a, b V)`**            | Panics if `a` and `b` are the same.                             | `must.Diff(a, b)`                | Ensures values mismatch.            |
| **`Different(a, b V)`**       | Panics if `a` and `b` are the same.                             | `must.Different(a, b)`           | Alias of `Diff`.                    |
| **`Is(a, b V)`**              | Panics if `a` and `b` are not the same.                         | `must.Is(a, b)`                  | Alias of `Equals`.                  |
| **`Ise(err, target error)`**  | Panics if `err` does not match `target` using `errors.Is`.      | `must.Ise(err, targetErr)`       | Matching like `errors.Is` function. |
| **`Ok(a V)`**                 | Panics if `a` is zero.                                          | `must.Ok(value)`                 | Ensures `a` is non-zero.            |
| **`OK(a V)`**                 | Alias of `Ok`, checks non-zero value.                           | `must.OK(value)`                 | Same as `Ok`.                       |
| **`TRUE(v bool)`**            | Panics if `v` is false.                                         | `must.TRUE(isValid)`             | Alias of `True`.                    |
| **`FALSE(v bool)`**           | Panics if `v` is true.                                          | `must.FALSE(failed)`             | Ensures `v` is `false`.             |
| **`False(v bool)`**           | Panics if `v` is true.                                          | `must.False(failed)`             | Same as `FALSE`.                    |
| **`Cause(err error) error`**  | Panics if `err` is nil; returns `err` otherwise.                | `must.Cause(err)`                | Ensures error is present.           |
| **`Wrong(err error)`**        | Panics if `err` is nil.                                         | `must.Wrong(err)`                | Ensures error is present.           |
| **`Have(a S) S`**             | Panics if slice `a` has no elements; returns `a` otherwise.     | `must.Have(slice)`               | Keeps the named slice type.         |
| **`Length(a []T, n int)`**    | Panics if `a` length is not `n`.                                | `must.Length(slice, 3)`          | Ensures `a` length is `n`.          |
| **`Len(a []T, n int)`**       | Alias of `Length`, ensures `a` length is `n`.                   | `must.Len(slice, 3)`             | Validates `a` length.               |
| **`In(v T, a []T)`**          | Panics if `v` is not in `a`.                                    | `must.In(value, slice)`          | Ensures `v` is in `a`.              |
| **`Contains(a []T, v T)`**    | Panics if `a` does not contain `v`.                             | `must.Contains(slice, value)`    | Ensures `a` contains `v`.           |
| **`NotContains(a []T, v T)`** | Panics if `a` contains `v`.                                     | `must.NotContains(slice, value)` | Ensures `v` is absent in `a`.       |

### Specialized Packages

| **Package**       | **Functions**                                                                                                              | **Notes**                                                                  |
| ----------------- | -------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------- |
| **`mustnum`**     | `Less` `Lt` `Lte` `Gt` `Gte` `Nice` `Zero` `Positive` `Negative` `NonNegative` `NonPositive` `ZeroPositive` `ZeroNegative` | Compares numbers and checks signs.                                         |
| **`muststrings`** | `Length` `Len` `HasPrefix` `HasSuffix` `NotHasPrefix` `NotHasSuffix` `Contains` `NotContains`                              | Checks string length, prefix, suffix and substring.                        |
| **`mustslice`**   | `Equals` `Diff` `Different` `In` `Contains` `NotContains` `Have` `Nice` `Zero` `None` `Length` `Len`                       | `Have` and `Nice` return the slice, and `Equals` logs the mismatched item. |
| **`mustmap`**     | `Equals` `Diff` `Different` `Contains` `NotContains` `Have` `Nice` `Zero` `None` `Length` `Len` `Get`                      | `Have` and `Nice` return the map, and `Get` returns one stored value.      |
| **`mustboolean`** | `True` `False` `Conflict`                                                                                                  | `Conflict` ensures at most one of the given booleans is true.              |
| **`mustsecret`**  | `Nice` `Zero` `Same` `Sane`                                                                                                | Keeps the given values out of the log and the panic.                       |

---

## Examples

### Basic Usage Patterns

**Assert non-zero value:**

```go
value := 42
must.Nice(value) // Panics if value is zero
```

**Validate no error:**

```go
err := someFunction()
must.Done(err) // Panics if err is not nil
```

**Check slice length:**

```go
items := []int{1, 2, 3}
must.Length(items, 3) // Panics if length is not 3
```

### Common Validation Scenarios

**Validate map operations:**

```go
config := map[string]int{"port": 8080}
port := mustmap.Get(config, "port")
mustnum.Positive(port)
```

**String validation:**

```go
filename := "data.json"
muststrings.HasSuffix(filename, ".json")
muststrings.Contains(filename, "data")
```

**Non-nil validation:**

```go
account := findAccount(id)
must.Full(account) // Panics if account is nil
```

**Sensitive value validation:**

```go
token := os.Getenv("ACCESS_TOKEN")
mustsecret.Nice(token)            // Panics if token is blank
mustsecret.Same(token, wantToken) // Panics if the two tokens mismatch; the log and the error leave both values out
```

---

## Related Projects

Explore more error handling packages in this ecosystem:

### Advanced Packages

- **[must](https://github.com/yylego/must)** - Must-style assertions with rich type support and detailed error context (this project)
- **[rese](https://github.com/yylego/rese)** - Result extraction with panic, focused on safe value unwrapping

### Foundation Packages

- **[done](https://github.com/yylego/done)** - Simple, focused error handling with method chaining
- **[sure](https://github.com/yylego/sure)** - Generates code that creates custom validation methods

Each package targets different use cases, from quick prototyping to production systems with comprehensive error handling.

---

<!-- TEMPLATE (EN) BEGIN: STANDARD PROJECT FOOTER -->
<!-- VERSION 2025-11-25 03:52:28.131064 +0000 UTC -->

## 📄 License

MIT License - see [LICENSE](LICENSE).

---

## 💬 Contact & Feedback

Contributions are welcome! Report bugs, suggest features, and contribute code:

- 🐛 **Mistake reports?** Open an issue on GitHub with reproduction steps
- 💡 **Fresh ideas?** Create an issue to discuss
- 📖 **Documentation confusing?** Report it so we can improve
- 🚀 **Need new features?** Share the use cases to help us understand requirements
- ⚡ **Performance issue?** Help us optimize through reporting slow operations
- 🔧 **Configuration problem?** Ask questions about complex setups
- 📢 **Follow project progress?** Watch the repo to get new releases and features
- 🌟 **Success stories?** Share how this package improved the workflow
- 💬 **Feedback?** We welcome suggestions and comments

---

## 🔧 Development

New code contributions, follow this process:

1. **Fork**: Fork the repo on GitHub (using the webpage UI).
2. **Clone**: Clone the forked project (`git clone https://github.com/yourname/repo-name.git`).
3. **Navigate**: Navigate to the cloned project (`cd repo-name`)
4. **Branch**: Create a feature branch (`git checkout -b feature/xxx`).
5. **Code**: Implement the changes, with tests on the main use cases
6. **Testing**: (Golang project) Ensure tests pass (`go test ./...`) and follow Go code style conventions
7. **Documentation**: Update documentation to support client-facing changes
8. **Stage**: Stage changes (`git add .`)
9. **Commit**: Commit changes (`git commit -m "Add feature xxx"`)
10. **Push**: Push to the branch (`git push origin feature/xxx`).
11. **PR**: Open a merge request on GitHub (on the GitHub webpage) with detailed description.

Please ensure tests pass and include relevant documentation updates.

---

## 🌟 Support

Welcome to contribute to this project via submitting merge requests and reporting issues.

**Project Support:**

- ⭐ **Give GitHub stars** if this project helps you
- 🤝 **Share with teammates** and (golang) programming friends
- 📝 **Write tech blogs** about development tools and workflows - we provide content writing support
- 🌟 **Join the ecosystem** - committed to supporting open source and the (golang) development scene

**Have Fun Coding with this package!** 🎉🎉🎉

<!-- TEMPLATE (EN) CLOSE: STANDARD PROJECT FOOTER -->
