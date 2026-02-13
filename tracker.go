package main

import(
	"fmt"
	"os"
	"bufio"
	"strings"
	"strconv"
	"encoding/json"
)

type Expense struct {
	Name string
	Amount float64
	Category string
}

const fileName = "expenses.json"

func main() {
	reader := bufio.NewReader(os.Stdin)
	expenses := LoadExpenses()

	for {
		fmt.Println("\n----------Expense Tracker-----------")
		fmt.Println("1. Add item")
		fmt.Println("2. View expenses")
		fmt.Println("3. Total amount")
		fmt.Println("4. Exit")
		fmt.Print("-------Choose an option: ")
	
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		switch input{
		case "1":
			// fmt.Println("happy")
			AddItem(reader, &expenses)
			SaveExpenses(expenses)
		case "2":
			// fmt.Println("happier")
			viewExpenses(expenses)
		case "3":
			TotalAmount(expenses)

		case "4":
			fmt.Println("Goodbye")
			return
		default:
			fmt.Println("\nInvalid option. Please try again.")
		}
	}	
	
}

func AddItem(reader *bufio.Reader, expenses *[]Expense) {
		fmt.Print("Enter name: ")
		inputName, _ := reader.ReadString('\n')
		inputName = strings.TrimSpace(inputName)
		fmt.Print("Enter amount:")
		inputAmount, _ := reader.ReadString('\n')
		inputAmount = strings.TrimSpace(inputAmount)
		intAmount, err := strconv.ParseFloat(inputAmount, 64)
		if err != nil {
			fmt.Println("\nInvalid amount. Please put a number.")
			return
		}
		fmt.Print("Enter category: ")
		inputCategory, _ := reader.ReadString('\n')
		
		*expenses = append(*expenses, Expense{Name: inputName, Amount: intAmount, Category: inputCategory})
	}

func viewExpenses(expenses []Expense){
	if len(expenses) < 1 {
		fmt.Println("No items available.")
		// return
	}

	for i, exp := range expenses {
		fmt.Printf("%d. %s | %.2f | %s ", i + 1, exp.Name, exp.Amount, exp.Category)
		fmt.Println()
	}
}

func TotalAmount(expenses []Expense) {
	if len(expenses) < 1  {
		fmt.Println("Total amount is: 0")
		return 
	}
	total := 0.0
	for _, exp := range expenses {
		total +=  exp.Amount 
	}
	fmt.Printf("Total amount: %.2f", total)
}

func SaveExpenses(expenses []Expense) {
	file, err := os.Create(fileName)
	if err != nil {
		fmt.Println("Error saving file: ", err)
		return 
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	encoder.Encode(expenses)

}

func LoadExpenses() []Expense {
	file, err := os.Open(fileName)

	if err != nil {
		return []Expense{}
	}
	defer file.Close()

	var expenses []Expense
	decoder := json.NewDecoder(file)
	err = decoder.Decode(&expenses)

	if err != nil {
		return []Expense{}
	}

	return expenses
}