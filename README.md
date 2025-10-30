Expenses Tracker (Go CLI App)

A simple command-line Expense Tracker written in Go that allows you to record, view, filter, and save your daily expenses.
It supports JSON-based saving and loading, so your data persists across sessions.

🚀 Features

➕ Add Expenses — Add a new expense with a name, category, and amount.

📋 Show Expenses — View all recorded expenses in a clean list format.

💰 Total — Calculate the total sum of all expenses.

🔍 Filter — View and total expenses by category.

💾 Save — Save your expenses to a local JSON file (expenses.json).

📂 Load — Load your previously saved expenses from the JSON file.

❌ Exit — Exit the program safely.

🛠️ Requirements

Go
 version 1.18 or higher

⚙️ Installation

Clone the repository

git clone https://github.com/yourusername/expenses-tracker-go.git
cd expenses-tracker-go


Run the program

go run main.go

🧩 How to Use

When you start the program, you’ll see this menu:

Welcome to Expenses tracker.

- add expenses
- show expenses
- total
- filter
- save
- load
- exit

➕ Add Expenses

Type:

add expenses


Then enter:

Expense name (e.g., Coffee)

Category (e.g., Food)

Amount (e.g., 5)

If an expense name already exists, you’ll be notified.

📋 Show Expenses

Type:

show expenses


You’ll see a list like:

1. Coffee (Food) - $5
2. Taxi (Transport) - $10

💰 Total Expenses

Type:

total


Output:

Total: $15

🔍 Filter by Category

Type:

filter


Then enter a category name (e.g., Food):

Total Food for this category is $5

💾 Save Expenses

Type:

save


This will create or overwrite a file named expenses.json in the same directory.

Example expenses.json content:

[
 {
  "Name": "Coffee",
  "Category": "Food",
  "Price": 5
 },
 {
  "Name": "Taxi",
  "Category": "Transport",
  "Price": 10
 }
]

📂 Load Expenses

Type:

load


This reads data back from expenses.json into the program.

❌ Exit

Type:

exit


Gracefully quits the program.

⚠️ Notes

Expense names are case-insensitive (e.g., “Coffee” and “coffee” are treated the same).

The save and load commands work with the expenses.json file in the current directory.

Make sure to save before exiting to avoid losing unsaved data.
