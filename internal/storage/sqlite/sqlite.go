package sqlite

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
	"github.com/yash-9-9-5/students-api/internal/config"
	"github.com/yash-9-9-5/students-api/internal/types"
)

type Sqlite struct { //type that implements the Storage interface
	Db *sql.DB
}

//you dont need to implement the CreateStudent method here because we are not using it in the main function, we will implement it later when we need to use it in the student handler, for now we just need to create the database and the students table, which is done in the New function below

func New(cfg *config.Config) (*Sqlite, error) { // Open the SQLite database

	db, err := sql.Open("sqlite3", cfg.StoragePath) // Open the SQLite database using the path from the config
	if err != nil {
		return nil, err
	}
	//sql query to create the students table if it doesn't exist, this will ensure that the table is created when the application starts and we can use it to store student data
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS students ( 
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		email TEXT NOT NULL,
		age INTEGER NOT NULL
	)`)
	if err != nil { // if there is an error creating the table, we will return the error
		return nil, err
	}
	return &Sqlite{ // Return a new instance of the Sqlite struct with the database connection
		Db: db,
	}, nil

}

func (s *Sqlite) CreateStudent(name string, email string, age int) (int64, error) { // Create a new student in the database which is attached to the Sqlite struct, this method will be used in the student handler to create a new student in the database when a request is made to the /students endpoint
	//creating a new student in the database using the Exec method of the database connection, we are using a parameterized query to prevent SQL injection attacks, we are passing the name, email and age as parameters to the query

	stmt, err := s.Db.Prepare("INSERT INTO students (name,email,age) VALUES(?,?,?)") // Prepare the SQL statement for execution, this will allow us to execute the same statement multiple times with different parameters, it will also help us to prevent SQL injection attacks by using parameterized queries

	if err != nil { // if there is an error preparing the statement, we will return the error
		return 0, err
	}
	defer stmt.Close()

	result, err := stmt.Exec(name, email, age) // Execute the prepared statement with the provided parameters, this will insert a new student into the database with the given name, email and age
	if err != nil {
		return 0, err
	}

	lastId, err := result.LastInsertId() // Get the ID of the newly inserted student, this will allow us to return the ID of the created student in the response
	if err != nil {
		return 0, err
	}
	return lastId, nil // Return the ID of the newly created student and nil error
}

func (s *Sqlite) GetStudentById(id int64) (types.Student, error) { // Get a student by ID from the database, this method will be used in the student handler to get a student by ID when a request is made to the /students endpoint with a query parameter for the ID
	stmt, err := s.Db.Prepare("SELECT * FROM students WHERE id = ? LIMIT 1")
	if err != nil {
		return types.Student{}, err
	}

	defer stmt.Close()

	var student types.Student // create a variable to hold the student data that we will get from the database, this will allow us to return the student data in the response
	err = stmt.QueryRow(id).Scan(&student.Id, &student.Name, &student.Email, &student.Age)
	if err != nil {
		if err == sql.ErrNoRows {
			return types.Student{}, fmt.Errorf("student not found with id %d", id)
		}
		return types.Student{}, fmt.Errorf("query error : %w", err)
	}

	return student, nil
}
