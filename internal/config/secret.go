package config

import "log/slog"

// redacted is the text shown instead of a secret value.
//
// Implements: J-02@1/FR-11
//
// Follows: ADR-10@1
const redacted = "***"

// Secret is a sensitive string such as a password. Every textual
// representation shows only a placeholder; the value is available solely
// through Reveal.
//
// Implements: J-02@1/FR-11
//
// Follows: ADR-10@1
type Secret string

// String returns the redacted placeholder.
//
// Implements: J-02@1/FR-11
//
// Follows: ADR-10@1
func (s Secret) String() string {
	return redacted
}

// GoString returns the redacted placeholder for %#v formatting.
//
// Implements: J-02@1/FR-11
//
// Follows: ADR-10@1
func (s Secret) GoString() string {
	return redacted
}

// LogValue returns the redacted placeholder for structured logging.
//
// Implements: J-02@1/FR-11, J-02@1/FR-12
//
// Follows: ADR-10@1
func (s Secret) LogValue() slog.Value {
	return slog.StringValue(redacted)
}

// MarshalText returns the redacted placeholder for encoders.
//
// Implements: J-02@1/FR-11
//
// Follows: ADR-10@1
func (s Secret) MarshalText() ([]byte, error) {
	return []byte(redacted), nil
}

// Reveal returns the secret value. Callers must not log or print it.
//
// Implements: J-02@1/FR-04, J-02@1/FR-11
//
// Follows: ADR-10@1
func (s Secret) Reveal() string {
	return string(s)
}

// Set reports whether the secret holds a value.
//
// Implements: J-02@1/FR-04
//
// Follows: ADR-10@1
func (s Secret) Set() bool {
	return s != ""
}
