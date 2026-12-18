package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/A1ish07/assignment1/bank"
	"github.com/A1ish07/assignment1/company"
	"github.com/A1ish07/assignment1/library"
	"github.com/A1ish07/assignment1/shapes"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	lib := library.NewLibrary()
	acc := bank.NewBankAccount("KZ001", "Alish")

	for {
		fmt.Println("1. Library  2. Shapes  3. Company  4. Bank  0. Exit")
		fmt.Print("> ")
		if !scanner.Scan() {
			return
		}

		switch scanner.Text() {
		case "1":
			library.Run(lib, scanner)
		case "2":
			shapes.Run()
		case "3":
			company.Run()
		case "4":
			bank.Run(acc, scanner)
		case "0":
			return
		default:
			fmt.Println("Unknown option")
		}
	}
}
