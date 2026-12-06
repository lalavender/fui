// Command reference-doc writes docs/REFERENCE.md from the component table
// in package fui.
//
//	go run ./cmd/reference-doc > docs/REFERENCE.md
package main

import (
	"fmt"
	"os"

	"fui"
)

func main() {
	fmt.Print(fui.ComponentTable())
	fmt.Fprintln(os.Stderr, len(fui.ReferenceComponents), "components")
}
