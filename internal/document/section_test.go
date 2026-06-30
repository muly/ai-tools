package document_test

import (
	"strings"
	"testing"

	"github.com/rnk/ai-tools/internal/document"
)

func TestNewSection(t *testing.T) {
	t.Parallel()

	section, err := document.NewSection(2, "intro", "Introduction", 1, 12)
	if err != nil {
		t.Fatalf("NewSection() error = %v", err)
	}

	if section.Level() != 2 {
		t.Fatalf("Level() = %d", section.Level())
	}
	if section.Anchor() != "intro" {
		t.Fatalf("Anchor() = %q", section.Anchor())
	}
	if section.LineCount() != 12 {
		t.Fatalf("LineCount() = %d, want 12", section.LineCount())
	}
	if !section.ContainsLine(5) {
		t.Fatal("expected line 5 to be contained")
	}
	if section.ContainsLine(20) {
		t.Fatal("did not expect line 20 to be contained")
	}
}

func TestNewSectionValidation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		run  func() error
		want string
	}{
		{
			name: "invalid level",
			run: func() error {
				_, err := document.NewSection(0, "a", "A", 1, 2)
				return err
			},
			want: "section level",
		},
		{
			name: "empty anchor",
			run: func() error {
				_, err := document.NewSection(1, " ", "A", 1, 2)
				return err
			},
			want: "anchor",
		},
		{
			name: "invalid line range",
			run: func() error {
				_, err := document.NewSection(1, "a", "A", 5, 2)
				return err
			},
			want: "end line",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.run()
			if err == nil {
				t.Fatal("error = nil, want error")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %q, want substring %q", err.Error(), tt.want)
			}
		})
	}
}

func TestSectionIsZero(t *testing.T) {
	t.Parallel()

	section := document.Section{}
	if !section.IsZero() {
		t.Fatal("zero section should report IsZero")
	}
}
