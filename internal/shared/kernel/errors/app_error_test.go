package errors

import (
	stderrors "errors"
	"testing"
)

func TestAppErrorCategoryConstructors(t *testing.T) {
	cases := []struct {
		name         string
		build        func() *AppError
		wantCategory ErrorCategory
	}{
		{"validation", func() *AppError { return NewValidation("V001", "Invalid", "bad input") }, CategoryValidation},
		{"business", func() *AppError { return NewBusiness("B001", "Rule broken", "violates rule") }, CategoryBusiness},
		{"not found", func() *AppError { return NewNotFound("N001", "Missing", "does not exist") }, CategoryNotFound},
		{"conflict", func() *AppError { return NewConflict("C001", "Conflict", "state conflict") }, CategoryConflict},
		{"infra", func() *AppError { return NewInfra("I001", "Down", "database error") }, CategoryInfra},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			appError := testCase.build()
			if appError.Category() != testCase.wantCategory {
				t.Fatalf("expected category %q, got %q", testCase.wantCategory, appError.Category())
			}
		})
	}
}

func TestAppErrorWithCausePreservesOriginal(t *testing.T) {
	sentinel := NewInfra("DB001", "Database error", "could not reach database")
	cause := stderrors.New("connection refused")

	wrapped := sentinel.WithCause(cause)

	if sentinel.Unwrap() != nil {
		t.Fatal("expected original sentinel to remain without cause")
	}
	if !stderrors.Is(wrapped, cause) {
		t.Fatal("expected wrapped error to match its cause via errors.Is")
	}
}

func TestAsAppErrorExtractsFromChain(t *testing.T) {
	appError := NewBusiness("TRANSFER_INSUFFICIENT_FUNDS", "Insufficient funds", "balance too low")
	wrapped := appError.WithCause(stderrors.New("low balance"))

	extracted, ok := AsAppError(wrapped)
	if !ok {
		t.Fatal("expected to extract AppError from the chain")
	}
	if extracted.Code() != "TRANSFER_INSUFFICIENT_FUNDS" {
		t.Fatalf("unexpected code: %q", extracted.Code())
	}
}

func TestAsAppErrorReturnsFalseForPlainError(t *testing.T) {
	if _, ok := AsAppError(stderrors.New("plain")); ok {
		t.Fatal("expected false for a non-AppError")
	}
}
