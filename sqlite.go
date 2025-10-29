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
	id        int
	strumento string
	Price     float64
}

type Album struct {
	id        int
	strumento string
	Price     float64
}

type User struct {
	ID    int
	Name  string
	Email string
}

func connectToSQLiteDB() (*sql.DB, error) {
	db, err := sql.Open("sqlite3", "./product.db")
	if err != nil {
		return nil, err
	}

	// Ping the database to ensure connectivity
	err = db.Ping()
	if err != nil {
		return nil, err
	}

	fmt.Println("Connected to SQLite Database!")
	return db, nil
}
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

func main() {

	db, err := sql.Open("sqlite3", "./product.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	sqlStmt := `
    CREATE TABLE IF NOT EXISTS Product (
			id INTEGER PRIMARY KEY AUTOINCREMENT, 
			strumento TEXT NOT NULL, 
			price REAL NOT NULL
		)`

	_, err = db.Exec(sqlStmt)
	if err != nil {
		log.Fatal(err)
	}
	db2, _ := sql.Open("sqlite3", "./product.db")
	defer db2.Close()

	// insert
	sql_insert := `INSERT INTO Product (strumento, price) VALUES ("mplificato", 349.95), ("microfo", 89.80)`
	_, e := db2.Exec(sql_insert)
	if e != nil {
		log.Fatal(e)
	}

	db3, _ := sql.Open("sqlite3", "./product.db")
	rows, err := db3.Query("SELECT * FROM Product")

	defer rows.Close()

	// An album slice to hold data from returned rows.
	test()

	log.Println("Table 'users' created successfully")
	log.Println("Server attivo su http://0.0.0.0:8080")
	log.Fatal(http.ListenAndServe("0.0.0.0:8080", nil))
}

type TestItem struct {
	Id    string
	Name  string
	Phone string
}

func stampa() {
	db3, _ := sql.Open("sqlite3", "./product.db")
	rows, _ := db3.Query("SELECT * FROM Product")

	defer rows.Close()

	// An album slice to hold data from returned rows.
	var Albums []Album

	// Loop through rows, using Scan to assign column data to struct fields.
	for rows.Next() {

		var alb Album
		log.Println(Albums, &alb.strumento)
		if err := rows.Scan(&alb.id, &alb.strumento, &alb.Price); err != nil {
			Albums = append(Albums, alb)
			//fmt.Println(string(&alb.strumento))

			fmt.Printf("%d %s %f\n", Albums[0], Albums[1], Albums[2])
		}

	}
	return
}
func InitDB(filepath string) *sql.DB {
	db, err := sql.Open("sqlite3", filepath)
	if err != nil {
		panic(err)
	}
	if db == nil {
		panic("db nil")
	}
	return db
}

func CreateTable(db *sql.DB) {
	// create table if not exists
	sql_table := `
	CREATE TABLE IF NOT EXISTS items(
		Id TEXT NOT NULL PRIMARY KEY,
		Name TEXT,
		Phone TEXT,
		InsertedDatetime DATETIME
	);
	`

	_, err := db.Exec(sql_table)
	if err != nil {
		panic(err)
	}
}

func StoreItem(db *sql.DB, items []TestItem) {
	sql_additem := `
	INSERT OR REPLACE INTO items(
		Id,
		Name,
		Phone,
		InsertedDatetime
	) values(?, ?, ?, CURRENT_TIMESTAMP)
	`

	stmt, err := db.Prepare(sql_additem)
	if err != nil {
		panic(err)
	}
	defer stmt.Close()

	for _, item := range items {
		_, err2 := stmt.Exec(item.Id, item.Name, item.Phone)
		if err2 != nil {
			panic(err2)
		}
	}
}

func test() {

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

func ReadItem(db *sql.DB) []TestItem {
	sql_readall := `
	SELECT Id, Name, Phone FROM items
	ORDER BY datetime(InsertedDatetime) DESC
	`

	rows, err := db.Query(sql_readall)
	if err != nil {
		panic(err)
	}
	defer rows.Close()

	var result []TestItem
	for rows.Next() {
		item := TestItem{}
		err2 := rows.Scan(&item.Id, &item.Name, &item.Phone)
		if err2 != nil {
			panic(err2)
		}
		result = append(result, item)
	}
	return result
}
