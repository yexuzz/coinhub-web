package errs

import "errors"

type AppError struct {
	Code    int
	Message string
	Err     error
}

func NewAppError(code int, message string) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
	}
}

func (a *AppError) GetCode() int {
	return a.Code
}

func (a *AppError) Error() string {
	if a.Err != nil {
		return a.Err.Error()
	}
	return a.Message
}

var (
	ErrPostNotFound         = errors.New("帖子不存在")
	ErrPostAlreadyPublished = errors.New("已发布的帖子不允许修改")
)
