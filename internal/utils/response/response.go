package response

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"
)

type Response struct {
	Status  string      `json:"status"`
	Error   string      `json:"error"`
}

const (
	StatusSuccess = "success"
	StatusFailed  = "failed"
)

func WriteJson(w http.ResponseWriter, statusCode int, data interface{}) error {


	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	
	return json.NewEncoder(w).Encode(data)
}

func GeneralError(err error) Response {
	return Response{
		Status: StatusFailed,
		Error: err.Error(),
	}
}

func ValidationError(err validator.ValidationErrors) Response { // this function takes a validator.ValidationErrors object and returns a Response object with a status of "failed" and an error message that contains the validation errors
	var errMsgs []string
	for _, e := range err {
		switch e.ActualTag() { // we are using a switch statement to check the validation tag that failed and return a specific error message based on the tag, for example, if the "required" tag failed, we will return an error message indicating that the field is required, if the "email" tag failed, we will return an error message indicating that the field is not a valid email address, and if the "min" tag failed, we will return an error message indicating that the field must be greater than or equal to a certain value
		case "required":
			errMsgs = append(errMsgs, fmt.Sprintf("%s is required", e.Field()))
		case "email":
			errMsgs = append(errMsgs, fmt.Sprintf("%s is not a valid email address", e.Field()))
		case "min":
			errMsgs = append(errMsgs, fmt.Sprintf("%s must be greater than or equal to %s", e.Field(), e.Param()))
		default:
			errMsgs = append(errMsgs, e.Error())
		}
	
	}

	return Response{
		Status: StatusFailed,
		Error: strings.Join(errMsgs, ","), // we are joining the error messages into a single string with a comma separator, this will allow us to return all the validation errors in a single response
	}
}