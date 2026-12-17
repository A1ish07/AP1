package library

import (
	"bufio"
	"fmt"
	"strings"
)

func ask(scanner *bufio.Scanner, prompt string) string {
	fmt.Print(prompt)
	scanner.Scan()
	return strings.TrimSpace(scanner.Text())
}

func Run(l *Library, scanner *bufio.Scanner) {
	for {
		fmt.Println("=== Library ===")
		fmt.Println("1. Add book  2. Borrow  3. Return  4. List available  0. Back")
		fmt.Print("> ")
		if !scanner.Scan() {
			return
		}

		var err error
		switch strings.TrimSpace(scanner.Text()) {
		case "1":
			id := ask(scanner, "ID: ")
			title := ask(scanner, "Title: ")
			author := ask(scanner, "Author: ")
			err = l.AddBook(Book{ID: id, Title: title, Author: author})
			if err == nil {
				fmt.Println("Book added.")
			}
		case "2":
			err = l.BorrowBook(ask(scanner, "ID: "))
			if err == nil {
				fmt.Println("Book borrowed.")
			}
		case "3":
			err = l.ReturnBook(ask(scanner, "ID: "))
			if err == nil {
				fmt.Println("Book returned.")
			}
		case "4":
			books := l.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No available books.")
			}
			for _, b := range books {
				fmt.Printf("%s: %s (%s)\n", b.ID, b.Title, b.Author)
			}
		case "0":
			return
		default:
			fmt.Println("Unknown option")
		}

		if err != nil {
			fmt.Println("Error:", err)
		}
	}
}
