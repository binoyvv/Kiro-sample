package main

import (
	"flag"
	"fmt"
)

func main() {
	// -name flag lets the caller override the default greeting target.
	name := flag.String("name", "World", "Name to greet")
	flag.Parse()

	fmt.Printf("Hello, %s!\n", *name)
}
