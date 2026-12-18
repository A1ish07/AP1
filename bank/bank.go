package bank

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	transactions  []string
}

func NewBankAccount(number, holder string) *BankAccount {
	return &BankAccount{
		AccountNumber: number,
		HolderName:    holder,
	}
}

func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("deposit amount must be positive")
	}

	a.Balance += amount
	a.transactions = append(a.transactions,
		fmt.Sprintf("Deposited: %.2f", amount))

	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("withdrawal amount must be positive")
	}

	if amount > a.Balance {
		return fmt.Errorf("insufficient funds")
	}

	a.Balance -= amount
	a.transactions = append(a.transactions,
		fmt.Sprintf("Withdrawn: %.2f", amount))

	return nil
}

func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}

func readAmount(scanner *bufio.Scanner) (float64, error) {
	fmt.Print("Amount: ")
	scanner.Scan()
	return strconv.ParseFloat(strings.TrimSpace(scanner.Text()), 64)
}

func Run(a *BankAccount, scanner *bufio.Scanner) {
	for {
		fmt.Println("=== Bank ===")
		fmt.Println("1. Deposit  2. Withdraw  3. Balance  4. History  0. Back")
		fmt.Print("> ")
		if !scanner.Scan() {
			return
		}

		choice := strings.TrimSpace(scanner.Text())
		switch choice {
		case "1", "2":
			amount, err := readAmount(scanner)
			if err != nil {
				fmt.Println("Error: invalid amount")
				continue
			}
			if choice == "1" {
				err = a.Deposit(amount)
			} else {
				err = a.Withdraw(amount)
			}
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Done.")
			}
		case "3":
			fmt.Printf("Balance: %.2f\n", a.GetBalance())
		case "4":
			if len(a.transactions) == 0 {
				fmt.Println("No transactions.")
			}
			for _, t := range a.transactions {
				fmt.Println(t)
			}
		case "0":
			return
		default:
			fmt.Println("Unknown option")
		}
	}
}
