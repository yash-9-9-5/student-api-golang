package types

type Student struct { // Student struct to represent a student in the system
	Id    int64
	Name  string `validate:"required"`
	Email string `validate:"required,email"`
	Age   int    `validate:"required,min=0"`
}
