package main
import (
	"fmt"
	"os"
)

func main() {
	fmt.Println(len(os.Args))
	fmt.Printf("[%s] Arg 1 is %s\n", os.Args[0], os.Args[1])
}