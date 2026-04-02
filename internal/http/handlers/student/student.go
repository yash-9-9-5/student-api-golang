package student

import (
	"encoding/json"
	"errors"
	"io"

	"log/slog"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/yash-9-9-5/students-api/internal/types"
	"github.com/yash-9-9-5/students-api/internal/utils/response"
)

func New() http.HandlerFunc {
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

		response.WriteJson(w, http.StatusCreated, map[string]string{"success": "OK"}) // write a json response with a success message and a created status code, this indicates that the student was created successfully, in a real application, you would typically save the student to a database and return the created student in the response}

	}

}
