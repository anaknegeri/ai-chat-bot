package errors

type AppError struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Status  int         `json:"-"`
	Details interface{} `json:"details,omitempty"`
}

func (e *AppError) Error() string {
	return e.Message
}

func BadRequest(code, message string) *AppError {
	return &AppError{Code: code, Message: message, Status: 400}
}

func Unauthorized(code, message string) *AppError {
	return &AppError{Code: code, Message: message, Status: 401}
}

func Forbidden(code, message string) *AppError {
	return &AppError{Code: code, Message: message, Status: 403}
}

func NotFound(code, message string) *AppError {
	return &AppError{Code: code, Message: message, Status: 404}
}

func Conflict(code, message string) *AppError {
	return &AppError{Code: code, Message: message, Status: 409}
}

func UnprocessableEntity(code, message string) *AppError {
	return &AppError{Code: code, Message: message, Status: 422}
}

func InternalServer(code, message string) *AppError {
	return &AppError{Code: code, Message: message, Status: 500}
}
