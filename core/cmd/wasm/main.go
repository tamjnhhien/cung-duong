//go:build js && wasm

package main

import (
	"syscall/js"
)

func main() {
	api := js.Global().Get("Object").New()
	api.Set("planDay", js.FuncOf(func(this js.Value, args []js.Value) any {
		// Hàm tối thiểu để thông đường ống Go -> WASM -> core.js -> trình duyệt.
		res := js.Global().Get("Object").New()
		res.Set("ok", false)
		res.Set("error", "BAD_ROUTE")
		return res
	}))
	js.Global().Set("__cungDuongCore", api)
	select {}
}
