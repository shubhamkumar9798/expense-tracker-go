package main

import (
	"html/template"
	"net/http"
)

type Expense struct {
	Title    string
	Amount   string
	Category string
}

// storing expenses in array

var expenses []Expense

func main() {

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	http.HandleFunc("/", homePage)
	http.HandleFunc("/add", addExpense)

	println("server started at http://localhost:8080")

	http.ListenAndServe(":8080", nil)
}

func homePage(w http.ResponseWriter, r *http.Request) {

	tmpl, _ := template.ParseFiles("templates/index.html")

	tmpl.Execute(w, expenses)
}

func addExpense(w http.ResponseWriter, r *http.Request) {

	if r.Method == "POST" {

		title := r.FormValue("title")
		amount := r.FormValue("amount")
		category := r.FormValue("category")

		// creating expense object

		newExpense := Expense{
			Title:    title,
			Amount:   amount,
			Category: category,
		}

		// adding into array

		expenses = append(expenses, newExpense)
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}