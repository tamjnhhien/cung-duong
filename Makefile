# CI chỉ gọi bốn lệnh này. Bên trong dùng ngôn ngữ gì là tùy trang.
.PHONY: setup check build clean wasm data
WASM_EXEC := $(shell GOROOT=$$(go env GOROOT); if [ -f "$$GOROOT/lib/wasm/wasm_exec.js" ]; then echo "$$GOROOT/lib/wasm/wasm_exec.js"; else echo "$$GOROOT/misc/wasm/wasm_exec.js"; fi)

setup:   ## cài thư viện
	if [ -f web/package-lock.json ]; then npm --prefix web ci; else npm --prefix web install; fi

data:
	mkdir -p web/public
	go run ./core/cmd/builddata docs/design/route.json web/public/graph.json
	cp docs/design/dia-hinh.jpg web/public/dia-hinh.jpg

wasm:
	mkdir -p dist
	GOOS=js GOARCH=wasm go build -ldflags="-s -w" -trimpath -o dist/core.wasm ./core/cmd/wasm
	cp "$(WASM_EXEC)" dist/wasm_exec.js
	cp core/js/core.js dist/core.js

check: wasm  ## lint và test
	go vet ./core/...
	go test -v ./core/...
	node --test "core/**/*.test.mjs"

build: clean data  ## xuất trang tĩnh vào dist/
	npm --prefix web run build
	$(MAKE) wasm

clean:
	rm -rf dist web/public
