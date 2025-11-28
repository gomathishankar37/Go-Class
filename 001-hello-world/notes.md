# Hello World - Go Program Notes

## File: hello.go

### Go File Extensions
- **`.go`** - Standard Go source file extension
- **`_test.go`** - Go test files (e.g., `hello_test.go`)
- All Go source files must have the `.go` extension

---

## Go Commands Reference

### Basic Commands

#### `go run`
- **Purpose**: Compile and run Go programs in one step
- **Usage**: `go run hello.go`
- **Description**: Quick way to execute Go code without creating a binary
- **Use Case**: Development and testing

#### `go build`
- **Purpose**: Compile packages and dependencies
- **Usage**: `go build hello.go` or `go build`
- **Description**: Creates an executable binary in the current directory
- **Output**: Platform-specific executable (e.g., `hello` on Unix, `hello.exe` on Windows)
- **Options**:
  - `go build -o <name>` - Specify output binary name
  - `go build -v` - Verbose output showing packages being compiled
  - `go build -race` - Enable data race detector

#### `go install`
- **Purpose**: Compile and install packages and dependencies
- **Usage**: `go install`
- **Description**: Builds and installs the binary to `$GOPATH/bin` or `$GOBIN`
- **Use Case**: Installing tools and commands globally

#### `go get`
- **Purpose**: Download and install packages and dependencies
- **Usage**: `go get github.com/user/package`
- **Description**: Adds dependencies to your project
- **Modern Alternative**: `go install package@version` (Go 1.16+)

#### `go mod`
- **Purpose**: Module maintenance
- **Common Commands**:
  - `go mod init <module-name>` - Initialize a new module
  - `go mod tidy` - Add missing and remove unused modules
  - `go mod download` - Download modules to local cache
  - `go mod verify` - Verify dependencies
  - `go mod vendor` - Make vendored copy of dependencies

#### `go test`
- **Purpose**: Run tests
- **Usage**: `go test` or `go test ./...`
- **Options**:
  - `go test -v` - Verbose output
  - `go test -cover` - Code coverage analysis
  - `go test -bench=.` - Run benchmarks
  - `go test -race` - Race condition detection

#### `go fmt`
- **Purpose**: Format Go source code
- **Usage**: `go fmt hello.go` or `go fmt ./...`
- **Description**: Automatically formats code to Go standards
- **Note**: Most editors run this on save

#### `go vet`
- **Purpose**: Examine Go source code and report suspicious constructs
- **Usage**: `go vet hello.go`
- **Description**: Static analysis tool to find potential bugs

#### `go doc`
- **Purpose**: Show documentation for package or symbol
- **Usage**: 
  - `go doc fmt`
  - `go doc fmt.Println`
- **Description**: View package documentation in terminal

#### `go version`
- **Purpose**: Print Go version
- **Usage**: `go version`
- **Description**: Shows installed Go version

#### `go env`
- **Purpose**: Print Go environment information
- **Usage**: `go env` or `go env GOPATH`
- **Description**: Display Go environment variables

### Development vs Production

#### Development
- `go run hello.go` - Quick iteration
- `go test -v` - Run tests with verbose output
- `go fmt ./...` - Format all files
- Enable debugging symbols (default in `go build`)

#### Production/Release Build
```bash
# Basic release build
go build -o myapp

# Optimized release build (smaller binary, no debug info)
go build -ldflags="-s -w" -o myapp

# Cross-compilation for different platforms
GOOS=linux GOARCH=amd64 go build -o myapp-linux
GOOS=windows GOARCH=amd64 go build -o myapp.exe
GOOS=darwin GOARCH=arm64 go build -o myapp-mac-arm64
```

#### Useful Build Flags
- `-ldflags="-s -w"` - Strip debug info and symbol table (smaller binary)
- `-trimpath` - Remove file system paths from binary
- `-race` - Enable race detector (dev/testing only, impacts performance)
- `-gcflags="-m"` - Show compiler optimization decisions

---

## Code Analysis: hello.go

```go
package main

import (
	"fmt"
)

func main() {
	fmt.Println("Hello, World!")
}
```

### Keywords and Concepts

#### `package`
- **Type**: Keyword
- **Description**: Declares the package name for this file
- **Usage**: Every Go file must start with a package declaration
- **`package main`**: Special package that creates an executable program
  - Must contain a `main()` function as the entry point
  - Other packages are used for libraries

#### `main` (package)
- **Type**: Special package name
- **Description**: Indicates this is an executable program, not a library
- **Requirement**: Must have a `main()` function

#### `import`
- **Type**: Keyword
- **Description**: Imports other packages to use in your code
- **Syntax**:
  ```go
  import "fmt"                    // Single import
  import ("fmt"; "time")          // Multiple imports (one line)
  import (                        // Multiple imports (preferred style)
      "fmt"
      "time"
  )
  ```
- **Rules**: Unused imports cause compilation errors

#### `fmt`
- **Type**: Standard library package
- **Full Name**: Format package
- **Description**: Implements formatted I/O with functions similar to C's printf and scanf
- **Common Functions**:
  - `fmt.Println()` - Print with newline
  - `fmt.Print()` - Print without newline
  - `fmt.Printf()` - Formatted print with placeholders
  - `fmt.Sprintf()` - Format and return string
  - `fmt.Scan()` - Read input
  - `fmt.Scanf()` - Formatted input reading

#### `func`
- **Type**: Keyword
- **Description**: Declares a function
- **Syntax**:
  ```go
  func functionName(parameters) returnType {
      // function body
  }
  ```
- **Examples**:
  ```go
  func main() { }                           // No parameters, no return
  func add(a int, b int) int { }           // With parameters and return
  func swap(x, y string) (string, string)  // Multiple returns
  ```

#### `main` (function)
- **Type**: Special function name
- **Description**: Entry point of the executable program
- **Requirements**:
  - Must be in `package main`
  - Takes no arguments
  - Returns no value
  - Program execution starts here

#### `Println`
- **Type**: Function from `fmt` package
- **Full Signature**: `func Println(a ...interface{}) (n int, err error)`
- **Description**: Prints arguments to standard output with spaces between them and a newline at the end
- **Features**:
  - Automatically adds spaces between arguments
  - Adds newline at the end
  - Accepts any number of arguments of any type
- **Related Functions**:
  - `Print()` - No newline at end
  - `Printf()` - Formatted output with format specifiers

---

## Quick Start Commands for This Project

```bash
# Run the program directly
go run hello.go

# Build executable
go build hello.go
./hello  # Run the built executable

# Build with custom name
go build -o my-hello hello.go
./my-hello

# Format the code
go fmt hello.go

# Check for issues
go vet hello.go

# View fmt package documentation
go doc fmt

# View Println function documentation
go doc fmt.Println

# Check Go version
go version

# View Go environment
go env
```

---

## Best Practices

1. **Always format your code**: Use `go fmt` or enable format-on-save in your editor
2. **Use `go vet`**: Catch potential bugs before running
3. **Meaningful names**: Use clear, descriptive names for functions and variables
4. **Package organization**: One package per directory
5. **Error handling**: Always handle errors (Go's idiomatic way)
6. **Testing**: Write tests in `*_test.go` files
7. **Documentation**: Add comments for exported functions and types

---

## Common Gotchas

1. **Unused imports**: Go will not compile if you import packages you don't use
2. **Unused variables**: Declared but unused variables cause compilation errors
3. **Capitalization matters**: 
   - Capitalized names are exported (public)
   - Lowercase names are unexported (private to package)
4. **Automatic semicolons**: Go adds semicolons automatically; opening braces must be on the same line
5. **No implicit type conversion**: Must explicitly convert between types
