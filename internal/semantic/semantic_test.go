package semantic

import "testing"

func TestSplitText(t *testing.T) {
	chunks := SplitText("hello world. second sentence. third sentence.", ChunkOptions{ChunkSize: 20, Overlap: 5, Separators: []string{". ", " ", ""}})
	if len(chunks) < 2 {
		t.Fatalf("expected multiple chunks, got %v", chunks)
	}
	if SplitText("  ", DefaultChunkOptions()) != nil {
		t.Fatalf("empty text should return nil")
	}
	one := SplitText("short", DefaultChunkOptions())
	if len(one) != 1 || one[0] != "short" {
		t.Fatalf("short text chunk = %v", one)
	}
}
