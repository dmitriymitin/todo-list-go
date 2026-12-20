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

func requestValidate(dto any) error {
	if err := requestValidator.Struct(dto); err != nil {
		return fmt.Errorf("request validation: %v %w", err, core_errors.ErrInvalidArgument)
	}

	return nil
}

func DecodeAndValidateRequest(r *http.Request, dto any) error {
	if err := json.NewDecoder(r.Body).Decode(dto); err != nil {
		return fmt.Errorf("decode request json: %v %w", err, core_errors.ErrInvalidArgument)
	}

	return requestValidate(dto)
}

func DecodeAndValidateQueryParams(r *http.Request, dto any) error {
	if err := decoder.Decode(&dto, r.URL.Query()); err != nil {
		return fmt.Errorf("decode query parameters json: %v %w", err, core_errors.ErrInvalidArgument)
	}

	return requestValidate(dto)
}
