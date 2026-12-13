package engine

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// APIVersion is reported in every response envelope.
const APIVersion = "1.0.0"

// Error codes used in ErrorResponse.Error.Code.
const (
	ErrBadRequest          = "BAD_REQUEST"
	ErrUnauthorized        = "UNAUTHORIZED"
	ErrForbidden           = "FORBIDDEN"
	ErrNotFound            = "NOT_FOUND"
	ErrInternalServerError = "INTERNAL_SERVER_ERROR"
	ErrServiceUnavailable  = "SERVICE_UNAVAILABLE"
	ErrEndpointNotFound    = "ENDPOINT_NOT_FOUND"
	ErrMethodNotAllow      = "METHOD_NOT_ALLOW"
)

// Data is the payload of a success response.
type Data struct {
	Kind        string      `json:"kind,omitempty"`
	Title       string      `json:"title,omitempty"`
	Description string      `json:"description,omitempty"`
	Item        any         `json:"item,omitempty"`
	Items       any         `json:"items,omitempty"`
	Pagination  *Pagination `json:"pagination,omitempty"`
	// Counts carries per-tab totals next to a list (e.g. active/inactive).
	Counts any `json:"counts,omitempty"`
}

// SuccessResponse is the success envelope: {"apiVersion": ..., "data": {...}}.
type SuccessResponse struct {
	APIVersion string `json:"apiVersion"`
	Data       Data   `json:"data"`
}

// FieldError describes one invalid request field. Code is a stable
// machine-readable string the frontend translates.
type FieldError struct {
	Field  string         `json:"field"`
	Code   string         `json:"code"`
	Params map[string]any `json:"params,omitempty"`
}

// ErrorBody is the error part of ErrorResponse.
type ErrorBody struct {
	Code    string       `json:"code"`
	Message string       `json:"message,omitempty"`
	Fields  []FieldError `json:"fields,omitempty"`
}

// ErrorResponse is the error envelope: {"apiVersion": ..., "error": {...}}.
type ErrorResponse struct {
	APIVersion string    `json:"apiVersion"`
	Error      ErrorBody `json:"error"`
}

// Success builds a success envelope.
func Success(data Data) SuccessResponse {
	return SuccessResponse{APIVersion: APIVersion, Data: data}
}

// ErrorMessage builds an error envelope. An empty message is omitted.
func ErrorMessage(code, message string) ErrorResponse {
	return ErrorResponse{APIVersion: APIVersion, Error: ErrorBody{Code: code, Message: message}}
}

// OK writes a 200 success envelope.
func (c *Context) OK(data Data) {
	c.JSON(http.StatusOK, Success(data))
}

// Created writes a 201 success envelope.
func (c *Context) Created(data Data) {
	c.JSON(http.StatusCreated, Success(data))
}

// SuccessStatus writes a success envelope with another 2xx status, such as
// 202 Accepted. (gin.Context already has an Accepted field.)
func (c *Context) SuccessStatus(status int, data Data) {
	c.JSON(status, Success(data))
}

// Fail aborts the request with an error envelope.
func (c *Context) Fail(status int, code, message string) {
	c.AbortWithStatusJSON(status, ErrorMessage(code, message))
}

// FailFields aborts the request with an error envelope that carries
// field-level errors.
func (c *Context) FailFields(status int, code, message string, fields []FieldError) {
	resp := ErrorMessage(code, message)
	resp.Error.Fields = fields
	c.AbortWithStatusJSON(status, resp)
}

// BadRequest aborts with 400 BAD_REQUEST and err's message.
func (c *Context) BadRequest(err error) {
	msg := ""
	if err != nil {
		msg = err.Error()
	}
	c.Fail(http.StatusBadRequest, ErrBadRequest, msg)
}

// InternalError aborts with 500 INTERNAL_SERVER_ERROR. err is attached to
// the gin context (c.Errors) for logging, not sent to the client.
func (c *Context) InternalError(err error) {
	if err != nil {
		_ = c.Context.Error(err)
	}
	c.Fail(http.StatusInternalServerError, ErrInternalServerError, "")
}

// BindOrFail binds the request into obj (gin binding/validation rules).
// On failure it aborts with 400 and returns false.
//
//	var body CreateUserRequest
//	if !c.BindOrFail(&body) {
//		return
//	}
func (c *Context) BindOrFail(obj any) bool {
	if err := c.ShouldBind(obj); err != nil {
		c.BadRequest(err)
		return false
	}
	return true
}

// UseDefaultErrors makes unknown routes return 404 ENDPOINT_NOT_FOUND and
// wrong methods return 405 METHOD_NOT_ALLOW, using the error envelope.
func (e *Engine) UseDefaultErrors() *Engine {
	e.HandleMethodNotAllowed = true
	e.Engine.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, ErrorMessage(ErrEndpointNotFound, ""))
	})
	e.Engine.NoMethod(func(c *gin.Context) {
		c.JSON(http.StatusMethodNotAllowed, ErrorMessage(ErrMethodNotAllow, ""))
	})
	return e
}
