package main

import (
	"fmt"

	go_say_hello "github.com/Fauzanyusuf/go-say-hello/v2"
)

func main() {
	result := go_say_hello.SayHello("Fauzan")
	fmt.Println(result)
}
