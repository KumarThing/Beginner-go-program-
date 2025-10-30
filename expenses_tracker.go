package main
import (
	"fmt"
	"encoding/json"
	"os"
	"bufio"
	"strings"
	"strconv"
)
type Expenses struct {
	Name string
	Category string
	Price int
}
func main() {
	reader:= bufio.NewReader(os.Stdin)
	var expenses [] Expenses

	fmt.Println("\nWelcome to Expenses tracker.\n")
	fmt.Println(`
- add expenses
- show expenses
- total
- filter
- save
- load
- exit
`)

for {
	input,_ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	if input == "add expenses" {

	fmt.Print("Enter expenses name: ")
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)
//if name already exist

	exists := false

	for _, item := range expenses {
		if strings.EqualFold(name, item.Name) {
			exists = true
		}
	}
	if exists {
		fmt.Println("Name already exists.\n")
		continue
	}

	fmt.Print("Enter expenses category: ")
	category, _ := reader.ReadString('\n')
	category = strings.TrimSpace(category)

	fmt.Print("Enter amount: ")
	amountStr ,_ := reader.ReadString('\n')
	amountStr = strings.TrimSpace(amountStr)

	amount, err := strconv.Atoi(amountStr) 
	if err != nil {
		fmt.Println("Error. Enter a correct amount Number.")
		continue
	}
	 expenses = append(expenses, Expenses{name,category,amount})

	} else if input == "show expenses" {
		fmt.Println("\nExpenses List")

		for i,e := range expenses {
			fmt.Printf("%d. %s ( %s ) - $%d\n",i +1,e.Name, e.Category,e.Price)
		}
	} else if input == "total" {
		if len(expenses) == 0 {
			fmt.Println("Expenses list empty.")
		} else {
			Total := 0
		for _,e := range expenses {
			Total += e.Price
			
		}
		fmt.Printf("Total : $%d",Total)
	}
	} else if input == "filter" {
		if len(expenses) == 0 {
			fmt.Println("Expenses list is empty")
		} else {
			fmt.Print("Enter category: ")

			category,_ := reader.ReadString('\n')
			category = strings.TrimSpace(category)
			total := 0
			found := false
			for _, e := range expenses {
				if strings.EqualFold(category, e.Category) {
					total += e.Price
					found = true

				
				}
			if !found {
				fmt.Println("No expenses foundin this category",category)
			} else {
				fmt.Printf("Total %s for this category is $%d",category,total)
			}
			}
		}
	}  else if input == "save" {
		if len(expenses) == 0 {
			fmt.Println("No data to save for expenses.")
		} else {
			file,err := os.Create("expenses.json")
			if err != nil {
				fmt.Println("Error saving file.",err)
			}
			defer file.Close()

			data,err := json.MarshalIndent(expenses,"", " ")
			if err != nil {
				fmt.Println("Error converting .txt to json",err)
			}
			file.Write(data)
			fmt.Println("Expenses saved.")
		}
	} else if input == "load" {
		
		data,err := os.ReadFile("expenses.json")
			if err != nil {
				fmt.Println("Error loading expenses.json")
			}
			err = json.Unmarshal(data, &expenses)
			if err != nil {
				fmt.Println("Error pasing json",err)
			}
			fmt.Println("expenses.json loaded succesfully.")
		
	} else if input == "exit" {
		fmt.Println("\n Bye bye\n")
		break
	} else {
		fmt.Println("Error, please enter correct operation.")
	}


	fmt.Println(`
- add expenses
- show expenses
- total
- filter
- save
- load
- exit
`)
	

}

}