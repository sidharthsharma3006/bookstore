package main

import (
    "database/sql"
    "encoding/json"
    "fmt"
    "log"
    "net/http" 
	"os"
	"time"

    "github.com/gorilla/mux"
    _ "github.com/go-sql-driver/mysql"
	"github.com/gorilla/handlers"
)

var db *sql.DB

func main() {
    // Connect to MySQL server (no DB yet)
	user := os.Getenv("MYSQL_USER")
    pass := os.Getenv("MYSQL_PASSWORD")
    host := os.Getenv("MYSQL_HOST")
	dsn := fmt.Sprintf("%s:%s@tcp(%s:3306)/", user, pass, host)
	tmpDB, err := connectWithRetry(dsn, 10)
	if err != nil {
		log.Fatal(err)
	}
	defer tmpDB.Close()

    // Create database if not exists
    _, err = tmpDB.Exec("CREATE DATABASE IF NOT EXISTS bookstore")
    if err != nil {
        log.Fatal("Error creating database:", err)
    }
    fmt.Println("Database created or already exists")

    // Connect to bookstore DB and assign to global db
    dsnBookstore := fmt.Sprintf("%s:%s@tcp(%s:3306)/bookstore", user, pass,host)
    db, err = connectWithRetry(dsnBookstore,10)
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()

    // Create table if not exists
    _, err = db.Exec(`
        CREATE TABLE IF NOT EXISTS books (
            id INT AUTO_INCREMENT PRIMARY KEY,
            title VARCHAR(255),
            author VARCHAR(255)
        )
    `)
    if err != nil {
        log.Fatal("Error creating table:", err)
    }
    fmt.Println("Table created or already exists")

    // Setup routes
    router := mux.NewRouter()
    router.HandleFunc("/books", getBooks).Methods("GET")
    router.HandleFunc("/books", createBook).Methods("POST")

    corsHandler := handlers.CORS(
        handlers.AllowedOrigins([]string{"*"}), // allow all origins
        handlers.AllowedMethods([]string{"GET", "POST", "OPTIONS"}),
        handlers.AllowedHeaders([]string{"Content-Type"}),
    )(router)

    fmt.Println("Server running on port 8080")
    log.Fatal(http.ListenAndServe(":8080", corsHandler))
}

type Book struct {
    ID     int    `json:"id"`
    Title  string `json:"title"`
    Author string `json:"author"`
}

func getBooks(w http.ResponseWriter, r *http.Request) {
    rows, err := db.Query("SELECT id, title, author FROM books")
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    defer rows.Close()

    books := []Book{}  // always initialized to empty array
    for rows.Next() {
        var b Book
        if err := rows.Scan(&b.ID, &b.Title, &b.Author); err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        books = append(books, b)
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(books) // better than fmt.Fprintf
}

func createBook(w http.ResponseWriter, r *http.Request) {
    title := r.URL.Query().Get("title")
    author := r.URL.Query().Get("author")

    _, err := db.Exec("INSERT INTO books (title, author) VALUES (?, ?)", title, author)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    w.WriteHeader(http.StatusCreated)
    fmt.Fprintf(w, "Book added successfully")
} 

func connectWithRetry(dsn string, maxRetries int) (*sql.DB, error) {
    var db *sql.DB
    var err error
    for i := 0; i < maxRetries; i++ {
        db, err = sql.Open("mysql", dsn)
        if err == nil {
            err = db.Ping()
            if err == nil {
                return db, nil
            }
        }
        log.Printf("MySQL not ready (attempt %d/%d): %v", i+1, maxRetries, err)
        time.Sleep(3 * time.Second)
    }
    return nil, fmt.Errorf("could not connect to MySQL after %d retries: %v", maxRetries, err)
}
