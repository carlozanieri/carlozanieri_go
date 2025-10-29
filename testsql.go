package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

// Struttura per rappresentare una riga della tabella
type User struct {
	ID    int
	Name  string
	Email string
}

func main() {
	// Connessione al database (crea il file se non esiste)
	db, err := sql.Open("sqlite3", "./example.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Crea una tabella di esempio (solo se non esiste)
	createTableSQL := `CREATE TABLE IF NOT EXISTS users (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        name TEXT NOT NULL,
        email TEXT NOT NULL
    );`
	_, err = db.Exec(createTableSQL)
	if err != nil {
		log.Fatal(err)
	}

	// Inserisci qualche dato di test (solo la prima volta)
	insertSQL := `INSERT INTO users (name, email) VALUES (?, ?)`
	_, _ = db.Exec(insertSQL, "Mario Rossi", "mario@example.com")
	_, _ = db.Exec(insertSQL, "Luca Bianchi", "luca@example.com")

	// Leggi tutti i record
	rows, err := db.Query("SELECT id, name, email FROM users")
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	// Stampa tutti i record
	fmt.Println("Elenco utenti:")
	for rows.Next() {
		var u User
		err := rows.Scan(&u.ID, &u.Name, &u.Email)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%d - %s <%s>\n", u.ID, u.Name, u.Email)
	}

	// Verifica errori di iterazione
	if err = rows.Err(); err != nil {
		log.Fatal(err)
	}
}
