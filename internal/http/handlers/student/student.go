package student

import (
	"encoding/json"
	"errors"
	"io"
	"strconv"

	"log/slog"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/yash-9-9-5/students-api/internal/storage"
	"github.com/yash-9-9-5/students-api/internal/types"
	"github.com/yash-9-9-5/students-api/internal/utils/response"
)

func New(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) { // register a handler function for the /students endpoint, it will be called when a request is made to this endpoint
		slog.Info("Creating student")
		var student types.Student

		err := json.NewDecoder(r.Body).Decode(&student) // decode the request body into the student struct, this will allow us to access the data sent in the request body

		if errors.Is(err, io.EOF) { // if the request body is empty, return a bad request error
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(errors.New("Request body is empty"))) // write a json response with the error message and a bad request status code
			return
		}

		if err != nil { // if there was an error decoding the request body, return a bad request error
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err)) // write a json response with the error message and a bad request status code
			return
		}

		//request validation
		// validate the student struct using the validate package, this will allow us to ensure that the data sent in the request body is valid and meets the requirements specified in the struct tags
		validator := validator.New()
		err = validator.Struct(student)
		if err != nil {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err))
			return
		}

		lastid, err := storage.CreateStudent( // call the CreateStudent method of the storage interface to create a new student in the database, we are passing the name, email and age of the student as parameters to the method
			student.Name,
			student.Email,
			student.Age,
		)

		slog.Info("Student created successfully", slog.Int64("id", lastid)) // log a message indicating that the student was created successfully, we are also logging the ID of the created student

		if err != nil { // if there was an error creating the student, return an internal server error
			response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(err)) // write a json response with the error message and an internal server error status code
			return
		}

		response.WriteJson(w, http.StatusCreated, map[string]int64{"id": lastid}) // write a json response with a success message and a created status code, this indicates that the student was created successfully, in a real application, you would typically save the student to a database and return the created student in the response}

	}

}

// GetById is a handler function to get a student by id. It is called when a GET request is made to the /api/students/{id} endpoint, for example: /api/students/1
func GetById(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		id := r.PathValue("id")
		slog.Info("Getting student by id", slog.String("id", id))

		intId, err := strconv.ParseInt(id, 10, 64) // convert the id from string to int64, this will allow us to use the id to query the database for the student
		if err != nil {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(errors.New("Invalid id"))) // write a json response with the error message and a bad request status code
			return
		}
		student, err := storage.GetStudentById(intId)
		if err != nil {
			slog.Error("Error getting student by id", slog.String("id", id))
			response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}

		response.WriteJson(w, http.StatusOK, student) // write a json response with the student data and an OK status code, this indicates that the student was retrieved successfully, in a real application, you would typically query the database for the student and return the student data in the response
	}
}

func GetList(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		slog.Info("Getting list of students")

		// in a real application, you would typically query the database for the list of students and return the student data in the response
		// for example, you could add a GetStudents method to the storage interface that returns a list of students, and then call that method here to get the list of students from the database and return it in the response

		students, err := storage.GetStudents()
		if err != nil {
			slog.Error("Error getting list of students", slog.String("error", err.Error()))
			response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}

		response.WriteJson(w, http.StatusOK, students)

	}
}
