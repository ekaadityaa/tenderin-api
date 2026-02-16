package errors

import "net/http"

type AppError struct {
	Code    int
	Message string
}

func (e AppError) Error() string { return e.Message }

func BadRequest(msg string) AppError      { return AppError{Code: http.StatusBadRequest, Message: msg} }
func Unauthorized(msg string) AppError     { return AppError{Code: http.StatusUnauthorized, Message: msg} }
func Forbidden(msg string) AppError        { return AppError{Code: http.StatusForbidden, Message: msg} }
func NotFound(msg string) AppError         { return AppError{Code: http.StatusNotFound, Message: msg} }
func Conflict(msg string) AppError         { return AppError{Code: http.StatusConflict, Message: msg} }
func PaymentRequired(msg string) AppError  { return AppError{Code: http.StatusPaymentRequired, Message: msg} }
func Internal(msg string) AppError         { return AppError{Code: http.StatusInternalServerError, Message: msg} }
