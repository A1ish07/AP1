## Checkpoint – week 2 practice, 19.12.2026

Alisher, SE-2528. On my own (no partner): I wrote my answers first and checked them against my own code.

### Summary

- Ping-pong: answered 6 card(s) (✓ 5, ~ 1, ✗ 0), in writing.
- Bug forecast (on my own): 3 of 3 symptoms forecast right.
- Change race: Hexagon – 3/3 tests in 10:44.
- Recall: 4 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note                                                                                                                                                                |
| --- | -------------------- | ------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1   | go run, menu, go vet | Passed | I ran go run . and tested all menu items. The program worked and returned to the main menu. I entered 0 to exit. Then I ran go vet ./... and it showed no problems. |
| 2   | Library errors       | Passed | I added B1 twice and got a duplicate ID error. I tried to borrow X9 and got a book not found error.                                                                 |
| 3   | Shapes 3-4-5         | Passed | I ran Shapes. The triangle showed Area = 6.00 and Perimeter = 12.00. The hexagon showed Area = 10.39 and Perimeter = 12.00.                                         |
| 4   | Bank edge cases      | Passed | I tried to deposit 0 and withdraw 150 after depositing 100. Both invalid operations were refused. History showed only the successful deposit of 100.                |

- The clearest name, and why: ListAvailableBooks because it clearly explains what the function does.
- The least clear name, and why: p in Triangle.Area() because it is not obvious that it means the semi-perimeter.

#### Requirements sweep

| ID  | Requirement                                                                       | Result | Note |
| --- | --------------------------------------------------------------------------------- | ------ | ---- |
| P1  | Four lowercase packages; only main.go has package main                            | OK     | –    |
| P2  | go run . works and go vet ./... is clean                                          | OK     | –    |
| L1  | Book has ID (string), Title, Author, IsBorrowed (bool)                            | OK     | –    |
| L2  | Library keeps a map[string]Book; NewLibrary() *Library makes the map              | OK     | –    |
| L3  | AddBook refuses a duplicate ID                                                    | OK     | –    |
| L4  | BorrowBook refuses a missing or already borrowed book                             | OK     | –    |
| L5  | ReturnBook refuses a missing or not borrowed book                                 | OK     | –    |
| L6  | ListAvailableBooks shows only books that are not borrowed                         | OK     | –    |
| L7  | Menu: Add, Borrow, Return, List available, Back                                   | OK     | –    |
| S1  | Shape interface with Area() and Perimeter() (float64)                             | OK     | –    |
| S2  | Rectangle, Circle, Square, Triangle implement Shape; triangle uses Heron          | OK     | –    |
| S3  | One []Shape loop prints type, area, perimeter with 2 decimals                     | OK     | –    |
| C1  | Employee interface with GetDetails() string                                       | OK     | –    |
| C2  | FullTimeEmployee and PartTimeEmployee both implement Employee                     | OK     | –    |
| C3  | Company keeps map[uint64]Employee; NewCompany() *Company                          | OK     | –    |
| C4  | AddEmployee refuses a duplicate ID                                                | OK     | –    |
| C5  | ListEmployees prints the details of every employee                                | OK     | –    |
| B1  | BankAccount has AccountNumber, HolderName, Balance (float64), a transaction slice | OK     | –    |
| B2  | Deposit refuses 0 and negative amounts                                            | OK     | –    |
| B3  | Withdraw refuses 0, negative and more than the balance                            | OK     | –    |
| B4  | GetBalance() returns the balance                                                  | OK     | –    |
| B5  | Only successful operations go into the history                                    | OK     | –    |
| B6  | Menu: Deposit, Withdraw, Balance, Transaction history, Back                       | OK     | –    |

### Fix before Sunday 23:59

- [x] C5 – fixed it _(Ping-pong: Which GetDetails?)_

### Ping-pong cards I answered

| Card                     | Req. | Topic                 | Result | My prediction or written answer                                                                                                                                                                                                                                                  | Did what A1 asks |
| ------------------------ | ---- | --------------------- | ------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------- |
| x = append(x, …)         | B5   | Slices and append     | ✓      | In bank.go, I use append() in the Deposit() and Withdraw() methods to add transactions to the history. I must assign the result back to a.transactions because append() returns an updated slice. Without the assignment, the transaction history will not be updated correctly. | yes              |
| Same employee twice      | C4   | Maps                  | ✓      | Error: employee with ID 1 already exists. The key type is uint64. The value type is Employee.                                                                                                                                                                                    | yes              |
| A book that is not there | L4   | Errors and edge cases | ✓      | Error 1): book X9 not found. 2) Book B1 is not borrowed                                                                                                                                                                                                                          | yes              |
| Remove one star          | B2   | Pointer receivers     | ✓      | In bank.go, Deposit() uses a pointer receiver. Without * it can change only a copy. The real balance will not change. With * the balance changes.                                                                                                                                | yes              |
| Which GetDetails?        | C5   | Interfaces            | ~      | Go calls GetDetails() for each employee. Full time and part time employees have different details.MonthlySalary does not work because e is an Employee.                                                                                                                          | no               |
| Same list twice?         | L6   | Maps                  | ✓      | I think the books may appear in a different order each time. The map does not keep the insertion order. Go can print the books in any order, even if I add them in the same order.                                                                                               | yes              |

### Bug forecast – on my own

| Bug                | My forecast                                                                                                                                                      | What I saw                                                                                                          | Result |
| ------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------- | ------ |
| Upside-down list   | The List Available action will show borrowed books instead of available books. Books that are not borrowed will disappear from the list.                         | The program ran successfully. Go vet showed no problems. The list showed borrowed books instead of available books. | ✓      |
| Friendly overdraft | The List Available action will show borrowed books instead of available books. Books that are not borrowed will disappear from the list.                         | The program ran successfully. Go vet showed no problems. The list showed borrowed books instead of available books. | ✓      |
| Wrong key          | The program may not detect duplicate book IDs correctly. I will see this in the Library menu when I try to add a book with an existing ID but a different title. | The program allowed a duplicate ID because it checked the title instead. Go vet showed no problems.                 | ✓      |

### Recall – my code from memory

| Question                                                                       | My answer                 | Result |
| ------------------------------------------------------------------------------ | ------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | transactions []string     | ✓      |
| The exact error message when you borrow a book that does not exist.            | Error: book X9 not found. | ~      |
| Which of your BankAccount methods have a pointer receiver?                     | Deposit() and Withdraw()  | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | Using %T in fmt.Printf(). | ✓      |
| Key type and value type of the map in Company.                                 | uint64 / Employee         | ✓      |

### To revise before the Defence Quiz

- Nothing marked weak today.

### What I changed after the checkpoint

(Write it here after you fix things, then commit.)