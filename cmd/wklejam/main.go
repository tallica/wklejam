package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/tallica/wklejam/internal/version"
)

func main() {
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println(version.String())
		return
	}
	fmt.Fprintln(os.Stderr, "wklejam: nothing here yet")
}
