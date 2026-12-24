package catalog

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
)

// ErrInvalidCursor is returned for a cursor that is malformed or was issued
// for another tool or filter.
//
// Implements: J-04@1/FR-04
//
// Satisfies: J-04@1/AC-03
//
// Follows: ADR-17@1
var ErrInvalidCursor = errors.New("invalid cursor")

// ErrInvalidLimit is returned for a page limit below one.
//
// Implements: J-04@1/FR-04
//
// Follows: ADR-17@1
var ErrInvalidLimit = errors.New("invalid limit")

// key is the sort key of an item: three strings compared in byte order.
//
// Implements: J-04@1/FR-04, J-04@1/NFR-05
//
// Follows: ADR-17@1
type key [3]string

// cursorData is the content of a cursor.
//
// Implements: J-04@1/FR-04
//
// Follows: ADR-17@1
type cursorData struct {
	Tool   string `json:"t"`
	Filter string `json:"f"`
	Key    key    `json:"k"`
}

// encodeCursor creates the opaque cursor continuing after k.
//
// Implements: J-04@1/FR-04
//
// Follows: ADR-17@1
func encodeCursor(tool, filter string, k key) string {
	raw, _ := json.Marshal(cursorData{Tool: tool, Filter: filter, Key: k})
	return base64.RawURLEncoding.EncodeToString(raw)
}

// decodeCursor validates cursor for tool and filter and returns its key. An
// empty cursor yields nil.
//
// Implements: J-04@1/FR-04
//
// Satisfies: J-04@1/AC-03
//
// Follows: ADR-17@1
func decodeCursor(cursor, tool, filter string) (*key, error) {
	if cursor == "" {
		return nil, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return nil, fmt.Errorf("%w: not a cursor", ErrInvalidCursor)
	}
	var d cursorData
	if err := json.Unmarshal(raw, &d); err != nil {
		return nil, fmt.Errorf("%w: not a cursor", ErrInvalidCursor)
	}
	if d.Tool != tool || d.Filter != filter {
		return nil, fmt.Errorf("%w: issued for another request", ErrInvalidCursor)
	}
	return &d.Key, nil
}
