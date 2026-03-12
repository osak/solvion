package archive

import (
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/osak/solvion/internal/collector"
)

func TestWriter_Write(t *testing.T) {
	_ = t.Context() // Go 1.24+ で利用可能であることを確認

	tmpDir, err := os.MkdirTemp("", "archive-writer-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelDebug}))
	w := NewWriter(tmpDir, logger)

	item := collector.CollectedItem{
		ID:          "test-item-123",
		TextContent: "Hello, world!\nThis is a test.",
		JSONContent: []byte(`{"id":"test-item-123","content":"Hello, world!"}`),
	}

	if err := w.Write("mastodon", item); err != nil {
		t.Fatalf("Write returned error: %v", err)
	}

	// .txt ファイルの確認
	txtPath := filepath.Join(tmpDir, "mastodon", "test-item-123.txt")
	txtData, err := os.ReadFile(txtPath)
	if err != nil {
		t.Fatalf("txt file not found at %s: %v", txtPath, err)
	}
	if got, want := string(txtData), item.TextContent; got != want {
		t.Errorf("txt file content mismatch: got %q, want %q", got, want)
	}

	// .json ファイルの確認
	jsonPath := filepath.Join(tmpDir, "mastodon", "test-item-123.json")
	jsonData, err := os.ReadFile(jsonPath)
	if err != nil {
		t.Fatalf("json file not found at %s: %v", jsonPath, err)
	}
	if got, want := string(jsonData), string(item.JSONContent); got != want {
		t.Errorf("json file content mismatch: got %q, want %q", got, want)
	}
}

func TestWriter_Write_CreatesDirectory(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "archive-writer-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// 存在しないサブディレクトリを使う
	outputDir := filepath.Join(tmpDir, "nonexistent", "nested")
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	w := NewWriter(outputDir, logger)

	item := collector.CollectedItem{
		ID:          "slug-abc",
		TextContent: "content",
		JSONContent: []byte(`{}`),
	}

	if err := w.Write("zenn/articles", item); err != nil {
		t.Fatalf("Write returned error: %v", err)
	}

	txtPath := filepath.Join(outputDir, "zenn/articles", "slug-abc.txt")
	if _, err := os.Stat(txtPath); err != nil {
		t.Errorf("expected txt file to exist at %s: %v", txtPath, err)
	}

	jsonPath := filepath.Join(outputDir, "zenn/articles", "slug-abc.json")
	if _, err := os.Stat(jsonPath); err != nil {
		t.Errorf("expected json file to exist at %s: %v", jsonPath, err)
	}
}

func TestWriter_Write_Overwrites(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "archive-writer-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	w := NewWriter(tmpDir, logger)

	item := collector.CollectedItem{
		ID:          "overwrite-test",
		TextContent: "original content",
		JSONContent: []byte(`{"version":1}`),
	}

	// 1回目の書き出し
	if err := w.Write("source", item); err != nil {
		t.Fatalf("first Write returned error: %v", err)
	}

	// 内容を変えて2回目の書き出し
	item.TextContent = "updated content"
	item.JSONContent = []byte(`{"version":2}`)
	if err := w.Write("source", item); err != nil {
		t.Fatalf("second Write returned error: %v", err)
	}

	txtPath := filepath.Join(tmpDir, "source", "overwrite-test.txt")
	txtData, err := os.ReadFile(txtPath)
	if err != nil {
		t.Fatalf("txt file not found: %v", err)
	}
	if got, want := string(txtData), "updated content"; got != want {
		t.Errorf("txt file not overwritten: got %q, want %q", got, want)
	}

	jsonPath := filepath.Join(tmpDir, "source", "overwrite-test.json")
	jsonData, err := os.ReadFile(jsonPath)
	if err != nil {
		t.Fatalf("json file not found: %v", err)
	}
	if got, want := string(jsonData), `{"version":2}`; got != want {
		t.Errorf("json file not overwritten: got %q, want %q", got, want)
	}
}
