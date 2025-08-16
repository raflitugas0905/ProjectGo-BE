# GoTask v3 — Golang + SQLite (pure-Go driver)

Fitur:
- CRUD tugas (judul, catatan, kategori, due date, prioritas, status)
- SQLite database (`gotask.db`) — cepat & portable
- REST API + UI web vanilla

## Menjalankan (Windows/Mac/Linux)
```bash
cd gotask_v3_fixed
go mod tidy         # unduh dependency modernc.org/sqlite (tanpa CGO)
go run main.go
# buka: http://localhost:8080
```

## Endpoint API
- GET    /api/tasks
- POST   /api/tasks                {title, notes?, category?, due?, priority?}
- PUT    /api/tasks?id=1           {title?, notes?, category?, due?, priority?, done?}
- PATCH  /api/tasks/toggle?id=1
- DELETE /api/tasks?id=1

## Struktur
```
gotask_v3_fixed/
  go.mod
  main.go
  gotask.db            # dibuat otomatis saat run
  public/
    index.html
    style.css
    script.js
```

Driver SQLite yang dipakai: modernc.org/sqlite (pure-Go, tidak butuh gcc/CGO).
