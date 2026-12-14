package main

import (
	"example.org/config"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: go run ./cmd/check FOLDER")
		return
	}
	src := os.DirFS(os.Args[1])
	fmt.Println("Basic:", config.Basic(src))
	err := config.Validate(src)
	fmt.Println("Validate:", err)
	fmt.Println("Advice:", config.Advice(err))
}
