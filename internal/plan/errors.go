package plan

import (
	"errors"
	"strings"
)

var ErrInvalidTopology = errors.New("invalid topology")

type ValidationError struct {
	Problems []string
}

func (e *ValidationError) Error() string {
	var b strings.Builder
	b.WriteString("hakoniwa: invalid topology:")
	for _, p := range e.Problems {
		b.WriteString("\n - ")
		b.WriteString(p)
	}

	return b.String()

}

func (e *ValidationError) Unwrap() error {
	return ErrInvalidTopology
}
