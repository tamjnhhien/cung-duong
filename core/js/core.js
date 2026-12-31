// Module ES bọc lõi Go WASM theo đúng hợp đồng contract/core.d.ts.
let ready = null;

async function loadWasmBytes() {
  const wasmUrl = new URL("./core.wasm", import.meta.url);
  if (typeof window === "undefined" && typeof process !== "undefined") {
    const fs = await import("node:fs/promises");
    return fs.readFile(wasmUrl);
  }
  const resp = await fetch(wasmUrl);
  if (!resp.ok) {
    throw new Error(`Không tải được core.wasm (${resp.status})`);
  }
  return resp.arrayBuffer();
}

export async function init() {
  if (ready) return ready;
  ready = (async () => {
    await import("./wasm_exec.js");
    const go = new globalThis.Go();
    const bytes = await loadWasmBytes();
    const { instance } = await WebAssembly.instantiate(bytes, go.importObject);
    // go.run() chạy vòng lặp select{} vĩnh viễn nên không await; đợi đăng ký __cungDuongCore.
    go.run(instance);
    if (!globalThis.__cungDuongCore) {
      throw new Error("Lõi Go WASM không khởi tạo được __cungDuongCore");
    }
  })();
  return ready;
}

export function planDay(input) {
  if (!globalThis.__cungDuongCore) {
    throw new Error("Cần gọi init() trước khi dùng planDay()");
  }
  return globalThis.__cungDuongCore.planDay(input);
}
