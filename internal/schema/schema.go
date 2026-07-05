package schema

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// Field describes one generated property.
type Field struct {
	Name string   `json:"name"`
	Type string   `json:"type"`
	Min  *int     `json:"min,omitempty"`
	Max  *int     `json:"max,omitempty"`
	Enum []string `json:"enum,omitempty"`
}

// Schema is the top level description read from disk or a remote URL.
type Schema struct {
	Name   string  `json:"name"`
	Fields []Field `json:"fields"`
}

var supported = map[string]bool{
	"int":       true,
	"string":    true,
	"bool":      true,
	"uuid":      true,
	"timestamp": true,
}

// Parse decodes and validates a schema document.
func Parse(data []byte) (*Schema, error) {
	var s Schema
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&s); err != nil {
		return nil, fmt.Errorf("decode schema: %w", err)
	}
	if len(s.Fields) == 0 {
		return nil, fmt.Errorf("schema %q declares no fields", s.Name)
	}
	for i, f := range s.Fields {
		if f.Name == "" {
			return nil, fmt.Errorf("field %d has no name", i)
		}
		if !supported[f.Type] {
			return nil, fmt.Errorf("field %q: unsupported type %q", f.Name, f.Type)
		}
		if f.Min != nil && f.Max != nil && *f.Min > *f.Max {
			return nil, fmt.Errorf("field %q: min %d exceeds max %d", f.Name, *f.Min, *f.Max)
		}
	}
	return &s, nil
}
