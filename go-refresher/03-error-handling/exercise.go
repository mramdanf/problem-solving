package validate

import (
	"errors"
	"fmt"
)

// Topic 3: sentinel errors, error wrapping with %w, errors.Is/As, custom error types.
// Run: go -C go-refresher test -v ./03-error-handling/...

// ErrNotFound is a sentinel error: a package-level error value that callers
// can compare against directly with errors.Is.
var ErrNotFound = errors.New("user not found")

var users = map[int]string{
	1: "alice",
	2: "bob",
}

// FindUser looks up a user by id in the `users` map.
// If the id isn't present, return ErrNotFound (not a new error — the exact
// sentinel value, so callers can errors.Is against it).
func FindUser(id int) (string, error) {
	// TODO: implement
	for recordId, name := range users {
		if recordId == id {
			return name, nil
		}
	}
	return "", ErrNotFound
}

// LookupUser calls FindUser and, if it fails, wraps the error with context
// using fmt.Errorf("lookup user %d: %w", id, err) — the %w verb preserves
// the original error so errors.Is/As can still see through the wrapper.
func LookupUser(id int) (string, error) {
	_, err := FindUser(id)
	if errors.Is(err, ErrNotFound) {
		return "", fmt.Errorf("lookup user %d: %w", id, err.Error())
	}
	return "", nil
}

// ValidationError is a custom error type carrying structured detail
// (which field failed, and why) instead of just a string.
type ValidationError struct {
	Field string
	Msg   string
}

// Error implements the error interface. Note the pointer receiver — callers
// will use *ValidationError, not ValidationError, so errors.As needs a
// matching pointer type too.
func (e *ValidationError) Error() string {
	// TODO: implement, e.g. return fmt.Sprintf("%s: %s", e.Field, e.Msg)
	return ""
}

// ValidateAge returns a *ValidationError if age is invalid, nil otherwise.
// Rules: age < 0 -> Field "age", Msg "must be non-negative"
//
//	age > 150 -> Field "age", Msg "unrealistically large"
func ValidateAge(age int) error {
	// TODO: implement
	return nil
}

var _ = fmt.Sprintf // keep fmt imported until you use it above
