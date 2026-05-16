package validator

import (
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/logique/warehouse/internal/response"
)

type Validator struct {
	v *validator.Validate
}

func New() *Validator {
	return &Validator{v: validator.New(validator.WithRequiredStructEnabled())}
}

func (vv *Validator) Validate(s any) []response.FieldErr {
	if err := vv.v.Struct(s); err != nil {
		var errs []response.FieldErr
		for _, fe := range err.(validator.ValidationErrors) {
			errs = append(errs, response.FieldErr{
				Field:  strings.ToLower(fe.Field()),
				Reason: humanize(fe),
			})
		}
		return errs
	}
	return nil
}

func humanize(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "is required"
	case "min":
		return "must be at least " + fe.Param()
	case "max":
		return "must be at most " + fe.Param()
	case "gt":
		return "must be greater than " + fe.Param()
	case "gte":
		return "must be greater than or equal to " + fe.Param()
	case "uuid":
		return "must be a valid UUID"
	case "oneof":
		return "must be one of: " + fe.Param()
	default:
		return "is invalid (" + fe.Tag() + ")"
	}
}
