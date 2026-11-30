//go:build ignore

package main

import (
	"fmt"

	"github.com/elboletaire/manga-downloader/grabber"
)

func main() {
	for i, a := range grabber.Adapters() {
		fmt.Printf("%d\t%s\t%s\t%s\t%d\n", i+1, a.ID, a.Ecosystem, a.Mode, len(a.Domains))
	}
}
