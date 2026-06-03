//go:build ignore

// gendoc generates man pages for gorg into man/man1/.
// Run via: mise run gendoc
package main

import (
	"log"
	"os"

	"github.com/rarrifano/gorg/cmd"
	"github.com/spf13/cobra/doc"
)

func main() {
	outDir := "man/man1"
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		log.Fatalf("mkdir %s: %v", outDir, err)
	}

	header := &doc.GenManHeader{
		Title:   "GORG",
		Section: "1",
		Source:  "gorg",
		Manual:  "User Commands",
	}

	root := cmd.RootCmd()
	// Disable the built-in completion command — not useful in man pages.
	root.CompletionOptions.DisableDefaultCmd = true

	if err := doc.GenManTree(root, header, outDir); err != nil {
		log.Fatalf("gen man: %v", err)
	}
	log.Printf("man pages written to %s/", outDir)
}
