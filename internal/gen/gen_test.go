package gen_test

import (
	"fmt"
	"testing"

	"github.com/aurain123/fixgen-cli/internal/gen"
	"github.com/aurain123/fixgen-cli/internal/schema"
)

const sample = `{"name":"user","fields":[{"name":"id","type":"uuid"},{"name":"age","type":"int","min":18,"max":21},{"name":"tier","type":"string","enum":["free","pro"]}]}`

func parse(t *testing.T) *schema.Schema {
	t.Helper()
	sch, err := schema.Parse([]byte(sample))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return sch
}

func TestGenerateDeterministic(t *testing.T) {
	sch := parse(t)
	first, err := gen.Generate(sch, 5, 9)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	second, err := gen.Generate(sch, 5, 9)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if fmt.Sprint(first) != fmt.Sprint(second) {
		t.Fatalf("same seed produced different records")
	}
	other, err := gen.Generate(sch, 5, 10)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if fmt.Sprint(first) == fmt.Sprint(other) {
		t.Fatalf("different seeds produced identical records")
	}
}

func TestGenerateBounds(t *testing.T) {
	sch := parse(t)
	records, err := gen.Generate(sch, 50, 3)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	for i, rec := range records {
		age, ok := rec["age"].(int)
		if !ok {
			t.Fatalf("record %d: age is not an int", i)
		}
		if age < 18 || age > 21 {
			t.Fatalf("record %d: age %d outside bounds", i, age)
		}
	}
}

func TestGenerateEnum(t *testing.T) {
	sch := parse(t)
	records, err := gen.Generate(sch, 20, 4)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	allowed := map[string]bool{"free": true, "pro": true}
	for i, rec := range records {
		tier, ok := rec["tier"].(string)
		if !ok {
			t.Fatalf("record %d: tier is not a string", i)
		}
		if !allowed[tier] {
			t.Fatalf("record %d: tier %q outside enum", i, tier)
		}
	}
}

func TestParseRejectsUnknownType(t *testing.T) {
	if _, err := schema.Parse([]byte(`{"name":"bad","fields":[{"name":"x","type":"float"}]}`)); err == nil {
		t.Fatalf("expected unsupported type error")
	}
}

func TestParseRejectsEmptyFields(t *testing.T) {
	if _, err := schema.Parse([]byte(`{"name":"empty","fields":[]}`)); err == nil {
		t.Fatalf("expected empty field list error")
	}
}

func TestParseRejectsInvertedBounds(t *testing.T) {
	if _, err := schema.Parse([]byte(`{"name":"bad","fields":[{"name":"n","type":"int","min":5,"max":1}]}`)); err == nil {
		t.Fatalf("expected inverted bounds error")
	}
}
