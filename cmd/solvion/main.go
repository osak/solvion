package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sync"

	"github.com/osak/solvion/internal/archive"
	"github.com/osak/solvion/internal/collector"
	"github.com/osak/solvion/internal/config"
	mastodonpkg "github.com/osak/solvion/internal/mastodon"
	zennpkg "github.com/osak/solvion/internal/zenn"
)

func main() {
	// フラグ定義
	configPath := flag.String("config", defaultConfigPath(), "path to config file")
	source := flag.String("source", "all", "source to collect: mastodon, zenn-articles, zenn-scraps, all")
	outputDir := flag.String("output-dir", "", "override output directory")
	sinceID := flag.String("since-id", "", "collect items after this ID")
	verbose := flag.Bool("verbose", false, "enable debug logging")
	flag.Parse()

	// ログ設定
	logLevel := slog.LevelInfo
	if *verbose {
		logLevel = slog.LevelDebug
	}
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: logLevel}))
	slog.SetDefault(logger)

	if err := run(context.Background(), *configPath, *source, *outputDir, *sinceID, logger); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func defaultConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ".config/solvion/config.json"
	}
	return filepath.Join(home, ".config", "solvion", "config.json")
}

func run(ctx context.Context, configPath, source, outputDirOverride, sinceID string, logger *slog.Logger) error {
	cfg, err := config.Load(configPath)
	if err != nil {
		return fmt.Errorf("loading config from %s: %w", configPath, err)
	}

	if outputDirOverride != "" {
		cfg.OutputDir = outputDirOverride
	}
	if cfg.OutputDir == "" {
		cfg.OutputDir = "./archive"
	}

	writer := archive.NewWriter(cfg.OutputDir, logger)

	// コレクターを選択
	var collectors []collector.Collector
	switch source {
	case "mastodon":
		collectors = []collector.Collector{mastodonpkg.NewMastodonCollector(cfg.Mastodon, logger)}
	case "zenn-articles":
		collectors = []collector.Collector{zennpkg.NewArticleCollector(cfg.Zenn, logger)}
	case "zenn-scraps":
		collectors = []collector.Collector{zennpkg.NewScrapCollector(cfg.Zenn, logger)}
	case "all":
		collectors = []collector.Collector{
			mastodonpkg.NewMastodonCollector(cfg.Mastodon, logger),
			zennpkg.NewArticleCollector(cfg.Zenn, logger),
			zennpkg.NewScrapCollector(cfg.Zenn, logger),
		}
	default:
		return fmt.Errorf("unknown source: %s", source)
	}

	// 並列実行 (Go 1.25: wg.Go)
	var (
		mu   sync.Mutex
		errs []error
		wg   sync.WaitGroup
	)
	for _, col := range collectors {
		col := col
		wg.Go(func() {
			logger.Info("collecting", "source", col.SourceName())
			items, err := col.Collect(ctx, sinceID)
			if err != nil {
				mu.Lock()
				errs = append(errs, fmt.Errorf("collect %s: %w", col.SourceName(), err))
				mu.Unlock()
				return
			}
			for _, item := range items {
				if err := writer.Write(col.SourceName(), item); err != nil {
					mu.Lock()
					errs = append(errs, fmt.Errorf("write %s/%s: %w", col.SourceName(), item.ID, err))
					mu.Unlock()
					return
				}
			}
			logger.Info("done", "source", col.SourceName(), "items", len(items))
		})
	}
	wg.Wait()

	return errors.Join(errs...)
}
