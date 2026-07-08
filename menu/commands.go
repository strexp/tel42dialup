package main

import (
	"fmt"
)

type Command struct {
	Name string
	Desc string
	Run  func()
}

var commands = []Command{
	{Name: "hello-world", Desc: "Say hello", Run: helloWorld},
}

func helloWorld() {
	fmt.Println("Hello, World!")
}
