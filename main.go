package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	_ "modernc.org/sqlite"
)

type Task struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	Notes     string `json:"notes"`
	Done      bool   `json:"done"`
	Category  string `json:"category"`
	Due       string `json:"due"`
	Priority  string `json:"priority"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

var db *sql.DB

func main() {
	var err error
	db, err = sql.Open("sqlite", "tasks.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	createTable()

	// Tambahkan route root agar tidak 404
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		enableCORS(w)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, `{"message": "GoTask API running. Available routes: /tasks, /add, /toggle, /delete"}`)
	})

	http.HandleFunc("/tasks", tasksHandler)
	http.HandleFunc("/add", addTask)
	http.HandleFunc("/toggle", toggleTask)
	http.HandleFunc("/delete", deleteTask)

	fmt.Println("GoTask v3 (SQLite) running at http://localhost:8000")
	log.Fatal(http.ListenAndServe(":8000", nil)) // ✅ pakai port 8000
}

func createTable() {
	query := `
    CREATE TABLE IF NOT EXISTS tasks (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        title TEXT,
        notes TEXT,
        done INTEGER,
        category TEXT,
        due TEXT,
        priority TEXT,
        created_at TEXT,
        updated_at TEXT
    );`
	_, err := db.Exec(query)
	if err != nil {
		log.Fatal(err)
	}
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	rows, err := db.Query(`SELECT id,title,notes,done,category,due,priority,created_at,updated_at FROM tasks`)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()

	var tasks []Task
	for rows.Next() {
		var t Task
		var doneInt int
		err := rows.Scan(&t.ID, &t.Title, &t.Notes, &doneInt, &t.Category, &t.Due, &t.Priority, &t.CreatedAt, &t.UpdatedAt)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		t.Done = doneInt == 1
		tasks = append(tasks, t)
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(tasks)
}

func addTask(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	if r.Method != http.MethodPost {
		http.Error(w, "use POST", http.StatusMethodNotAllowed)
		return
	}
	var t Task
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	now := nowStr()
	res, err := db.Exec(`INSERT INTO tasks(title,notes,done,category,due,priority,created_at,updated_at)
        VALUES(?,?,?,?,?,?,?,?)`, t.Title, t.Notes, boolToInt(t.Done), t.Category, t.Due, t.Priority, now, now)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	id, _ := res.LastInsertId()
	t.ID = id
	t.CreatedAt, t.UpdatedAt = now, now

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(t)
}

func toggleTask(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	idStr := r.URL.Query().Get("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "missing id", http.StatusBadRequest)
		return
	}
	var doneInt int
	err = db.QueryRow(`SELECT done FROM tasks WHERE id=?`, id).Scan(&doneInt)
	if err == sql.ErrNoRows {
		http.NotFound(w, r)
		return
	} else if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	newDone := 1
	if doneInt == 1 {
		newDone = 0
	}
	_, err = db.Exec(`UPDATE tasks SET done=?, updated_at=? WHERE id=?`, newDone, nowStr(), id)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	var t Task
	err = db.QueryRow(`SELECT id,title,notes,done,category,due,priority,created_at,updated_at FROM tasks WHERE id=?`, id).
		Scan(&t.ID, &t.Title, &t.Notes, &doneInt, &t.Category, &t.Due, &t.Priority, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	t.Done = doneInt == 1
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(t)
}

func deleteTask(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	idStr := r.URL.Query().Get("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "missing id", http.StatusBadRequest)
		return
	}
	_, err = db.Exec(`DELETE FROM tasks WHERE id=?`, id)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func nowStr() string {
	return time.Now().Format(time.RFC3339)
}

func enableCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}
