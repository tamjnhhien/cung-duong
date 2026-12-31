import test from "node:test";
import assert from "node:assert/strict";
import fs from "node:fs";
import { init, planDay } from "../dist/core.js";

const routeData = JSON.parse(fs.readFileSync("docs/design/route.json", "utf8")).points.map((p) => ({
  km: p.km,
  lat: p.lat,
  lon: p.lon,
  elevation: p.elevation,
}));

test("WASM core.js khởi tạo và chạy đúng hợp đồng contract/core.d.ts", async () => {
  await init();

  const ok = planDay({
    date: "2026-12-31",
    departMinute: 9 * 60,
    speedKmh: 38,
    rests: [{ km: 187.5, minutes: 60 }],
    route: routeData,
  });

  assert.equal(ok.ok, true);
  assert.equal(ok.plan.passings.length, routeData.length);
  assert.ok(ok.plan.arriveMinute > 17 * 60, "Xuất phát 9:00 nghỉ 1 giờ phải tới sau 17:00");
  assert.ok(ok.plan.darkKm > 0, "Cảnh báo khi giờ tới dự kiến sau hoàng hôn: darkKm > 0");
  assert.equal(typeof ok.plan.latestDepartMinute, "number");

  const early = planDay({
    date: "2026-12-31",
    departMinute: 7 * 60,
    speedKmh: 38,
    rests: [{ km: 187.5, minutes: 60 }],
    route: routeData,
  });
  assert.equal(early.ok, true);
  assert.equal(early.plan.darkKm, 0, "Xuất phát 7:00 phải tới trước hoàng hôn, darkKm = 0");

  const badDate = planDay({
    date: "2026-02-30",
    departMinute: 480,
    speedKmh: 38,
    rests: [],
    route: routeData,
  });
  assert.deepEqual(badDate, { ok: false, error: "BAD_DATE" });

  const badSpeed = planDay({
    date: "2026-12-31",
    departMinute: 480,
    speedKmh: -10,
    rests: [],
    route: routeData,
  });
  assert.deepEqual(badSpeed, { ok: false, error: "BAD_SPEED" });
});
