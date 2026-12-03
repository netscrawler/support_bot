package auth

// ValidationError describes a safe field-level domain validation failure.
type ValidationError struct {
	// Field — имя поля с ошибкой.
	Field string
	// Code — машинный код ошибки.
	Code string
	// Message — описание ошибки.
	Message string
	// ResponseMessage — сообщение для ответа клиенту.
	ResponseMessage string
}

// Error — возвращает текст ошибки валидации.
func (e *ValidationError) Error() string {
	return e.Message
}

// invalidFieldErr — создаёт ошибку валидации поля.
func invalidFieldErr(field, code, message string) *ValidationError {
	return &ValidationError{Field: field, Code: code, Message: message}
}

// invalidFieldErrWithResponse — создаёт ошибку валидации с отдельным сообщением клиенту.
func invalidFieldErrWithResponse(
	responseMessage, field, code, message string,
) *ValidationError {
	return &ValidationError{
		Field:           field,
		Code:            code,
		Message:         message,
		ResponseMessage: responseMessage,
	}
}
