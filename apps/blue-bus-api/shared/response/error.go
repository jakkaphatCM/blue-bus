// Package response bridges apperror to the engine's error envelope.
package response

import (
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"

	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/internal/engine"
	"github.com/jakkaphatCM/blue-bus/apps/blue-bus-api/shared/apperror"
)

// Make validator report the JSON tag name as the field name.
func init() {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		v.RegisterTagNameFunc(func(f reflect.StructField) string {
			name := strings.SplitN(f.Tag.Get("json"), ",", 2)[0]
			if name == "-" {
				return ""
			}
			return name
		})
	}
}

// WriteError writes err as an error envelope. An *apperror.AppError (also
// when wrapped) keeps its status, code and fields. Anything else becomes a
// 500 whose message is never sent to the client.
func WriteError(c *engine.Context, err error) {
	var ae *apperror.AppError
	if !errors.As(err, &ae) {
		c.InternalError(err)
		return
	}
	// STORAGE_UNAVAILABLE is the one 5xx the client is told by code (so the
	// UI can say "storage is down, retry"); every other 5xx stays opaque.
	if ae.Status >= http.StatusInternalServerError && ae.Code != apperror.ErrStorageUnavailable.Code {
		c.InternalError(err)
		return
	}
	if ae.Code == apperror.ErrStorageUnavailable.Code {
		// Recorded for the access log (c.Errors), never sent: the body
		// carries only the code.
		_ = c.Context.Error(err)
	}
	var fields []engine.FieldError
	if len(ae.Fields) > 0 {
		fields = make([]engine.FieldError, len(ae.Fields))
		for i, f := range ae.Fields {
			fields[i] = engine.FieldError{Field: f.Field, Code: f.Code, Params: f.Params}
		}
	}
	if ae.RetryAfter > 0 {
		// Whole seconds, rounded up, so a client never retries too early.
		secs := int64((ae.RetryAfter + time.Second - 1) / time.Second)
		c.Header("Retry-After", strconv.FormatInt(secs, 10))
	}
	c.FailFields(ae.Status, ae.Code, ae.Message, fields)
}

// FromBinding converts a gin binding error into an AppError. Validator
// errors become VALIDATION_FAILED with field codes, and so does a value of
// the wrong JSON type (INVALID_VALUE on the JSON name of the innermost field,
// like a validator error); anything else (malformed JSON, empty body, a body
// that is not an object) becomes BAD_REQUEST.
func FromBinding(err error) *apperror.AppError {
	var te *json.UnmarshalTypeError
	if errors.As(err, &te) {
		if field := te.Field[strings.LastIndex(te.Field, ".")+1:]; field != "" {
			return apperror.Validation(apperror.InvalidValue(field))
		}
	}
	var ves validator.ValidationErrors
	if !errors.As(err, &ves) {
		return apperror.New(http.StatusBadRequest, engine.ErrBadRequest)
	}
	fields := make([]apperror.FieldError, 0, len(ves))
	for _, fe := range ves {
		switch fe.Tag() {
		case "required":
			fields = append(fields, apperror.Required(fe.Field()))
		case "email":
			fields = append(fields, apperror.InvalidEmail(fe.Field()))
		default:
			fields = append(fields, apperror.InvalidValue(fe.Field()))
		}
	}
	return apperror.Validation(fields...)
}
