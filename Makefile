# CI chỉ gọi bốn lệnh này. Bên trong dùng ngôn ngữ gì là tùy trang.
.PHONY: setup check build clean wasm
WASM_EXEC := $(shell GOROOT=$$(go env GOROOT); if [ -f "$$GOROOT/lib/wasm/wasm_exec.js" ]; then echo "$$GOROOT/lib/wasm/wasm_exec.js"; else echo "$$GOROOT/misc/wasm/wasm_exec.js"; fi)

setup:   ## cài thư viện
	@echo "Chưa có thư viện nào"

wasm:
	mkdir -p dist
	GOOS=js GOARCH=wasm go build -ldflags="-s -w" -trimpath -o dist/core.wasm ./core/cmd/wasm
	cp "$(WASM_EXEC)" dist/wasm_exec.js
	cp core/js/core.js dist/core.js

check:   ## lint và test
	go test ./...
	node --test "core/**/*.test.mjs"

build: clean wasm  ## xuất trang tĩnh vào dist/
	cp -R web/. dist/

clean:
	rm -rf dist
