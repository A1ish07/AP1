package main

import (
	"bufio"
	"os"

	"github.com/A1ish07/assignment1/library"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	l := library.NewLibrary()
	library.Run(l, scanner)
}
