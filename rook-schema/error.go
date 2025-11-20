package rookschema

import (
	"errors"
	"fmt"
)

// Global rook error definitions.
var (
	ErrBackendMissingInRegistry = errors.New("backend not found in registry")
	ErrModelMissingInRegistry   = errors.New("model not found in registry")
)

// Wrap attaches context message to a base error.
func Wrap(base error, msg string) error {
	return fmt.Errorf("%w: %s", base, msg)
}
