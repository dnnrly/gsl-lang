// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Pascal Dennerly.

// Package dialectschema exposes the published JSON Schema for GSL dialect
// documents.
package dialectschema

import _ "embed"

//go:embed dialect.schema.json
var schemaJSON []byte

// Bytes returns a copy of the dialect document JSON Schema.
func Bytes() []byte {
	return append([]byte(nil), schemaJSON...)
}
