// hola.go
package main

import (
	"fmt"
	"runtime"
)

func main() {
	fmt.Println("Hola desde Go", runtime.Version())
	fmt.Println("Sistema:", runtime.GOOS, runtime.GOARCH)
}
