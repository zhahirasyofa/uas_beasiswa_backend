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
	_ "github.com/lib/pq"
)

// Struktur Data
type Scholarship struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Quota       int    `json:"quota"`
	Amount      int    `json:"amount"`
}

var db *sql.DB

func main() {
	// 1. KONEKSI DATABASE DENGAN RETRY LOGIC (Biar gak crash pas start)
	var err error
	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		os.Getenv("DB_HOST"), os.Getenv("DB_PORT"), os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD"), os.Getenv("DB_NAME"))

	for i := 0; i < 10; i++ {
		fmt.Println("⏳ Mencoba konek ke Postgres...")
		db, err = sql.Open("postgres", connStr)
		if err == nil {
			err = db.Ping()
			if err == nil {
				fmt.Println("✅ Berhasil konek ke Postgres!")
				break
			}
		}
		time.Sleep(5 * time.Second)
	}

	if err != nil {
		log.Fatal("❌ Gagal konek ke DB setelah retry:", err)
	}

	// 2. AUTO MIGRATE (BIKIN TABEL OTOMATIS)
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS scholarships (
		id SERIAL PRIMARY KEY,
		title TEXT NOT NULL,
		description TEXT,
		quota INT,
		amount INT
	);`

	_, err = db.Exec(createTableSQL)
	if err != nil {
		log.Fatal("❌ Gagal membuat tabel:", err)
	}
	fmt.Println("✅ Tabel 'scholarships' siap digunakan!")

	// 3. ROUTING
	r := mux.NewRouter()
	r.HandleFunc("/scholarships", getScholarships).Methods("GET")
	r.HandleFunc("/scholarships", createScholarship).Methods("POST")
	r.HandleFunc("/scholarships/{id}", deleteScholarship).Methods("DELETE")
	// Tambahan Endpoint Update (PUT) buat Admin
	r.HandleFunc("/scholarships/{id}", updateScholarship).Methods("PUT")

	fmt.Println("🚀 Scholarship Service running on port 8081")
	log.Fatal(http.ListenAndServe(":8081", r))
}

// --- HANDLERS ---

func getScholarships(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, title, description, quota, amount FROM scholarships")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	scholarships := []Scholarship{}
	for rows.Next() {
		var s Scholarship
		if err := rows.Scan(&s.ID, &s.Title, &s.Description, &s.Quota, &s.Amount); err != nil {
			continue
		}
		scholarships = append(scholarships, s)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(scholarships)
}

func createScholarship(w http.ResponseWriter, r *http.Request) {
	var s Scholarship
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Syntax Postgres pake $1, $2, dst.
	err := db.QueryRow(
		"INSERT INTO scholarships (title, description, quota, amount) VALUES ($1, $2, $3, $4) RETURNING id",
		s.Title, s.Description, s.Quota, s.Amount,
	).Scan(&s.ID)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(s)
}

func updateScholarship(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var s Scholarship
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	_, err := db.Exec(
		"UPDATE scholarships SET title=$1, description=$2, quota=$3, amount=$4 WHERE id=$5",
		s.Title, s.Description, s.Quota, s.Amount, id,
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Beasiswa updated"})
}

func deleteScholarship(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	_, err := db.Exec("DELETE FROM scholarships WHERE id=$1", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Beasiswa deleted"})
}