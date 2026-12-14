// Command portwho shows which process, project and container hold a network port.
package main

import (
	"flag"
	"fmt"
)

// version is replaced at build time: make build passes -ldflags "-X main.version=...".
var version = "dev"

func main() {
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println(version)
		return
	}
}
