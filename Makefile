WEB ?= ../paperdisks/paperdisks/public/uno

web:
	GOOS=js GOARCH=wasm go build -ldflags="-s -w" -o $(WEB)/uno.wasm .
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" $(WEB)/

.PHONY: web
