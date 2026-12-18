package domain

import (
	"errors"
	"fmt"
)

// Lifecycle statuses shared by products and product variants (ADR-009).
const (
	// StatusDraft is the initial status. A DRAFT product has never been
	// released, so no other service may reference it and it may be deleted.
	StatusDraft = "DRAFT"
	// StatusActive is released and available for every transaction.
	StatusActive = "ACTIVE"
	// StatusDiscontinued accepts no new purchasing or replenishment, but the
	// remaining stock may still be sold and returns are accepted.
	StatusDiscontinued = "DISCONTINUED"
	// StatusInactive blocks every new transaction; returns are still accepted.
	StatusInactive = "INACTIVE"
)

var (
	// ErrInvalidStatusTransition reports a lifecycle change that ADR-009 does
	// not allow from the current status.
	ErrInvalidStatusTransition = errors.New("invalid status transition")

	// ErrProductNotDraft reports a hard delete of a product that has left
	// DRAFT. Released master data is retired with a status change instead.
	ErrProductNotDraft = errors.New("only DRAFT products can be deleted")

	// ErrVariantNotFound reports a variant that does not exist or does not
	// belong to the given product.
	ErrVariantNotFound = errors.New("product variant not found")
)

// allowedTransitions lists, for each current status, the statuses it may
// move to. No status may return to DRAFT: once released, a SKU may be
// referenced by stock, orders or documents in other services.
var allowedTransitions = map[string][]string{
	StatusDraft:        {StatusActive},
	StatusActive:       {StatusDiscontinued, StatusInactive},
	StatusDiscontinued: {StatusActive, StatusInactive},
	StatusInactive:     {StatusActive, StatusDiscontinued},
}

// IsLifecycleStatus reports whether status is one of the four lifecycle
// statuses.
func IsLifecycleStatus(status string) bool {
	_, ok := allowedTransitions[status]
	return ok
}

// ValidateProductTransition checks a product status change. A change to the
// current status is an idempotent no-op and is allowed.
func ValidateProductTransition(from, to string) error {
	if !IsLifecycleStatus(to) {
		return fmt.Errorf("%w: unknown status %q", ErrInvalidProductInput, to)
	}

	if from == to {
		return nil
	}

	for _, next := range allowedTransitions[from] {
		if next == to {
			return nil
		}
	}

	return fmt.Errorf("%w: product cannot move from %s to %s",
		ErrInvalidStatusTransition, from, to)
}

// ValidateVariantTransition checks a variant status change. A variant follows
// the same transitions as a product, and in addition:
//   - it cannot leave DRAFT while its product is DRAFT (variants are released
//     with their product);
//   - it can only become ACTIVE while its product is ACTIVE.
func ValidateVariantTransition(productStatus, from, to string) error {
	if !IsLifecycleStatus(to) {
		return fmt.Errorf("%w: unknown status %q", ErrInvalidProductInput, to)
	}

	if from == to {
		return nil
	}

	if productStatus == StatusDraft {
		return fmt.Errorf("%w: variant of a DRAFT product changes status only when the product is activated",
			ErrInvalidStatusTransition)
	}

	if to == StatusActive && productStatus != StatusActive {
		return fmt.Errorf("%w: variant cannot become ACTIVE while its product is %s",
			ErrInvalidStatusTransition, productStatus)
	}

	for _, next := range allowedTransitions[from] {
		if next == to {
			return nil
		}
	}

	return fmt.Errorf("%w: variant cannot move from %s to %s",
		ErrInvalidStatusTransition, from, to)
}

// CanHardDelete reports whether a product in the given status may be
// physically deleted.
func CanHardDelete(status string) bool {
	return status == StatusDraft
}
