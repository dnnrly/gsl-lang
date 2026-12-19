// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Pascal Dennerly.

package main

import (
	"bytes"
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	dialectschema "github.com/dnnrly/gsl-lang/spec/dialects"
	jsonschema "github.com/santhosh-tekuri/jsonschema/v6"
	"gopkg.in/yaml.v3"
)

func compileDialectSchema(t *testing.T) *jsonschema.Schema {
	t.Helper()
	var doc any
	if err := json.Unmarshal(dialectschema.Bytes(), &doc); err != nil {
		t.Fatalf("dialect schema is not valid JSON: %v", err)
	}
	c := jsonschema.NewCompiler()
	c.DefaultDraft(jsonschema.Draft2020)
	c.UseLoader(jsonschema.SchemeURLLoader{})
	if err := c.AddResource("dialect.schema.json", doc); err != nil {
		t.Fatalf("failed to add dialect schema: %v", err)
	}
	s, err := c.Compile("dialect.schema.json")
	if err != nil {
		t.Fatalf("failed to compile dialect schema: %v", err)
	}
	return s
}

func TestSchemaCommandPrintsCompilableSchema(t *testing.T) {
	root := newRootCmd()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(io.Discard)
	root.SetArgs([]string{"schema"})
	if err := root.Execute(); err != nil {
		t.Fatalf("schema command failed: %v", err)
	}
	if got := out.Bytes(); !bytes.Equal(got, dialectschema.Bytes()) {
		t.Fatalf("schema command output differs from embedded schema")
	}
	var doc any
	if err := json.Unmarshal(out.Bytes(), &doc); err != nil {
		t.Fatalf("schema command did not print valid JSON: %v", err)
	}
	compileDialectSchema(t)
}

func TestDialectSchemaAcceptsValidFixtures(t *testing.T) {
	schema := compileDialectSchema(t)
	root := filepath.Join("..", "..", "tests", "conformance", "dialects")
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || d.Name() != "dialect.yaml" {
			return err
		}
		dir := filepath.Dir(path)
		outcome := fixtureOutcome(t, dir)
		if outcome == "invalid-dialect" {
			return nil
		}
		var doc any
		if err := yaml.Unmarshal(mustRead(t, path), &doc); err != nil {
			t.Errorf("%s: YAML does not decode: %v", dir, err)
			return nil
		}
		if err := schema.Validate(doc); err != nil {
			t.Errorf("%s: valid fixture rejected by dialect schema: %v", dir, err)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("failed to walk fixtures: %v", err)
	}
}

func TestDialectSchemaRejectsMalformedDocuments(t *testing.T) {
	schema := compileDialectSchema(t)
	cases := []string{
		"01-document/01_missing_id",
		"01-document/02_missing_version",
		"01-document/04_nodes_not_mapping",
		"01-document/05_rule_missing_match",
		"01-document/06_rules_not_sequence",
		"01-document/07_rule_missing_attributes",
		"01-document/08_rule_match_not_string",
		"01-document/13_not_a_mapping",
		"01-document/14_id_not_a_string",
		"01-document/15_version_not_a_string",
		"01-document/16_sets_not_mapping",
		"01-document/17_policy_not_boolean",
		"01-document/18_definitions_not_mapping",
		"01-document/19_invalid_set_name",
		"01-document/21_title_not_a_string",
		"01-document/22_rule_description_not_a_string",
		"01-document/23_set_guidance_not_a_string",
	}
	root := filepath.Join("..", "..", "tests", "conformance", "dialects")
	for _, name := range cases {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(root, filepath.FromSlash(name), "dialect.yaml")
			var doc any
			if err := yaml.Unmarshal(mustRead(t, path), &doc); err != nil {
				return
			}
			if err := schema.Validate(doc); err == nil {
				t.Errorf("malformed document passed dialect schema")
			}
		})
	}
}

func fixtureOutcome(t *testing.T, dir string) string {
	t.Helper()
	var expected struct {
		Outcome string `yaml:"outcome"`
	}
	if err := yaml.Unmarshal(mustRead(t, filepath.Join(dir, "expected.yaml")), &expected); err != nil {
		t.Fatalf("%s: failed to read expected outcome: %v", dir, err)
	}
	return expected.Outcome
}

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read %s: %v", path, err)
	}
	return data
}
