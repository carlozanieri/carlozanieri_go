package main

import (
	"database/sql"
	"html/template"
	"log"
	"net/http"

	_ "github.com/mattn/go-sqlite3"
)

// User rappresenta una riga della tabella users
type User struct {
	ID    int
	Name  string
	Email string
}

func main() {
	// 1. Apri la connessione al database
	db, err := sql.Open("sqlite3", "./data.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// 2. Gestore della rotta principale "/"
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Legge tutti gli utenti dal database
		rows, err := db.Query("SELECT id, name, email FROM users")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var users []User
		for rows.Next() {
			var u User
			if err := rows.Scan(&u.ID, &u.Name, &u.Email); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			users = append(users, u)
		}

		// 3. Carica il template HTML
		tmpl, err := template.ParseFiles("templates/index.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// 4. Esegue il template passando la lista utenti
		err = tmpl.Execute(w, users)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	// 5. Avvia il server
	log.Println("Server avviato su http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
