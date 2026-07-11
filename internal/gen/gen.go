package gen

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/rand"
	"time"

	"github.com/aurain123/fixgen-cli/internal/schema"
)

// Record is one generated fixture object.
type Record map[string]any

var words = []string{
	"alpha", "bravo", "charlie", "delta",
	"echo", "foxtrot", "golf", "hotel",
}

var epoch = time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)

// Generate returns count records derived only from the schema and the seed.
func Generate(s *schema.Schema, count int, seed int64) ([]Record, error) {
	if s == nil {
		return nil, fmt.Errorf("nil schema")
	}
	if count < 0 {
		return nil, fmt.Errorf("count must be non-negative")
	}
	rng := rand.New(rand.NewSource(seed))
	out := make([]Record, 0, count)
	for i := 0; i < count; i++ {
		rec := make(Record, len(s.Fields))
		for _, f := range s.Fields {
			rec[f.Name] = value(f, rng, seed, i)
		}
		out = append(out, rec)
	}
	return out, nil
}

func value(f schema.Field, rng *rand.Rand, seed int64, index int) any {
	switch f.Type {
	case "int":
		lo, hi := 0, 100
		if f.Min != nil {
			lo = *f.Min
		}
		if f.Max != nil {
			hi = *f.Max
		}
		if hi < lo {
			hi = lo
		}
		return lo + rng.Intn(hi-lo+1)
	case "bool":
		return rng.Intn(2) == 1
	case "uuid":
		return uuid(seed, index, f.Name)
	case "timestamp":
		return epoch.Add(time.Duration(index) * time.Hour).Format(time.RFC3339)
	default:
		if len(f.Enum) > 0 {
			return f.Enum[rng.Intn(len(f.Enum))]
		}
		return words[rng.Intn(len(words))]
	}
}

func uuid(seed int64, index int, name string) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%d:%d:%s", seed, index, name)))
	h := hex.EncodeToString(sum[:16])
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:32]
}
