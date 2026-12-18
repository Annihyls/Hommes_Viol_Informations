package services

import "fmt"

type ErrDatasNotFound struct {
	field string
}

func (e *ErrDatasNotFound) Error() string {
	return fmt.Sprintf("%s does'nt exist in database", e.field)
}
