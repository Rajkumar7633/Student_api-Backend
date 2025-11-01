package student

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"github.com/Rajkumar7633/students-api/internal/storage"
	"github.com/Rajkumar7633/students-api/internal/types"
	"github.com/Rajkumar7633/students-api/internal/utils/response"
	"github.com/go-playground/validator/v10"
)

// New returns an HTTP handler that creates students using the provided storage.
func New(store storage.Storage) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		// only accept POST
		if r.Method != http.MethodPost {
			response.WriteJson(w, http.StatusMethodNotAllowed, response.GeneralError(fmt.Errorf("method not allowed")))
			return
		}

		slog.Info("creating a student")

		var student types.Student

		err := json.NewDecoder(r.Body).Decode(&student)

		if errors.Is(err, io.EOF) {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(fmt.Errorf("empty body")))
			return
		}

		if err != nil {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err))
			return
		}

		// request validation
		if err := validator.New().Struct(student); err != nil {
			validateErrs := err.(validator.ValidationErrors)
			response.WriteJson(w, http.StatusBadRequest, response.ValidationError(validateErrs))
			return
		}

		// persist to storage
		id, err := store.CreateStudent(student.Name, student.Email, student.Age)
		if err != nil {
			response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(fmt.Errorf("unable to save student: %w", err)))
			return
		}

		response.WriteJson(w, http.StatusCreated, map[string]interface{}{"success": "OK", "id": id})
	}

}
