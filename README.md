# goLearn

A beginner-friendly Go learning repository with hands-on lessons covering Go fundamentals, from basic syntax to variables, types, formatted output, concurrency, HTTP servers, and more.

[![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://golang.org/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg?style=for-the-badge)](https://opensource.org/licenses/MIT)
[![GitHub last commit](https://img.shields.io/github/last-commit/AkhatorEnosa/goLearn?style=for-the-badge)](https://github.com/AkhatorEnosa/goLearn/commits/main)

---

## Table of Contents

- [About](#about)
- [Prerequisites](#prerequisites)
- [Project Structure](#project-structure)
- [Lessons Overview](#lessons-overview)
- [How to Run](#how-to-run)
- [Contributing](#contributing)
- [License](#license)
- [Author](#author)

---

## About

**goLearn** is a personal Go learning journey. Each lesson is a standalone Go program designed to teach a specific concept through practical examples. Whether you're just starting with Go or brushing up on the basics, this repository provides clear, runnable code snippets to help you learn by doing.

---

## Prerequisites

Before running the lessons, make sure you have [Go](https://golang.org/doc/install) installed on your machine.

Verify your installation:

```bash
go version
```

---

## Project Structure

```
goLearn/
├── README.md
├── lesson1/
│   └── main.go          # Lesson 1: Hello World & basic printing
├── lesson2/
│   └── main.go          # Lesson 2: Variables, types, and formatted output
├── lesson3/
│   └── main.go          # Lesson 3: Tip calculator with user input
├── lesson4/
│   └── main.go          # Lesson 4: Conditionals (if/else, switch)
├── lesson5/
│   └── main.go          # Lesson 5: For loops (number guessing game)
├── lesson6/
│   └── main.go          # Lesson 6: Slices (shopping list)
├── lesson7/
│   └── main.go          # Lesson 7: Maps (key-value pairs)
├── lesson8/
│   └── main.go          # Lesson 8: Functions (formatTask, canCompleteTask)
├── lesson9/
│   └── main.go          # Lesson 9: Structs & Pointers
├── lesson10/
│   └── main.go          # Lesson 10: Error Handling
├── lesson11/
│   └── main.go          # Lesson 11: Concurrency (Goroutines & Channels)
├── lesson11.1/
│   └── main.go          # Lesson 11.1: Concurrency with sync.WaitGroup & channel ranging
├── lesson12/
│   └── main.go          # Lesson 12: HTTP Server (net/http)
├── mini-project1/
│   └── main.go          # Mini Project 1: Number Guessing Game
├── mini-project2/
│   └── main.go          # Mini Project 2: Interactive CLI To-Do List Manager
├── mini-project3/
│   ├── main.go          # Mini Project 3: Personal Expense Tracker (with File Saving)
│   └── expenses.txt     # Sample expenses data file
└── capstone-project/
    └── main.go          # Capstone Project: Notes REST API (CRUD, JSON, concurrency-safe)
```

---

## Lessons Overview

| Lesson | File | Topics Covered |
|--------|------|----------------|
| **Lesson 1** | `lesson1/main.go` | Package declaration, importing `fmt`, `fmt.Println` for basic output |
| **Lesson 2** | `lesson2/main.go` | Variable declaration, types (`string`, `int`, `float64`, `bool`), `fmt.Printf` with format verbs |
| **Lesson 3** | `lesson3/main.go` | User input with `fmt.Scanln`, arithmetic operations, tip calculator |
| **Lesson 4** | `lesson4/main.go` | Conditionals (`if/else`, `switch`), input validation |
| **Lesson 5** | `lesson5/main.go` | `for` loops, `math/rand/v2`, user input, number guessing game |
| **Lesson 6** | `lesson6/main.go` | Slices, `append`, `range`, dynamic lists |
| **Lesson 7** | `lesson7/main.go` | Maps, key-value pairs, counting items |
| **Lesson 8** | `lesson8/main.go` | Functions, function parameters, return values, boolean logic |
| **Lesson 9** | `lesson9/main.go` | Structs, pointers, methods on structs (value vs pointer receivers) |
| **Lesson 10** | `lesson10/main.go` | Error handling with `errors` and `fmt.Errorf` |
| **Lesson 11** | `lesson11/main.go` | Concurrency, goroutines, channels |
| **Lesson 11.1** | `lesson11.1/main.go` | Concurrency with `sync.WaitGroup`, ranging over channels |
| **Lesson 12** | `lesson12/main.go` | HTTP server with `net/http`, handlers, JSON responses |
| **Mini Project 1** | `mini-project1/main.go` | Number guessing game combining multiple concepts |
| **Mini Project 2** | `mini-project2/main.go` | Interactive CLI To-Do List Manager (slices, switch, user input) |
| **Mini Project 3** | `mini-project3/main.go` | Personal Expense Tracker with file saving, structs, maps, error handling |
| **Capstone Project** | `capstone-project/main.go` | Notes REST API with CRUD operations, JSON, `sync.Mutex` for concurrency safety |

---

## How to Run

Navigate to any lesson or project directory and run the program:

```bash
# Lesson 1
cd lesson1
go run main.go

# Lesson 2
cd lesson2
go run main.go

# Lesson 3
cd lesson3
go run main.go

# Lesson 4
cd lesson4
go run main.go

# Lesson 5
cd lesson5
go run main.go

# Lesson 6
cd lesson6
go run main.go

# Lesson 7
cd lesson7
go run main.go

# Lesson 8
cd lesson8
go run main.go

# Lesson 9
cd lesson9
go run main.go

# Lesson 10
cd lesson10
go run main.go

# Lesson 11
cd lesson11
go run main.go

# Lesson 11.1
cd lesson11.1
go run main.go

# Lesson 12
cd lesson12
go run main.go

# Mini Project 1
cd mini-project1
go run main.go

# Mini Project 2
cd mini-project2
go run main.go

# Mini Project 3
cd mini-project3
go run main.go

# Capstone Project
cd capstone-project
go run main.go
```

### Expected Output

**Lesson 1:**
```
Hello, Osa!
I love to just be.
```

**Lesson 2:**
```
Hello, osa!
 Your current level is 2 and your account balance is $100.50.
 Online status: false
```

**Lesson 3:** (interactive - enter values when prompted)
```
Enter Bill Amount: $100
Enter Tip Percentage: $15
Enter no. of People: 4
Your total bill is $115.00, including a $15.00 tip.
 Each person to pay: $28.75
```

**Lesson 4:** (interactive - enter values when prompted)
```
Enter Bill Amount: $100
Enter Tip Percentage: %15
Enter no. of People: 4
Standard tip.
Your total bill is $115.00, including a $15.00 tip.
 Each person (4) to pay: $28.75
```

**Lesson 5:** (interactive - number guessing game)
```
=== Number Guessing Game ===
Guess a number between 1 and 100: 50
Too low! Total attempts remaining is 9.
...
Spot on! You guessed the secret number! It took you X attempts.
```

**Lesson 6:** (interactive - shopping list)
```
1. Milk.
2. Bread.
3. Eggs.
Add a new item: Apples
Added: Apples
Your list contains 4 items.
...
```

**Lesson 7:** (interactive - item counter)
```
Enter item (or 'done' to finish): apple
Enter item (or 'done' to finish): banana
Enter item (or 'done' to finish): apple
Enter item (or 'done' to finish): done
- apple: 2
- banana: 1
```

**Lesson 8:**
```
1. Learn Python [x]
true
```

**Lesson 9:**
```
Osa - Balance: $370.00
```

**Lesson 10:**
```
Osa - Balance: $370.00
```

**Lesson 11:**
```
[OK] Database responded in 100ms
[OK] Auth responded in 200ms
[OK] Billing responded in 500ms
All service checks complete.
```

**Lesson 11.1:**
```
[OK] Database responded in 100ms
[OK] Billings responded in 150ms
[OK] Auth responded in 200ms
All service checks complete.
```

**Lesson 12:**
```
Server listening on http://localhost:8080
```
(Then visit `http://localhost:8080/health` to see `{"status": "ok"}`)

**Mini Project 1:** (interactive - number guessing game)
```
=== Number Guessing Game ===
Guess a number between 1 and 100: 50
Spot on! You guessed the secret number!
```

**Mini Project 2:** (interactive - to-do list manager)
```
=== To-Do Manager ===
1. Add task
2. View tasks
3. Complete task
4. Delete task
5. Exit
Choose an option: 
```

**Mini Project 3:** (interactive - expense tracker)
```
=== Expense Tracker ===
1. Add expense
2. View summary by category
3. Save to expenses.txt
4. Exit
Choose an option: 
```

**Capstone Project:**
```
Notes API running on http://localhost:8080
```
(Then use HTTP clients to interact with `/health` and `/notes` endpoints)

---

## Contributing

Contributions are welcome! If you'd like to add a new lesson or improve an existing one:

1. Fork the repository
2. Create a new branch (`git checkout -b feature/lesson-name`)
3. Add your lesson in a new `lessonN/` directory with a `main.go` file
4. Commit your changes (`git commit -m "Add lesson N: description"`)
5. Push to the branch (`git push origin feature/lesson-name`)
6. Open a Pull Request

Please follow the existing structure and include a brief comment at the top of your `main.go` explaining what the lesson teaches.

---

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

---

## Author

**AkhatorEnosa**  
[GitHub](https://github.com/AkhatorEnosa) • [Repository](https://github.com/AkhatorEnosa/goLearn)

---

Happy learning! 🚀