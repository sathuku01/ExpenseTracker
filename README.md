# 🧾 Expense Tracker (Go CLI Application)

A command-line expense tracker written in Go that allows users to:

Add expenses (name, amount, category)

View all recorded expenses

View total amount spent

Persist data across sessions using a JSON file

This project demonstrates key Go concepts such as structs, slices, pointers, file I/O, JSON encoding, and input validation.

Features

Add Expense – Input expense name, amount, and category.

View Expenses – List all expenses with numbering starting from 1.

View Total Spent – Calculate the sum of all expenses.

Persistent Storage – Expenses are saved in expenses.json so data is retained between runs.

Key Concepts and Decisions
# 1️⃣ Persistent Storage

Problem: Initially, expenses were only in memory (var expenses []Expense). Exiting the program erased all data.

Solution: loadExpenses() reads data from expenses.json at startup, and saveExpenses() writes the updated slice to the file after adding a new expense.

Why it matters: Without this, users lose all their data every time the program closes.

JSON Example:

[
  {
    "name": "Coffee",
    "amount": 5,
    "category": "Food"
  }
]

# 2️⃣ Struct Fields and JSON Tags
type Expense struct {
    Name     string  `json:"name"`
    Amount   float64 `json:"amount"`
    Category string  `json:"category"`
}


Capitalized fields: Required because Go’s JSON package can only access exported fields.

❌ Lowercase (name) fields would not appear in JSON.

JSON tags: Control the key names in the saved file.

Without tags, JSON keys would match the struct names (Name instead of name)—less conventional and potentially incompatible with APIs.

# 3️⃣ Zero-Based Indexing (i+1)
for i, e := range expenses {
    fmt.Printf("%d. %s | $%.2f | %s\n", i+1, e.Name, e.Amount, e.Category)
}


Go slices are zero-indexed (0, 1, 2…).

Adding +1 makes numbering user-friendly (1, 2, 3…).

Without i+1: Display starts at 0, which can confuse users and cause errors in operations like delete or edit.

# 4️⃣ Pointers and reader *bufio.Reader
func addExpense(reader *bufio.Reader, expenses *[]Expense)


We pass a pointer to a bufio.Reader, not a single input string.

Reason: addExpense needs to read multiple lines of input (name, amount, category).

reader maintains internal state (buffer, current read position).

name, _ := reader.ReadString('\n')  
amount, _ := reader.ReadString('\n')  


Each ReadString consumes data from the buffer sequentially.

The reader pointer itself does not change, but its internal state advances.

Correct approach: Store the returned strings in variables and use them.

Passing the pointer ensures:

Sequential reading works across multiple calls.

Changes in buffer state are shared across functions.

Unit testing is easier, since we can mock the reader.

# 5️⃣ Input Validation
amount, err := strconv.ParseFloat(amountStr, 64)
if err != nil || amount < 0 {
    fmt.Println("Invalid amount. Expense not added.")
    return
}


Prevents invalid or negative expenses from being added.

Ensures the JSON file remains clean and avoids runtime errors.

File Handling

Saving: os.Create(fileName) overwrites or creates the file. JSON is pretty-printed for readability.

Loading: os.Open(fileName) reads existing expenses. If the file does not exist (first run), an empty slice is returned.

This design ensures safe first-time use and prevents crashes.

Future Improvements

Edit or delete existing expenses

Add timestamps for each expense

Group and summarize expenses by category

Use SQLite for more robust storage

Add CLI flags or a REST API interface

Summary of Key Lessons
Concept	What Happens	Why It Matters	What If Ignored
Exported Fields	JSON can access them	Only exported fields can be marshaled	JSON would be empty
JSON Tags	Control key names	Follow JSON conventions	Keys like "Name" instead of "name"
Pointers	Allows modification of original slice	Updates are reflected in main()	Changes affect only a copy
Zero-Based Indexing	i+1 for display	User-friendly numbering	Users see 0-based list → confusion
File Persistence	Data saved between runs	Prevents data loss	Expenses lost on exit
How to Run
go run main.go


On first run, expenses.json is created automatically.

All added expenses are saved automatically.