// Declares the package name. "main" is required for an executable Go program.
package main

// Importing required standard library packages
import (
	"bufio"         // Provides buffered input/output (used to read user input efficiently)
	"encoding/json" // Provides functions for encoding and decoding JSON
	"fmt"           // Provides formatted input/output functions like Println and Printf
	"os"            // Provides OS functionality like file handling and standard input
	"strconv"       // Provides string conversions (e.g., string to float64)
	"strings"       // Provides string manipulation functions
)

// Defines a struct type named Expense
type Expense struct {
	Name     string  `json:"name"`     // Name of the expense (mapped to "name" in JSON)
	Amount   float64 `json:"amount"`   // Amount of the expense (mapped to "amount" in JSON)
	Category string  `json:"category"` // Category of the expense (mapped to "category" in JSON)
}

// Declares a constant variable fileName storing the JSON file name
const fileName = "expenses.json"

// The main function — program execution starts here
func main() {
	expenses := LoadExpenses() // Load existing expenses from file into a slice
	reader := bufio.NewReader(os.Stdin) // Create a buffered reader to read user input from terminal

	// Infinite loop to keep showing the menu until user exits
	for {
		fmt.Println("\n--- Expense Tracker ---") // Print menu header
		fmt.Println("1. Add Expense")             // Menu option 1
		fmt.Println("2. View All Expenses")       // Menu option 2
		fmt.Println("3. View Total Amount Spent") // Menu option 3
		fmt.Println("4. Exit")                    // Menu option 4
		fmt.Print("Choose an option: ")           // Prompt user for input

		input, _ := reader.ReadString('\n') // Read user input until newline
		input = strings.TrimSpace(input)    // Remove leading/trailing whitespace and newline

		// Switch statement to handle user choice
		switch input {
		case "1": // If user selects option 1
			AddExpense(reader, &expenses) // Call AddExpense function and pass pointer to slice
			SaveExpenses(expenses)        // Save updated expenses to file
		case "2": // If user selects option 2
			ViewExpenses(expenses) // Display all recorded expenses
		case "3": // If user selects option 3
			ViewTotal(expenses) // Display total amount spent
		case "4": // If user selects option 4
			fmt.Println("Goodbye!") // Print exit message
			return                  // Exit the program
		default: // If user enters invalid option
			fmt.Println("Invalid option. Please try again.") // Show error message
		}
	}
}

// Function to add a new expense
// Takes a buffered reader for input and a pointer to the expenses slice
func AddExpense(reader *bufio.Reader, expenses *[]Expense) {
	fmt.Print("Enter name: ")               // Prompt for expense name
	name, _ := reader.ReadString('\n')     // Read name input
	name = strings.TrimSpace(name)         // Remove whitespace/newline

	fmt.Print("Enter amount: ")            // Prompt for expense amount
	amountStr, _ := reader.ReadString('\n') // Read amount as string
	amountStr = strings.TrimSpace(amountStr) // Remove whitespace/newline

	amount, err := strconv.ParseFloat(amountStr, 64) // Convert string to float64
	if err != nil || amount < 0 { // Check if conversion failed or amount is negative
		fmt.Println("Invalid amount. Expense not added.") // Print error
		return // Exit function without adding expense
	}

	fmt.Print("Enter category: ")           // Prompt for category
	category, _ := reader.ReadString('\n') // Read category input
	category = strings.TrimSpace(category) // Remove whitespace/newline

	// Append new Expense struct to the slice (dereferenced pointer)
	*expenses = append(*expenses, Expense{
		Name:     name,     // Set Name field
		Amount:   amount,   // Set Amount field
		Category: category, // Set Category field
	})

	fmt.Println("Expense added successfully.") // Confirm success
}

// Function to display all expenses
// Takes a slice of Expense as parameter
func ViewExpenses(expenses []Expense) {
	if len(expenses) == 0 { // Check if slice is empty
		fmt.Println("No expenses recorded.") // Inform user
		return // Exit function
	}

	fmt.Println("\n--- All Expenses ---") // Print header
	for i, exp := range expenses { // Loop through slice with index and value
		fmt.Printf("%d. %s | $%.2f | %s\n", i+1, exp.Name, exp.Amount, exp.Category)
		// Print formatted expense details:
		// i+1 = numbering starting from 1
		// %s = string
		// %.2f = float with 2 decimal places since money figures are rounded to two
	}
	fmt.Printf("Total Expenses: %d\n", len(expenses)) // Print total number of expenses
}

// Function to calculate and display total amount spent
func ViewTotal(expenses []Expense) {
	var total float64 // Declare variable to store total amount
	for _, exp := range expenses { // Loop through all expenses
		total += exp.Amount // Add each expense amount to total
	}
	fmt.Printf("Total Amount Spent: $%.2f\n", total) // Print formatted total
}

// Save expenses to JSON file
func SaveExpenses(expenses []Expense) {
	file, err := os.Create(fileName) // Create (or overwrite) the JSON file
	if err != nil { // Check for file creation error
		fmt.Println("Error saving file:", err) // Print error message
		return // Exit function
	}
	defer file.Close() // Ensure file is closed when function ends

	encoder := json.NewEncoder(file) // Create JSON encoder writing to file
	encoder.SetIndent("", "  ")      // Format JSON with indentation for readability
	encoder.Encode(expenses)         // Encode (write) expenses slice into file as JSON
}

// Load expenses from JSON file
func LoadExpenses() []Expense {
	file, err := os.Open(fileName) // Try to open the JSON file
	if err != nil { // If file doesn't exist or error occurs
		// File doesn't exist yet — return empty slice
		return []Expense{} // Return empty slice instead of nil
	}
	defer file.Close() // Ensure file is closed when function ends

	var expenses []Expense // Declare slice to store decoded expenses
	decoder := json.NewDecoder(file) // Create JSON decoder reading from file
	err = decoder.Decode(&expenses)  // Decode JSON data into expenses slice
	if err != nil { // If decoding fails
		return []Expense{} // Return empty slice
	}

	return expenses // Return loaded expenses
}
