package core_http_request

import (
	"encoding/json"
	"fmt"
	"net/http"

	core_errors "github.com/dmitriymitin/todo-list-go/internal/core/errors"
	"github.com/go-playground/form"
	"github.com/go-playground/validator/v10"
)

var (
	decoder          = form.NewDecoder()
	requestValidator = validator.New()
)

// добавить кастомную валидацию
//type validatable interface {
//	Validate() error
//}

func validate(dto any) error {
	var err error

	//if v, ok := dto.(validatable); ok {
	//	err = v.Validate()
	//} else {
	//	err = requestValidator.Struct(dto)
	//}

	err = requestValidator.Struct(dto)

	if err != nil {
		return fmt.Errorf("request validation: %v %w", err, core_errors.ErrInvalidArgument)
	}

	return nil
}

func DecodeAndValidateRequest(r *http.Request, dest any) error {
	if err := json.NewDecoder(r.Body).Decode(dest); err != nil {
		return fmt.Errorf("decode request json: %v %w", err, core_errors.ErrInvalidArgument)
	}

	return validate(dest)
}

func DecodeAndValidateQueryParams(r *http.Request, dest any) error {
	if err := decoder.Decode(&dest, r.URL.Query()); err != nil {
		return fmt.Errorf("decode query parameters json: %v %w", err, core_errors.ErrInvalidArgument)
	}

	return validate(dest)
}
