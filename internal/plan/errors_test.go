package plan

import (
	"errors"
	"testing"
)

func TestValidationError(t *testing.T) {
	var err error = &ValidationError{Problems: []string{
		`node "alice" declared twice`,
		`node "carol" is not on any network`,
	}}

	if !errors.Is(err, ErrInvalidTopology) {
		t.Error("errors.Is(err, ErrInvalidTopology) = false, want true")
	}

	var ve *ValidationError
	if !errors.As(err, &ve) || len(ve.Problems) != 2 {
		t.Errorf("errors.As gave %v; want 2 problems", ve)
	}

	want := "hakoniwa: invalid topology:\n" +
		"  - node \"alice\" declared twice\n" +
		"  - node \"carol\" is not on any network"
	if err.Error() != want {
		t.Errorf("Error() =\n%s\nwant\n%s", err.Error(), want)
	}
}
