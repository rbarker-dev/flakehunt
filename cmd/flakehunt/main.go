// Package main implements the main controller for flakehunt
package main

import (
	"fmt"

	"github.com/rbarker-dev/flakehunt/internal/version"
)

func main() {
	fmt.Printf("Version is: %s", version.Tag())
}
