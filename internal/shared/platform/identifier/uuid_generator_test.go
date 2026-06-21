package identifier

import (
	"testing"

	"github.com/google/uuid"
)

func TestUuidGeneratorProducesValidV7(t *testing.T) {
	generator := NewUuidGenerator()

	generated := generator.Generate()

	parsed, err := uuid.Parse(generated)
	if err != nil {
		t.Fatalf("expected a valid UUID, got %q: %v", generated, err)
	}
	if parsed.Version() != 7 {
		t.Fatalf("expected UUID version 7, got version %d", parsed.Version())
	}
}

func TestUuidGeneratorProducesUniqueValues(t *testing.T) {
	generator := NewUuidGenerator()
	const totalToGenerate = 1000

	seen := make(map[string]struct{}, totalToGenerate)
	for index := 0; index < totalToGenerate; index++ {
		generated := generator.Generate()
		if _, exists := seen[generated]; exists {
			t.Fatalf("expected unique identifiers, got a duplicate: %q", generated)
		}
		seen[generated] = struct{}{}
	}
}
