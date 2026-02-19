package contracts

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestSchemaBackwardCompatibilityAgainstBaseline(t *testing.T) {
	currentDir := filepath.Join("v1")
	baselineDir := filepath.Join("baseline", "v1")

	entries, err := os.ReadDir(baselineDir)
	if err != nil {
		t.Fatalf("read baseline dir: %v", err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		baseFile := filepath.Join(baselineDir, entry.Name())
		curFile := filepath.Join(currentDir, entry.Name())

		baseSchema := readSchema(t, baseFile)
		curSchema := readSchema(t, curFile)

		baseProps := schemaProps(baseSchema)
		curProps := schemaProps(curSchema)

		for field := range baseProps {
			if _, ok := curProps[field]; !ok {
				t.Fatalf("schema %s missing baseline field %s", entry.Name(), field)
			}
		}
	}
}

func readSchema(t *testing.T, path string) map[string]any {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	return m
}

func schemaProps(schema map[string]any) map[string]any {
	props, _ := schema["properties"].(map[string]any)
	if props == nil {
		return map[string]any{}
	}
	return props
}
