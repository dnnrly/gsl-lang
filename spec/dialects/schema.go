// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Pascal Dennerly.

// Package dialectschema exposes the published JSON Schema for GSL dialect
// documents.
//
// This is the one Go package under spec/. It exists only because go:embed can
// reference files solely within its own directory, so the embed declaration
// must live beside dialect.schema.json. The package carries no language
// content: spec/ remains the home of the language-neutral normative
// specifications, and dialect.schema.json is the artifact it ships.
package dialectschema

import _ "embed"

//go:embed dialect.schema.json
var schemaJSON []byte

// Bytes returns a copy of the dialect document JSON Schema.
func Bytes() []byte {
	return append([]byte(nil), schemaJSON...)
}
