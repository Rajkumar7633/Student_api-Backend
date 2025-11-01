package sqlite

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	config "github.com/Rajkumar7633/students-api/internal/confg"
	_ "github.com/mattn/go-sqlite3"
)

type Sqlite struct {
	Db *sql.DB
}

func New(cfg *config.Config) (*Sqlite, error) {
	// driver name is "sqlite3" (note spelling) as provided by mattn/go-sqlite3
	// ensure parent directory exists
	dir := filepath.Dir(cfg.StoragePath)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("unable to create directory %s: %w", dir, err)
		}
	}

	db, err := sql.Open("sqlite3", cfg.StoragePath)
	if err != nil {

		return nil, fmt.Errorf("unable to open database file: %w", err)
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS students (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT,
	email TEXT,
	age INTEGER

	)`)

	if err != nil {
		return nil, err

	}

	return &Sqlite{
		Db: db,
	}, nil
}

// CreateStudent inserts a new student and returns the inserted row ID.
func (s *Sqlite) CreateStudent(name string, email string, age int) (int64, error) {
	res, err := s.Db.Exec(`INSERT INTO students(name, email, age) VALUES(?, ?, ?)`, name, email, age)
	if err != nil {
		return 0, fmt.Errorf("insert student: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("last insert id: %w", err)
	}
	return id, nil
}
