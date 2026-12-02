package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: tiny_http_server <args...>")
		return
	}
	fmt.Printf("args: %v\n", os.Args[1:])
}
