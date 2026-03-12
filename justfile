export GOEXPERIMENT := "jsonv2"
export CGO_ENABLED := "0"

# バイナリビルド
build:
    go build -o solvion ./cmd/solvion

# テスト実行
test:
    go test ./...

# ベンチマーク
bench:
    go test -bench=. -benchmem ./...

# lint
lint:
    go vet ./...

# 実行 (引数付き)
run *args:
    go run ./cmd/solvion {{args}}

# クリーン
clean:
    rm -f solvion
