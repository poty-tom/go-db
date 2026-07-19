package main

import (
	"fmt"
	"go-db/internal/bootstrap"
	"os"
)

func main() {
	// エントリポイントを簡素化し、サービス起動はbootstrapに集約
	if err := bootstrap.RunService(); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

}
