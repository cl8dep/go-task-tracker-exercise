package customerrors

type AppError struct {
	Message string
	Cause   error
}

type UsageError struct {
	Message string
	Cause   error
}

func (e *UsageError) Error() string { return e.Message }
func (e *UsageError) Unwrap() error { return e.Cause }

type ArgumentValidationError struct {
	Message string
	Cause   error
}

func (e *ArgumentValidationError) Error() string { return e.Message }
func (e *ArgumentValidationError) Unwrap() error { return e.Cause }

type DbError struct {
	Message string
	Cause   error
}

func (e *DbError) Error() string { return e.Message }
func (e *DbError) Unwrap() error { return e.Cause }
