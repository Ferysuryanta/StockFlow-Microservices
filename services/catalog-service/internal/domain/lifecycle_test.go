package domain

import (
	"errors"
	"testing"
)

var allStatuses = []string{StatusDraft, StatusActive, StatusDiscontinued, StatusInactive}

func TestValidateProductTransitionMatrix(t *testing.T) {
	// want[from][to] = allowed. Same-status changes are idempotent no-ops.
	want := map[string]map[string]bool{
		StatusDraft:        {StatusDraft: true, StatusActive: true},
		StatusActive:       {StatusActive: true, StatusDiscontinued: true, StatusInactive: true},
		StatusDiscontinued: {StatusDiscontinued: true, StatusActive: true, StatusInactive: true},
		StatusInactive:     {StatusInactive: true, StatusActive: true, StatusDiscontinued: true},
	}

	for _, from := range allStatuses {
		for _, to := range allStatuses {
			err := ValidateProductTransition(from, to)
			if want[from][to] {
				if err != nil {
					t.Errorf("%s -> %s: unexpected error %v", from, to, err)
				}
				continue
			}
			if !errors.Is(err, ErrInvalidStatusTransition) {
				t.Errorf("%s -> %s: err = %v, want ErrInvalidStatusTransition", from, to, err)
			}
		}
	}
}

func TestNoStatusReturnsToDraft(t *testing.T) {
	for _, from := range []string{StatusActive, StatusDiscontinued, StatusInactive} {
		if err := ValidateProductTransition(from, StatusDraft); !errors.Is(err, ErrInvalidStatusTransition) {
			t.Errorf("product %s -> DRAFT: err = %v, want ErrInvalidStatusTransition", from, err)
		}
		if err := ValidateVariantTransition(StatusActive, from, StatusDraft); !errors.Is(err, ErrInvalidStatusTransition) {
			t.Errorf("variant %s -> DRAFT: err = %v, want ErrInvalidStatusTransition", from, err)
		}
	}
}

func TestUnknownStatusIsInvalidInput(t *testing.T) {
	for _, to := range []string{"", "active", "DELETED"} {
		if err := ValidateProductTransition(StatusActive, to); !errors.Is(err, ErrInvalidProductInput) {
			t.Errorf("product -> %q: err = %v, want ErrInvalidProductInput", to, err)
		}
		if err := ValidateVariantTransition(StatusActive, StatusActive, to); !errors.Is(err, ErrInvalidProductInput) {
			t.Errorf("variant -> %q: err = %v, want ErrInvalidProductInput", to, err)
		}
	}
}

func TestValidateVariantTransitionRespectsProductStatus(t *testing.T) {
	tests := []struct {
		name          string
		productStatus string
		from, to      string
		allowed       bool
	}{
		{"draft product keeps variant in draft", StatusDraft, StatusDraft, StatusActive, false},
		{"active product: discontinue variant", StatusActive, StatusActive, StatusDiscontinued, true},
		{"active product: reactivate variant", StatusActive, StatusInactive, StatusActive, true},
		{"inactive product: variant cannot become active", StatusInactive, StatusInactive, StatusActive, false},
		{"discontinued product: variant cannot become active", StatusDiscontinued, StatusDiscontinued, StatusActive, false},
		{"inactive product: variant may be deactivated", StatusInactive, StatusActive, StatusInactive, true},
		{"discontinued product: variant may be discontinued", StatusDiscontinued, StatusActive, StatusDiscontinued, true},
		{"same status is a no-op even under an inactive product", StatusInactive, StatusActive, StatusActive, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateVariantTransition(tt.productStatus, tt.from, tt.to)
			if tt.allowed && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !tt.allowed && !errors.Is(err, ErrInvalidStatusTransition) {
				t.Fatalf("err = %v, want ErrInvalidStatusTransition", err)
			}
		})
	}
}

func TestCanHardDeleteOnlyDraft(t *testing.T) {
	for _, s := range allStatuses {
		if got := CanHardDelete(s); got != (s == StatusDraft) {
			t.Errorf("CanHardDelete(%s) = %v", s, got)
		}
	}
}
