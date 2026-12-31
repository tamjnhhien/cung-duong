// File duy nhất trong web/src gọi xuống lõi Go WASM (dist/core.js) theo contract/core.d.ts.
let coreModule = null;

export async function initCore() {
  if (coreModule) return coreModule;
  const coreUrl = new URL("./core.js", document.baseURI).href;
  const mod = await import(/* @vite-ignore */ coreUrl);
  await mod.init();
  coreModule = mod;
  return mod;
}

export function planDay(input) {
  if (!coreModule) {
    throw new Error("Lõi Go WASM chưa được khởi tạo; hãy gọi initCore() trước.");
  }
  return coreModule.planDay(input);
}

export async function loadRouteGraph() {
  const graphUrl = new URL("./graph.json", document.baseURI).href;
  const resp = await fetch(graphUrl);
  if (!resp.ok) {
    throw new Error(`Không tải được dữ liệu tuyến đường (${resp.status})`);
  }
  return resp.json();
}
