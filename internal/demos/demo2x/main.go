package main

import (
	"fmt"

	"github.com/yylego/must"
)

// Demo2x demonstrates checking function results
// Demo2x 演示检查函数结果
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
