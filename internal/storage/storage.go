package storage

import "github.com/yash-9-9-5/students-api/internal/types"

type Storage interface {
	CreateStudent(name string, email string, age int) (int64, error) // Create a new student and return the ID

	GetStudentById(id int64) (types.Student, error) // Get a student by ID		
	 
	GetStudents() ([]types.Student, error) // Get a list of all students

	// you can add more methods for updating and deleting students, for example:
	// UpdateStudent(id int64, name string, email string, age int) error
	// DeleteStudent(id int64) error

	// //for using postgres instead of sqlite ,
	// we can implement the Storage interface with a PostgresStorage struct that uses a PostgreSQL database connection.
	// Here's an example of how you might implement this:

	// package storage

	// import (
	// 	"database/sql"
	// 	_ "github.com/lib/pq" // PostgreSQL driver
	// )

	// type PostgresStorage struct {
	// 	db *sql.DB
	// }
}