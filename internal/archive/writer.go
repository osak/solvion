package archive

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/osak/solvion/internal/collector"
)

type Writer struct {
	OutputDir string
	Logger    *slog.Logger
}

func NewWriter(outputDir string, logger *slog.Logger) *Writer {
	return &Writer{OutputDir: outputDir, Logger: logger}
}

// Write は item を 2 ファイルとして OutputDir/sourceName/id.txt および .json に書き出す。
func (w *Writer) Write(sourceName string, item collector.CollectedItem) error {
	dir := filepath.Join(w.OutputDir, sourceName)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("creating directory %s: %w", dir, err)
	}

	txtPath := filepath.Join(dir, item.ID+".txt")
	if err := os.WriteFile(txtPath, []byte(item.TextContent), 0644); err != nil {
		return fmt.Errorf("writing text file %s: %w", txtPath, err)
	}
	w.Logger.Debug("wrote text file", "path", txtPath)

	jsonPath := filepath.Join(dir, item.ID+".json")
	if err := os.WriteFile(jsonPath, item.JSONContent, 0644); err != nil {
		return fmt.Errorf("writing json file %s: %w", jsonPath, err)
	}
	w.Logger.Debug("wrote json file", "path", jsonPath)

	return nil
}
