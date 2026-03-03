package domain

import "net/http"

var (
	ErrNotFound         = &DomainError{http.StatusNotFound, "Not Found"}
	ErrBadRequest       = &DomainError{http.StatusBadRequest, "Bad Request"}
	ErrMethodNotAllowed = &DomainError{http.StatusMethodNotAllowed, "Status Method Not Allowed"}
)

type DomainError struct {
	statusCode int
	errorMsg   string
}

func (de *DomainError) Error() string {
	return de.errorMsg
}
