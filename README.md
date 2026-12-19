One Go module with four packages: `library`, `shapes`,
`company` and `bank`, started from a top-level menu in `main.go`.

## How to run

Requires Go. From the `assignment1` folder:

```
go run .
go vet ./...
```

Main menu: `1` Library, `2` Shapes, `3` Company, `4` Bank, `0` Exit.

## Project structure

```
assignment1/
├── main.go      top-level menu
├── library/     books in a map, borrow and return
├── shapes/      Shape interface, four shapes
├── company/     Employee interface, two employee types
├── bank/        one account, transactions slice, menu
├── README.md
├── DECISIONS.md
└── AI_USAGE.md
```

## Sample sessions

### 1. Library

```
=== Library ===
1. Add book  2. Borrow  3. Return  4. List available  0. Back
> 1
ID: B1
Title: Alisher
Author: Alish
Book added.
> 1
ID: B1
Title: 1
Author: 1
Error: book with ID B1 already exists
> 2
ID: B7
Error: book B7 not found
```

### 2. Shapes

```
shapes.Rectangle: Area = 15.00, Perimeter = 16.00
shapes.Circle: Area = 50.27, Perimeter = 25.13
shapes.Square: Area = 25.00, Perimeter = 20.00
shapes.Triangle: Area = 6.00, Perimeter = 12.00
```

### 3. Company

```
Error: employee with ID 1 already exists
Full-time | ID: 1 | Name: Alice | Monthly salary: 3000.00
Part-time | ID: 2 | Name: Bob | Hourly rate: 15.00 | Hours: 80.0 | Earned: 1200.00
```

The order of employees can change between runs, because Go maps have no fixed order.

### 4. Bank

```
=== Bank ===
1. Deposit  2. Withdraw  3. Balance  4. History  0. Back
> 1
Amount: 0
Error: deposit amount must be positive
> 2
Amount: 500
Error: insufficient funds
> 1
Amount: 100
Done.
> 3
Balance: 100.00
> 4
Deposited: 100.00
```
