package main

import (
	"html/template"
	"log"
	"net/http"
)

type Product struct {
	Name  string
	Price float64
}

type PageData struct {
	Title    string
	Page     string
	Products []Product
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

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		data := PageData{
			Title: "Homepage",
			Page:  "index",
			Products: []Product{
				{"Chitarra", 199.99},
				{"Amplificatore", 349.50},
				{"Microfono", 89.90},
			},
		}
		renderTemplate(w, "index.html", data)
	})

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
