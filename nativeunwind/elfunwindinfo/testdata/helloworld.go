// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package main

import "fmt"

// leaf has no locals and calls nothing, so the compiler gives it no frame.
//
//go:noinline
func leaf(x int) int {
	return x*3 + 1
}

func sayHi() {
	fmt.Println("Hello World", leaf(2))
}

func main() {
	sayHi()
}
