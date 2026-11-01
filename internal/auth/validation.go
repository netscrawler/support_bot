package auth

// ValidationError describes a safe field-level domain validation failure.
type ValidationError struct {
	Field           string
	Code            string
	Message         string
	ResponseMessage string
}

func (e *ValidationError) Error() string {
	return e.Message
}

func invalidFieldErr(field, code, message string) *ValidationError {
	return &ValidationError{Field: field, Code: code, Message: message}
}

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
