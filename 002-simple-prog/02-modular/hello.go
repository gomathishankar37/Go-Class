package hello

import (
	"fmt"
	"strings"
)

func Greet(name string) string {
	return fmt.Sprintf("Hola, %s", name)
}

func GreetMany(names []string) string {
	if len(names) == 0 {
		names = []string{"World"}
	} 
	return "Heyo, " + strings.Join(names, ", ") + "!"
}