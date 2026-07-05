package indexer

import "fmt"

type ErrorCode string

const (
	CodeRepositoryNotFound   ErrorCode = "REPOSITORY_NOT_FOUND"
	CodeAuthenticationFailed ErrorCode = "AUTHENTICATION_FAILED"
	CodeCommitNotFound       ErrorCode = "COMMIT_NOT_FOUND"
	CodeCheckoutFailed       ErrorCode = "CHECKOUT_FAILED"
	CodeGitOperationFailed   ErrorCode = "GIT_OPERATION_FAILED"
)

// DomainError represents a rich domain error for indexer operations.
type DomainError struct {
	Code    ErrorCode
	Message string
	Err     error
}

func (e *DomainError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

func (e *DomainError) Unwrap() error {
	return e.Err
}

func NewDomainError(code ErrorCode, message string, err error) *DomainError {
	return &DomainError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}
