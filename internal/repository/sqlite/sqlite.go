package sqlite

import (
	"database/sql"

	"github.com/raselofficial/student-api/internal/config"
	"github.com/raselofficial/student-api/internal/types"

	_ "github.com/mattn/go-sqlite3"
)

type SQlite struct {
	Db *sql.DB
}

func NewDB(cfg *config.ConfigStruct) (*SQlite, error) {
	db, err := sql.Open("sqlite3", cfg.StoragePath)

	if err != nil {
		return nil, err
	}

	// Create the students table if it doesn't exist
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS students (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL,
	email TEXT NOT NULL UNIQUE,
	age INTEGER NOT NULL
	)`)

	if err != nil {
		return nil, err
	}

	return &SQlite{
		Db: db,
	}, nil
}

// Implement the method
func (s *SQlite) CreateStudent(name string, email string, age int) (int64, error) {

	stmt, err := s.Db.Prepare(`
	INSERT INTO students (name, email, age) VALUES (?, ?, ?)
	`)

	if err != nil {
		return 0, err
	}

	defer stmt.Close()

	result, err := stmt.Exec(name, email, age)

	if err != nil {
		return 0, err
	}

	lastId, err := result.LastInsertId()

	if err != nil {
		return 0, err
	}

	return lastId, nil
}

func (s *SQlite) GetStudentById(id int64) (types.Student, error) {
	smt, err := s.Db.Prepare(`
	SELECT * FROM students WHERE id = ? LIMIT 1
	`)

	if err != nil {
		return types.Student{}, err
	}

	defer smt.Close()

	var student types.Student

	row := smt.QueryRow(id)
	if err := row.Scan(&student.Id, &student.Name, &student.Email, &student.Age); err != nil {

		if err == sql.ErrNoRows {
			return types.Student{}, nil
		}
		return types.Student{}, err
	}
	return student, nil
}
