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

type Slider struct {
	ID     int
	Codice string
	Titolo string
}

type Link struct {
	ID     int
	Codice string
	Titolo string
	Link   string
}

func main() {
	// 1. Apri la connessione al database
	db, err := sql.Open("sqlite3", "./product.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	dbs, err := sql.Open("sqlite3", "./casabaldini.db")
	if err != nil {
		log.Fatal(err)
	}
	defer dbs.Close()

	// 2. Gestore della rotta principale "/"
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Legge tutti gli utenti dal database
		rows, err := db.Query("SELECT id, strumento, price FROM Product")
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

	http.HandleFunc("/about", func(w http.ResponseWriter, r *http.Request) {
		// Legge tutti gli utenti dal database
		rows, err := dbs.Query("SELECT id, codice, titolo FROM beb_slider")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var sliders []Slider
		for rows.Next() {
			var u Slider
			if err := rows.Scan(&u.ID, &u.Codice, &u.Titolo); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			sliders = append(sliders, u)
		}

		// 3. Carica il template HTML
		tmpl, err := template.ParseFiles("templates/about.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// 4. Esegue il template passando la lista utenti
		err = tmpl.Execute(w, sliders)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}

	})

	http.HandleFunc("/links", func(w http.ResponseWriter, r *http.Request) {
		// Legge tutti gli utenti dal database
		rows, err := dbs.Query("SELECT id, codice, titolo, link FROM beb_links")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var links []Link
		for rows.Next() {
			var u Link
			if err := rows.Scan(&u.ID, &u.Codice, &u.Titolo, &u.Link); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			links = append(links, u)
		}

		// 3. Carica il template HTML
		tmpl, err := template.ParseFiles("templates/linkutili.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// 4. Esegue il template passando la lista utenti
		err = tmpl.Execute(w, links)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}

	})

	// 5. Avvia il server
	log.Println("Server avviato su http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
