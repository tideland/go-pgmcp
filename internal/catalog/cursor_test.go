package catalog

import (
	"errors"
	"testing"
)

// TestCursor verifies the round trip of a cursor and the rejection of
// malformed and foreign cursors.
//
// Verifies: J-04@1/FR-04, J-04@1/AC-03
func TestCursor(t *testing.T) {
	c := encodeCursor("list_tables", "false|app|", key{"app", "t1", ""})
	k, err := decodeCursor(c, "list_tables", "false|app|")
	if err != nil || k == nil || *k != (key{"app", "t1", ""}) {
		t.Fatalf("round trip = %v, %v", k, err)
	}
	if k, err := decodeCursor("", "list_tables", "x"); k != nil || err != nil {
		t.Errorf("empty cursor = %v, %v", k, err)
	}
	for name, bad := range map[string]string{
		"garbage":     "!!!",
		"not json":    "YWJj",
		"other tool":  encodeCursor("list_views", "false|app|", key{}),
		"other scope": encodeCursor("list_tables", "true|app|", key{}),
	} {
		if _, err := decodeCursor(bad, "list_tables", "false|app|"); !errors.Is(err, ErrInvalidCursor) {
			t.Errorf("%s: err = %v, want ErrInvalidCursor", name, err)
		}
	}
}
