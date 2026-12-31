<script>
  import { onMount } from "svelte";
  import { initCore, loadRouteGraph, planDay } from "./core-client.js";

  const SPEED_KMH = 38;
  const REST_KM_FALLBACK = 187.5;
  const STORAGE_DEPART = "travel:departMinute";
  const STORAGE_REST = "travel:restMinutes";

  // Bảng màu bầu trời theo giờ trong ngày (giữ nguyên sắc độ từ mẫu thiết kế).
  const SKY_STOPS = [
    [3, [22, 30, 60]],
    [5.2, [59, 63, 117]],
    [6, [240, 150, 90]],
    [7, [255, 222, 150]],
    [10, [255, 246, 214]],
    [15, [255, 240, 190]],
    [16.6, [255, 201, 107]],
    [17.4, [240, 122, 62]],
    [17.8, [178, 66, 106]],
    [18.4, [58, 52, 110]],
    [19.3, [20, 27, 56]],
    [27, [20, 27, 56]],
  ];

  const LABEL_OFFSET = {
    "Sài Gòn": [-16, 30, "end"],
    "Dầu Giây": [18, 26, "start"],
    "Định Quán": [22, 14, "start"],
    "Madaguôi": [22, 16, "start"],
    "Bảo Lộc": [14, 36, "start"],
    "Di Linh": [6, 38, "start"],
    "Đức Trọng": [22, 14, "start"],
    "Đà Lạt": [22, 8, "start"],
  };

  function todayVietnamISO() {
    // Tính ngày YYYY-MM-DD theo múi giờ Việt Nam (UTC+7) ở tầng UI rồi truyền vào lõi thuần Go.
    const now = new Date();
    const vn = new Date(now.getTime() + 7 * 60 * 60 * 1000);
    const y = vn.getUTCFullYear();
    const m = String(vn.getUTCMonth() + 1).padStart(2, "0");
    const d = String(vn.getUTCDate()).padStart(2, "0");
    return `${y}-${m}-${d}`;
  }

  function readStoredNumber(key, fallback, min, max) {
    try {
      const raw = localStorage.getItem(key);
      if (raw === null) return fallback;
      const n = Number(raw);
      if (Number.isFinite(n) && n >= min && n <= max) return n;
    } catch {
      // Bỏ qua khi trình duyệt chặn localStorage.
    }
    return fallback;
  }

  let departMinute = $state(readStoredNumber(STORAGE_DEPART, 9 * 60, 3 * 60, 14 * 60));
  let restMinutes = $state(readStoredNumber(STORAGE_REST, 60, 0, 4 * 60));
  let isNarrow = $state(false);
  let isMedium = $state(false);
  let ready = $state(false);
  let loadError = $state("");
  let routeBundle = $state(null);
  let hoveredIdx = $state(null);
  let tripDate = $state(todayVietnamISO());

  function savePref(key, value) {
    try {
      localStorage.setItem(key, String(value));
    } catch {
      // Bỏ qua khi trình duyệt chặn localStorage.
    }
  }

  function onDepartInput(e) {
    departMinute = Number(e.currentTarget.value);
    savePref(STORAGE_DEPART, departMinute);
  }

  function onRestInput(e) {
    restMinutes = Number(e.currentTarget.value);
    savePref(STORAGE_REST, restMinutes);
  }

  function formatClock(minutes) {
    const p = Math.round(minutes);
    const wrapped = ((p % 1440) + 1440) % 1440;
    const h = Math.floor(wrapped / 60);
    const m = wrapped % 60;
    return `${h}:${String(m).padStart(2, "0")}`;
  }

  function formatDuration(minutes) {
    const p = Math.round(Math.abs(minutes));
    if (p === 0) return "0 phút";
    if (p >= 60) {
      const h = Math.floor(p / 60);
      const m = p % 60;
      return m ? `${h} giờ ${m} phút` : `${h} giờ`;
    }
    return `${p} phút`;
  }

  function skyColorForMinute(minutes) {
    const h = minutes / 60;
    let i = 1;
    while (i < SKY_STOPS.length - 1 && SKY_STOPS[i][0] < h) i++;
    const [a, A] = SKY_STOPS[i - 1];
    const [b, B] = SKY_STOPS[i];
    const t = Math.min(1, Math.max(0, (h - a) / (b - a)));
    const rgb = A.map((v, k) => Math.round(v + (B[k] - v) * t));
    return `rgb(${rgb.join(",")})`;
  }

  let waypoints = $derived(routeBundle ? routeBundle.graph.waypoints : []);
  let milestones = $derived(routeBundle ? routeBundle.milestones : []);
  let baoLocKm = $derived.by(() => {
    const bl = milestones.find((m) => m.id === "bao-loc");
    return bl ? bl.km : REST_KM_FALLBACK;
  });

  let plan = $derived.by(() => {
    if (!ready || waypoints.length < 2) return null;
    const routePoints = waypoints.map((wp) => ({
      km: wp.km,
      lat: wp.lat,
      lon: wp.lon,
      elevation: wp.elevation,
    }));
    const rests = restMinutes > 0 ? [{ km: baoLocKm, minutes: restMinutes }] : [];
    const res = planDay({
      date: tripDate,
      departMinute,
      speedKmh: SPEED_KMH,
      rests,
      route: routePoints,
    });
    if (!res.ok) return null;
    return res.plan;
  });

  // Nội suy phút qua đoạn tuyến dựa trên kết quả passings thật từ lõi Go WASM.
  function passingAtFrac(f) {
    if (!plan || plan.passings.length < 2) return null;
    const ps = plan.passings;
    const maxIdx = ps.length - 1;
    const pos = Math.min(maxIdx, Math.max(0, f * maxIdx));
    const i0 = Math.floor(pos);
    const i1 = Math.min(maxIdx, i0 + 1);
    const t = pos - i0;
    const a = ps[i0];
    const b = ps[i1];
    return {
      km: a.km + (b.km - a.km) * t,
      minute: a.minute + (b.minute - a.minute) * t,
      sunriseMinute: a.sunriseMinute + (b.sunriseMinute - a.sunriseMinute) * t,
      sunsetMinute: a.sunsetMinute + (b.sunsetMinute - a.sunsetMinute) * t,
    };
  }

  let sunsetCross = $derived.by(() => {
    if (!plan || plan.passings.length < 2) return null;
    const ps = plan.passings;
    const n = ps.length - 1;
    for (let i = 0; i < n; i++) {
      const a = ps[i];
      const b = ps[i + 1];
      const da = a.minute - a.sunsetMinute;
      const db = b.minute - b.sunsetMinute;
      if (da <= 0 && db >= 0) {
        const denom = db - da;
        const fracInSeg = denom > 0 ? -da / denom : 0;
        const f = (i + fracInSeg) / n;
        const sunsetMin = a.sunsetMinute + (b.sunsetMinute - a.sunsetMinute) * fracInSeg;
        return { frac: f, sunsetMinute: sunsetMin };
      }
    }
    return null;
  });

  let destSunsetMinute = $derived.by(() => {
    if (!plan || plan.passings.length === 0) return 17 * 60 + 37;
    return plan.passings[plan.passings.length - 1].sunsetMinute;
  });

  let latestDepartQuarters = $derived.by(() => {
    if (!plan || plan.latestDepartMinute === null) return 3 * 60;
    const snapped = Math.floor(plan.latestDepartMinute / 15) * 15;
    return Math.max(3 * 60, Math.min(14 * 60, snapped));
  });

  // Nghỉ quá lâu thì ban ngày không đủ dài: muốn tới trước hoàng hôn phải đi từ lúc trời còn tối.
  let sunAllTheWay = $derived(!plan || latestDepartQuarters >= plan.passings[0].sunriseMinute);

  function applyKipNang() {
    departMinute = latestDepartQuarters;
    savePref(STORAGE_DEPART, departMinute);
  }

  let conclusionText = $derived.by(() => {
    if (loadError) return loadError;
    if (!plan) return "Đang tính cung đường và giờ mặt trời...";
    const arrive = plan.arriveMinute;
    const nextDay = arrive >= 1440 ? " hôm sau" : "";
    const darkKm = Math.round(plan.darkKm);
    if (arrive <= destSunsetMinute && darkKm === 0) {
      const margin = destSunsetMinute - arrive;
      return `Tới nơi lúc ${formatClock(arrive)}, trước khi mặt trời lặn ${formatDuration(margin)}.`;
    }
    if (arrive <= destSunsetMinute && darkKm > 0) {
      return `Tới nơi lúc ${formatClock(arrive)}, nhưng có ${darkKm} km chạy trước bình minh.`;
    }
    const suffix = darkKm > 8 ? ", gồm cả đèo Prenn." : ".";
    return `Tới nơi lúc ${formatClock(arrive)}${nextDay}. ${Math.max(1, darkKm)} km cuối chạy sau khi mặt trời lặn${suffix}`;
  });

  let routePathD = $derived.by(() => {
    if (waypoints.length < 2) return "";
    return "M" + waypoints.map((p) => `${p.x} ${p.y}`).join("L");
  });

  let routeSegments = $derived.by(() => {
    if (!plan || waypoints.length < 2) return [];
    const ps = plan.passings;
    const segs = [];
    for (let i = 0; i < waypoints.length - 1; i++) {
      const a = waypoints[i];
      const b = waypoints[i + 1];
      const midMinute = 0.5 * (ps[i].minute + ps[i + 1].minute);
      segs.push({
        d: `M${a.x} ${a.y}L${b.x} ${b.y}`,
        color: skyColorForMinute(midMinute),
      });
    }
    return segs;
  });

  let scaleC = $derived(isNarrow ? 2.2 : 1);

  let visibleMilestones = $derived.by(() => {
    const keep = isNarrow
      ? new Set(["Sài Gòn", "Định Quán", "Bảo Lộc", "Đà Lạt"])
      : isMedium
        ? new Set(milestones.map((m) => m.name).filter((n) => n !== "Đức Trọng"))
        : null;
    return milestones
      .filter((m) => !keep || keep.has(m.name))
      .map((m, idx, arr) => {
        const [dx, dy, anchor] =
          isNarrow && m.name === "Sài Gòn"
            ? [-12, 32, "start"]
            : isNarrow && m.name === "Đà Lạt"
              ? [-16, 6, "end"]
              : LABEL_OFFSET[m.name] || [16, 16, "start"];
        const pass = plan ? plan.passings[m.pointIdx] : null;
        return {
          ...m,
          tx: m.x + dx * (isNarrow ? 1.6 : 1),
          ty: m.y + dy * (isNarrow ? 1.7 : 1),
          anchor,
          clock: pass ? formatClock(pass.minute) : "--:--",
          elevText: `${Math.round(m.elevation).toLocaleString("vi-VN")} m`,
          xPct: `${m.frac * 100}%`,
          shift: idx === 0 ? "0" : idx === arr.length - 1 ? "-100%" : "-50%",
          align: idx === 0 ? "left" : idx === arr.length - 1 ? "right" : "center",
          timeColor: pass && pass.isDark ? "#ff9a6b" : "#ffd23f",
        };
      });
  });

  let skyStrips = $derived.by(() => {
    if (!plan) return [];
    const strips = [];
    for (let i = 0; i < 72; i++) {
      const p = passingAtFrac((i + 0.5) / 72);
      strips.push({
        x: i * 10,
        color: skyColorForMinute(p ? p.minute : departMinute),
      });
    }
    return strips;
  });

  function elevY(elev, k) {
    return 186 - (elev / 1500) * 116 * k;
  }

  function buildMountainPath(k, offset) {
    if (waypoints.length < 2) return "";
    const n = waypoints.length - 1;
    const pts = waypoints.map(
      (p, i) => `L${((i * 720) / n).toFixed(1)} ${(elevY(p.elevation, k) - offset).toFixed(1)}`
    );
    return `M0 262 ${pts.join(" ")} L720 262Z`;
  }

  let mountainNear = $derived(buildMountainPath(1, 0));
  let mountainFar = $derived(buildMountainPath(1.12, 16));

  let hoveredPoint = $derived.by(() => {
    if (hoveredIdx === null || !plan || !waypoints[hoveredIdx]) return null;
    const wp = waypoints[hoveredIdx];
    const pass = plan.passings[hoveredIdx];
    const n = waypoints.length - 1;
    return {
      wp,
      pass,
      frac: hoveredIdx / n,
      svgX: (hoveredIdx / n) * 720,
      svgY: elevY(wp.elevation, 1),
    };
  });

  function handleProfilePointer(e) {
    if (waypoints.length < 2) return;
    const rect = e.currentTarget.getBoundingClientRect();
    const frac = Math.min(1, Math.max(0, (e.clientX - rect.left) / rect.width));
    hoveredIdx = Math.round(frac * (waypoints.length - 1));
  }

  function handleProfileKeydown(e) {
    if (waypoints.length < 2) return;
    const maxIdx = waypoints.length - 1;
    if (e.key === "ArrowRight") {
      e.preventDefault();
      hoveredIdx = hoveredIdx === null ? 0 : Math.min(maxIdx, hoveredIdx + 1);
    } else if (e.key === "ArrowLeft") {
      e.preventDefault();
      hoveredIdx = hoveredIdx === null ? maxIdx : Math.max(0, hoveredIdx - 1);
    } else if (e.key === "Escape") {
      hoveredIdx = null;
    }
  }

  onMount(() => {
    const mq = window.matchMedia("(max-width: 720px)");
    const mqMedium = window.matchMedia("(min-width: 720.02px) and (max-width: 1100px)");
    const updateNarrow = () => {
      isNarrow = mq.matches;
      isMedium = mqMedium.matches;
    };
    mq.addEventListener("change", updateNarrow);
    mqMedium.addEventListener("change", updateNarrow);
    updateNarrow();

    Promise.all([initCore(), loadRouteGraph()])
      .then(([, bundle]) => {
        routeBundle = bundle;
        ready = true;
      })
      .catch((err) => {
        loadError = `Không khởi tạo được lõi tính đường: ${err.message}`;
      });

    return () => {
      mq.removeEventListener("change", updateNarrow);
      mqMedium.removeEventListener("change", updateNarrow);
    };
  });
</script>

<div class="cd">
  <main class={["map-stage", isNarrow && "narrow"]}>
    <div class={["map-frame", isNarrow && "narrow"]}>
      <img
        src="./dia-hinh.jpg"
        alt="Bản đồ địa hình từ Sài Gòn lên cao nguyên Lâm Đồng"
        class="terrain-img"
      />
      <svg
        viewBox="0 0 1360 860"
        role="img"
        aria-label="Tuyến đường Sài Gòn lên Đà Lạt, mỗi đoạn mang màu trời lúc xe chạy qua"
        class="route-svg"
      >
        {#if routePathD}
          <path
            d={routePathD}
            fill="none"
            stroke="#22302b"
            stroke-width={13 * scaleC}
            stroke-linecap="round"
            stroke-linejoin="round"
          />
          {#each routeSegments as seg}
            <path
              d={seg.d}
              fill="none"
              stroke={seg.color}
              stroke-width={7 * scaleC}
              stroke-linecap="round"
              class="route-seg"
            />
          {/each}
          {#each visibleMilestones as m}
            <g>
              <circle
                cx={m.x}
                cy={m.y}
                r={7 * scaleC}
                fill="#ffffff"
                stroke="#22302b"
                stroke-width={3 * scaleC}
              />
              <text
                x={m.tx}
                y={m.ty}
                text-anchor={m.anchor}
                font-family="'Barlow Condensed', sans-serif"
                font-weight="600"
                font-size={23 * scaleC}
                fill="#22302b"
                stroke="#f3efd2"
                stroke-width={5 * scaleC}
                stroke-linejoin="round"
                paint-order="stroke"
              >
                {m.name}
              </text>
            </g>
          {/each}
          {#if hoveredPoint}
            <g class="map-cursor">
              <circle
                cx={hoveredPoint.wp.x}
                cy={hoveredPoint.wp.y}
                r={13 * scaleC}
                fill="#ffd23f"
                fill-opacity="0.4"
                stroke="#22302b"
                stroke-width={2.5 * scaleC}
              />
              <circle
                cx={hoveredPoint.wp.x}
                cy={hoveredPoint.wp.y}
                r={6.5 * scaleC}
                fill="#e4572e"
                stroke="#ffffff"
                stroke-width={2.5 * scaleC}
              />
            </g>
          {/if}
        {/if}
      </svg>
    </div>

    <header class="hero-copy">
      <div class="brand">Cung Đường</div>
      <h1>Sài Gòn lên Đà&nbsp;Lạt</h1>
      <p class="conclusion" role="status">{conclusionText}</p>
    </header>
  </main>

  <section class="controls" aria-label="Chỉnh chuyến đi">
    <div class="slider-group">
      <label for="xp">
        <span>Xuất phát</span>
        <b>{formatClock(departMinute)}</b>
      </label>
      <input
        id="xp"
        type="range"
        min={3 * 60}
        max={14 * 60}
        step={15}
        value={departMinute}
        oninput={onDepartInput}
      />
    </div>

    <div class="slider-group">
      <label for="nghi">
        <span>Nghỉ ở Bảo Lộc</span>
        <b>{restMinutes > 0 ? formatDuration(restMinutes) : "không nghỉ"}</b>
      </label>
      <input
        id="nghi"
        type="range"
        min={0}
        max={4 * 60}
        step={15}
        value={restMinutes}
        oninput={onRestInput}
      />
    </div>

    <button type="button" class="sun-btn" onclick={applyKipNang}>
      {sunAllTheWay ? "Kịp nắng" : "Tới trước hoàng hôn"}: đi lúc {formatClock(latestDepartQuarters)}
    </button>
  </section>

  <!-- Mặt cắt độ cao tương tác: chạm, rê chuột hoặc bấm phím mũi tên để chiếu sáng đúng điểm trên bản đồ -->
  <section class="elevation-band" aria-label="Độ cao và màu trời dọc đường">
    <div
      class="elevation-probe-layer"
      role="slider"
      tabindex="0"
      aria-label="Soi vị trí trên mặt cắt độ cao"
      aria-valuemin={0}
      aria-valuemax={Math.max(1, waypoints.length - 1)}
      aria-valuenow={hoveredIdx ?? 0}
      aria-valuetext={hoveredPoint
        ? `km ${Math.round(hoveredPoint.wp.km)}, độ cao ${Math.round(hoveredPoint.wp.elevation)} mét, lúc ${formatClock(hoveredPoint.pass.minute)}`
        : "Chưa chọn điểm trên mặt cắt"}
      onpointermove={handleProfilePointer}
      onpointerdown={handleProfilePointer}
      onpointerleave={() => (hoveredIdx = null)}
      onblur={() => (hoveredIdx = null)}
      onkeydown={handleProfileKeydown}
    ></div>
    <svg viewBox="0 0 720 262" preserveAspectRatio="none" aria-hidden="true" class="band-svg">
      {#each skyStrips as strip}
        <rect x={strip.x} y="0" width="10.6" height="262" fill={strip.color} class="sky-strip" />
      {/each}
    </svg>

    {#if sunsetCross && sunsetCross.frac > 0 && sunsetCross.frac < 1}
      <div class="sunset-label" style:left={`${(sunsetCross.frac * 100).toFixed(1)}%`}>
        mặt trời lặn {formatClock(sunsetCross.sunsetMinute)}
      </div>
      <div class="sunset-orb" style:left={`${(sunsetCross.frac * 100).toFixed(1)}%`} aria-hidden="true"></div>
    {/if}

    <svg viewBox="0 0 720 262" preserveAspectRatio="none" aria-hidden="true" class="band-svg">
      {#if mountainFar}
        <path d={mountainFar} fill="#3f6b57" fill-opacity="0.55" />
      {/if}
      {#if mountainNear}
        <path d={mountainNear} fill="#22302b" />
      {/if}
      {#if hoveredPoint}
        <line
          x1={hoveredPoint.svgX}
          y1="0"
          x2={hoveredPoint.svgX}
          y2="196"
          stroke="#22302b"
          stroke-width="2"
          stroke-dasharray="4 4"
        />
        <circle
          cx={hoveredPoint.svgX}
          cy={hoveredPoint.svgY}
          r="6"
          fill="#e4572e"
          stroke="#ffffff"
          stroke-width="2.5"
        />
      {/if}
    </svg>

    {#if hoveredPoint}
      <div
        class="probe-pill"
        style:left={`${Math.min(82, Math.max(18, hoveredPoint.frac * 100)).toFixed(1)}%`}
        aria-live="polite"
      >
        <b>{formatClock(hoveredPoint.pass.minute)}</b>
        <span>km {Math.round(hoveredPoint.wp.km)} · {Math.round(hoveredPoint.wp.elevation).toLocaleString("vi-VN")} m</span>
      </div>
    {/if}

    <div class="milestones-row">
      {#each visibleMilestones as g}
        <div
          class="milestone-tick"
          style:left={g.xPct}
          style:transform={`translateX(${g.shift})`}
          style:text-align={g.align}
        >
          <b style:color={g.timeColor}>{g.clock}</b>
          <span class="m-name">{g.name}</span>
          <span class="m-elev">{g.elevText}</span>
        </div>
      {/each}
    </div>
  </section>

  <footer>
    Độ cao và nền địa hình từ AWS Terrain Tiles; tuyến tham chiếu quốc lộ 20 (OpenStreetMap ODbL); giờ mặt trời tự tính trong lõi Go WASM; quãng đường khoảng 300 km, chạy trung bình 38 km/h.
  </footer>
</div>

<style>
  :global(body) {
    margin: 0;
    background: #22302b;
  }

  .cd {
    font-family: "Barlow", system-ui, sans-serif;
    font-weight: 500;
    font-size: 17px;
    line-height: 1.45;
    color: #22302b;
    background: #22302b;
    min-height: 100vh;
    overflow-x: hidden;
  }

  .cd :global(:focus-visible) {
    outline: 3px solid #ffd23f;
    outline-offset: 3px;
  }

  .map-stage {
    position: relative;
    overflow: hidden;
    background: #b7c795;
    height: 600px;
  }

  .map-stage.narrow {
    height: 610px;
  }

  .map-frame {
    position: absolute;
    top: 0;
    left: 0;
    width: max(100%, 1360px);
    aspect-ratio: 1360 / 860;
  }

  .map-frame.narrow {
    top: 262px;
    left: -108px;
    width: 640px;
  }

  .terrain-img,
  .route-svg {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    display: block;
  }

  .route-svg {
    overflow: visible;
  }

  .route-seg {
    transition: stroke 120ms ease;
  }

  .hero-copy {
    position: relative;
    padding: clamp(18px, 2.6vw, 36px) clamp(16px, 3.4vw, 48px);
    max-width: 540px;
  }

  .brand {
    font-family: "Barlow Condensed", sans-serif;
    font-weight: 700;
    font-size: 24px;
    line-height: 1;
  }

  h1 {
    margin: clamp(14px, 2vw, 28px) 0 22px;
    max-width: 5.2em;
    font-family: "Barlow Condensed", sans-serif;
    font-weight: 700;
    font-size: clamp(46px, 6.4vw, 88px);
    line-height: 0.92;
    letter-spacing: -0.01em;
  }

  .conclusion {
    margin: 0;
    font-size: clamp(18px, 1.6vw, 21px);
    font-weight: 600;
    max-width: 24em;
  }

  .controls {
    background: #22302b;
    color: #f3f1e2;
    padding: 12px clamp(16px, 3.4vw, 48px);
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(260px, 100%), 1fr));
    gap: 4px 44px;
    align-items: center;
  }

  .slider-group label {
    display: flex;
    justify-content: space-between;
    gap: 12px;
    align-items: baseline;
  }

  .slider-group b {
    font-family: "Barlow Condensed", sans-serif;
    font-size: 26px;
    line-height: 1;
  }

  input[type="range"] {
    appearance: none;
    -webkit-appearance: none;
    width: 100%;
    height: 44px;
    margin: 0;
    background: transparent;
    cursor: pointer;
  }

  input[type="range"]::-webkit-slider-runnable-track {
    height: 6px;
    border-radius: 3px;
    background: #7f9188;
  }

  input[type="range"]::-moz-range-track {
    height: 6px;
    border-radius: 3px;
    background: #7f9188;
  }

  input[type="range"]::-webkit-slider-thumb {
    -webkit-appearance: none;
    width: 30px;
    height: 30px;
    margin-top: -12px;
    border-radius: 50%;
    border: 4px solid #ffffff;
    background: #e4572e;
  }

  input[type="range"]::-moz-range-thumb {
    width: 24px;
    height: 24px;
    border-radius: 50%;
    border: 4px solid #ffffff;
    background: #e4572e;
  }

  .sun-btn {
    font: 600 19px "Barlow", sans-serif;
    color: #22302b;
    background: #ffd23f;
    border: 0;
    border-radius: 6px;
    min-height: 54px;
    padding: 10px 20px;
    cursor: pointer;
    transition: transform 100ms ease, background-color 120ms ease;
  }

  .sun-btn:hover {
    background: #ffe072;
  }

  .sun-btn:active {
    transform: translateY(1px);
  }

  .elevation-band {
    position: relative;
    height: 262px;
    overflow: hidden;
  }

  .elevation-probe-layer {
    position: absolute;
    inset: 0;
    z-index: 3;
    cursor: crosshair;
    touch-action: pan-y;
  }

  .band-svg {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    pointer-events: none;
  }

  .sky-strip {
    transition: fill 120ms ease;
  }

  .sunset-label {
    position: absolute;
    top: 14px;
    transform: translateX(-100%);
    padding-right: 40px;
    white-space: nowrap;
    font-weight: 600;
    color: #22302b;
    pointer-events: none;
  }

  .sunset-orb {
    position: absolute;
    top: 6px;
    width: 60px;
    height: 60px;
    margin-left: -30px;
    border-radius: 50%;
    background: #ffd23f;
    pointer-events: none;
  }

  .probe-pill {
    position: absolute;
    top: 10px;
    transform: translateX(-50%);
    background: #22302b;
    color: #f3f1e2;
    padding: 4px 10px;
    border-radius: 4px;
    font-size: 14px;
    display: flex;
    gap: 8px;
    align-items: baseline;
    white-space: nowrap;
    pointer-events: none;
    z-index: 2;
  }

  .probe-pill b {
    font-family: "Barlow Condensed", sans-serif;
    font-size: 18px;
    color: #ffd23f;
  }

  .milestones-row {
    position: absolute;
    left: clamp(16px, 3.4vw, 48px);
    right: clamp(16px, 3.4vw, 48px);
    bottom: 12px;
    height: 66px;
    color: #f3f1e2;
    pointer-events: none;
  }

  .milestone-tick {
    position: absolute;
    line-height: 1.15;
    white-space: nowrap;
  }

  .milestone-tick b {
    display: block;
    font-family: "Barlow Condensed", sans-serif;
    font-size: 25px;
  }

  .m-name {
    display: block;
    font-size: 16px;
  }

  .m-elev {
    display: block;
    font-size: 14px;
  }

  footer {
    padding: 10px clamp(16px, 3.4vw, 48px) 16px;
    color: #c9d3c6;
    font-size: 14px;
  }

  /* Máy tính bảng: thu cả tuyến vào khung để Đà Lạt không bị cắt, câu kết luận nép về bên trái tuyến. */
  @media (min-width: 720.02px) and (max-width: 1100px) {
    .map-frame {
      width: calc(100vw * 1360 / 1100);
    }

    .map-stage {
      height: calc(100vw * 0.68);
    }

    .conclusion {
      max-width: 16em;
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .route-seg,
    .sky-strip,
    .sun-btn {
      transition: none;
    }
  }
</style>
