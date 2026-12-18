package domain

import (
	"encoding/json"
	"testing"
)

// The list and search queries build variants with jsonb_build_object using
// the key "attributes" and decode them into ProductVariant. A mismatched JSON
// tag makes encoding/json silently drop the attributes (defect C1).
func TestProductVariantDecodesAttributesFromJSONB(t *testing.T) {
	raw := []byte(`[{"id":"v1","product_id":"p1","sku":"SKU-1","barcode":"","attributes":{"color":"Graphite","storage":"128GB"},"status":"ACTIVE","created_at":"2026-12-18T04:39:31.96307+00:00","updated_at":"2026-12-18T04:39:31.96307+00:00"}]`)

	var variants []ProductVariant
	if err := json.Unmarshal(raw, &variants); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if len(variants) != 1 {
		t.Fatalf("got %d variants, want 1", len(variants))
	}

	got := variants[0].Attributes
	if got["color"] != "Graphite" || got["storage"] != "128GB" {
		t.Fatalf("attributes = %v, want color=Graphite storage=128GB", got)
	}
}
