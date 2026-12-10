package gen_test

import (
	"fmt"
	"testing"

	"github.com/aurain123/fixgen-cli/internal/gen"
	"github.com/aurain123/fixgen-cli/internal/schema"
)

func TestSeedShiftChangesOutput(t *testing.T) {
	sch, err := schema.Parse([]byte(sample))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	base, err := gen.Generate(sch, 3, 6497214)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	shifted, err := gen.Generate(sch, 3, 6497215)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if fmt.Sprint(base) == fmt.Sprint(shifted) {
		t.Fatalf("adjacent seeds produced identical output")
	}
}
