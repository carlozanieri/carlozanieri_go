package main

import (
	"database/sql"
	"fmt"
	"html/template"
	"log"
	"net/http"

	_ "github.com/mattn/go-sqlite3"
)

type Product struct {
	//id        int
	Strumento string
	Price     float64
}

type PageData struct {
	Title    string
	Page     string
	Products []Product
}

type User struct {
	ID    int
	Name  string
	Email string
}

// Funzione per caricare tutti i template (inclusi i parziali)
func loadTemplates() *template.Template {
	tmpl := template.New("").Funcs(template.FuncMap{})
	// Carica prima tutti i parziali
	tmpl, err := tmpl.ParseGlob("templates/partials/*.html")
	if err != nil {
		log.Fatalf("Errore parsing partials: %v", err)
	}

	// Poi i layout principali (base)
	tmpl, err = tmpl.ParseGlob("templates/base.html")
	if err != nil {
		log.Fatalf("Errore parsing base: %v", err)
	}

	// Infine le pagine specifiche (index, about, ecc.)
	tmpl, err = tmpl.ParseGlob("templates/*.html")
	if err != nil {
		log.Fatalf("Errore parsing pagine: %v", err)
	}

	return tmpl
}

var tmpl = loadTemplates()

func renderTemplate(w http.ResponseWriter, name string, data PageData) {
	err := tmpl.ExecuteTemplate(w, "base", data)
	if err != nil {
		http.Error(w, "Errore rendering template: "+err.Error(), http.StatusInternalServerError)
	}
}

func test() {

	db, err := sql.Open("sqlite3", "./product.db")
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
	//	insertSQL := `INSERT INTO users (name, email) VALUES (?, ?)`
	//	_, _ = db.Exec(insertSQL, "Mario Rossi", "mario@example.com")
	//	_, _ = db.Exec(insertSQL, "Luca Bianchi", "luca@example.com")

	// Leggi tutti i record
	rows, err := db.Query("SELECT id, strumento, price FROM Product")
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	// Stampa tutti i record
	fmt.Println("Elenco utenti:")
	for rows.Next() {
		var u Product
		err := rows.Scan(&u.Strumento, &u.Price)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf(" %s <%f>\n", u.Strumento, u.Price)

	}

	// Verifica errori di iterazione
	if err = rows.Err(); err != nil {
		log.Fatal(err)
	}

}

func main() {
	db, err := sql.Open("sqlite3", "./product.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Legge tutti gli utenti dal database
		rows, err := db.Query("SELECT strumento, price FROM Product")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var products []Product
		for rows.Next() {
			var u Product
			if err := rows.Scan(&u.Strumento, &u.Price); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			products = append(products, u)
		}

		// 3. Carica il template HTML
		tmpl, err := template.ParseFiles("templates/index.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// 4. Esegue il template passando la lista utenti
		err = tmpl.Execute(w, products)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	//test()

	http.HandleFunc("/about", func(w http.ResponseWriter, r *http.Request) {
		data := PageData{
			Title: "Chi Siamo",
			Page:  "about",
		}
		renderTemplate(w, "about.html", data)
	})

	log.Println("Server attivo su http://0.0.0.0:8080")
	log.Fatal(http.ListenAndServe("0.0.0.0:8080", nil))
}
