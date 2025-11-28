package main

import (
	"fmt"
	"os"
)

func main() {
	var i int = 10
	var f float64 = 20.5
	var s string = "Golang"
	
	fmt.Printf("Integer: %d\n", i) // %d for integers
	fmt.Printf("Float: %.2f\n", f) // %.2f for float with 2 decimal places
	fmt.Printf("String: %s\n", s) // %s for strings

	isTrue := true // short declaration for boolean
	fmt.Printf("Boolean: %t\n", isTrue) // %t for booleans

	var c complex128 = complex(2, 3)
	fmt.Printf("Complex: %v\n", c) // %v for default format
	fmt.Printf("Type of c: %T\n", c) // %T for type
	// Using %v to print value in default format
	// they are called as verbs in Go's fmt package

	a := 15

	fmt.Printf("i: %8T", i) // %8T for type with width 8
	fmt.Printf("f: %-10.3f", f) // %-10.3f for float with width 10, left-aligned, 3 decimal places
	fmt.Printf("a: value is %v | Type is %T\n", a, a) // %v and %T together
	fmt.Printf("a: Type is %T | Value is %[1]v\n", a) // %[1]v to refer to first argument again

	a = int(f) // explicit type conversion from float64 to int
	fmt.Printf("Converted a: value is %v | Type is %T\n", a, a)

	var x int
	// x = true not permitted
	if true {
		x = 1
	} else {
		x = 0
	}
	// if else cant be used as expression in Go
	fmt.Printf("x: value is %v | Type is %T\n", x, x)
	var null interface{} = nil // nil cant be untyped
	fmt.Printf("null: value is %v | Type is %T\n", null, null)

	// default zero values
	var defInt int
	var defFloat float64
	var defString string
	var defBool bool
	var defPtr *int

	fmt.Printf("Default int: value is %v | Type is %T\n", defInt, defInt) // default 0
	fmt.Printf("Default float: value is %v | Type is %T\n", defFloat, defFloat) // default 0.0
	fmt.Printf("Default string: value is '%v' | Type is %T\n", defString, defString) // default empty string
	fmt.Printf("Default bool: value is %v | Type is %T\n", defBool, defBool) // default false
	fmt.Printf("Default pointer: value is %v | Type is %T\n", defPtr, defPtr) // default nil pointer
	// nil is used for pointers, slices, maps, interfaces, channels, and function types
	// no unintialized variables in Go


	// Constants, only numeric, string, boolean types - immutable
	const pi float64 = 3.14159
	const greeting string = "Hello, Go!"
	const isGoFun bool = true

	fmt.Printf("Constant pi: value is %v | Type is %T\n", pi, pi)
	fmt.Printf("Constant greeting: value is %v | Type is %T\n", greeting, greeting)
	fmt.Printf("Constant isGoFun: value is %v | Type is %T\n", isGoFun, isGoFun)

	// can be literal or compile-time evaluated
	const radius = 5
	const area = pi * radius * radius // compile-time evaluation
	fmt.Printf("Constant area: value is %v | Type is %T\n", area, area)	

	const (
		statusOK    = 200
		b = 2 * statusOK
		cl = b << 3

		g uint8 = 0x07
		h uint8 = g & 0x03
		t = len("constant string")	
		// u = os.Getpid() // not allowed, runtime function
		// v = math.Sin(1.23) // not allowed, runtime function
		// w = statusOK / 0 // not allowed, division by zero
		// x = greeting + "!" // not allowed, concatenation
		// y = true && false // not allowed, logical operation
		// z = greeting[2:] // not allowed, indexing
	)

	fmt.Printf("Constant b: value is %v | Type is %T\n", b, b)
	fmt.Printf("Constant cl: value is %v | Type is %T\n", cl, cl)
	fmt.Printf("Constant h: value is %v | Type is %T\n", h, h)
	fmt.Printf("Constant t: value is %v | Type is %T\n", t, t)

	var sum float64
	var n int

	// for loop (similar to while)
	for {
		var val float64
		if _, err := fmt.Fscanln(os.Stdin, &val); err != nil { // & for addressof operator
			fmt.Println("Error reading input:", err)
			break
		}
		sum += val
		n++ // increment and there is no ++n
	}
	if n == 0 {
		fmt.Println("No numbers were entered.")
		os.Exit(-1)
	}
	fmt.Printf("Average: %.2f\n", sum/float64(n))
}