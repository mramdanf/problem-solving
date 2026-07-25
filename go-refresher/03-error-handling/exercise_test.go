package validate

import (
	"errors"
	"strings"
	"testing"
)

func TestFindUser(t *testing.T) {
	name, err := FindUser(1)
	if err != nil || name != "alice" {
		t.Errorf("FindUser(1) = (%q, %v), want (alice, nil)", name, err)
	}

	_, err = FindUser(99)
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("FindUser(99) error = %v, want errors.Is match for ErrNotFound", err)
	}
}

func TestLookupUserWrapping(t *testing.T) {
	_, err := LookupUser(99)
	if err == nil {
		t.Fatal("LookupUser(99) expected an error, got nil")
	}
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("LookupUser(99) error = %v, want errors.Is match for ErrNotFound (did you use %%w?)", err)
	}
	if !strings.Contains(err.Error(), "lookup user") {
		t.Errorf("LookupUser(99) error = %q, want it to contain context like %q", err.Error(), "lookup user")
	}
}

func TestValidateAgeOK(t *testing.T) {
	if err := ValidateAge(30); err != nil {
		t.Errorf("ValidateAge(30) = %v, want nil", err)
	}
}

func TestValidateAgeInvalid(t *testing.T) {
	err := ValidateAge(-1)
	if err == nil {
		t.Fatal("ValidateAge(-1) expected an error, got nil")
	}
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("ValidateAge(-1) error = %v, want it to be a *ValidationError", err)
	}
	if ve.Field != "age" {
		t.Errorf("ValidationError.Field = %q, want %q", ve.Field, "age")
	}
}
