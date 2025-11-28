package main

import (
	"fmt"
	"os"
	"hello" // Importing the hello package
)

func main() {
	fmt.Println(hello.GreetMany(os.Args[1:]))
}