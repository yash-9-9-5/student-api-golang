package storage

type Storage interface {

	CreateStudent(name string, email string, age int) (int64, error) // Create a new student and return the ID
	
}