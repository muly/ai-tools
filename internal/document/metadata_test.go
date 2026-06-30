package document_test

import (
	"testing"

	"github.com/rnk/ai-tools/internal/document"
)

func TestNewMetadata(t *testing.T) {
	t.Parallel()

	meta := document.NewMetadata("Title", "Description", []string{"go", "mcp"})
	if meta.Title() != "Title" {
		t.Fatalf("Title() = %q", meta.Title())
	}
	if meta.Description() != "Description" {
		t.Fatalf("Description() = %q", meta.Description())
	}
	if len(meta.Tags()) != 2 {
		t.Fatalf("Tags() len = %d, want 2", len(meta.Tags()))
	}
	if !meta.HasTag("mcp") {
		t.Fatal("expected mcp tag")
	}
	if meta.IsZero() {
		t.Fatal("IsZero() = true, want false")
	}
}

func TestMetadataImmutability(t *testing.T) {
	t.Parallel()

	meta := document.NewMetadata("A", "", []string{"x"})
	tags := meta.Tags()
	tags[0] = "mutated"

	if meta.Tags()[0] != "x" {
		t.Fatal("Tags() slice mutation affected metadata")
	}

	updated := meta.WithExtraField("author", "rnk")
	if updated.Extra()["author"] != "rnk" {
		t.Fatalf("Extra()[author] = %q", updated.Extra()["author"])
	}
	if _, ok := meta.Extra()["author"]; ok {
		t.Fatal("original metadata was mutated")
	}
}

func TestMetadataWithHelpers(t *testing.T) {
	t.Parallel()

	meta := document.NewMetadata("", "", nil).
		WithTitle("New").
		WithDescription("Desc").
		WithTags([]string{"a"})

	if meta.Title() != "New" || meta.Description() != "Desc" || !meta.HasTag("a") {
		t.Fatalf("unexpected metadata: %+v", meta)
	}
}

func TestMetadataIsZero(t *testing.T) {
	t.Parallel()

	if !document.NewMetadata("", "", nil).IsZero() {
		t.Fatal("expected zero metadata")
	}
}
