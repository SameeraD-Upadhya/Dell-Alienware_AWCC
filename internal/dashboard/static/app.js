(() => {
  const token = new URLSearchParams(window.location.search).get("token") || "";
  const origin = window.location.origin;

  const modeBadge = document.getElementById("mode-badge");
  const tempsEl = document.getElementById("temps");
  const fansEl = document.getElementById("fans");
  const profilesEl = document.getElementById("profiles");
  const gmodeBtn = document.getElementById("gmode-btn");
  const resetBtn = document.getElementById("reset-btn");
  const readonlyBanner = document.getElementById("readonly-banner");
  const feedbackEl = document.getElementById("feedback");
  const themeBtn = document.getElementById("theme-toggle");

  const curveEnabledEl = document.getElementById("curve-enabled");
  const curveSvgEl = document.getElementById("curve-svg");
  const curveRowsEl = document.getElementById("curve-rows");
  const curveAddBtn = document.getElementById("curve-add");
  const curveSaveBtn = document.getElementById("curve-save");
  const failsafeInfoEl = document.getElementById("failsafe-info");

  let lastProfilesKey = "";
  let curvePoints = [];
  let liveMaxTemp = null;
  let lastReadOnly = false;

  themeBtn.addEventListener("click", () => {
    const root = document.documentElement;
    const isDark = root.getAttribute("data-theme") === "dark" ||
      (!root.getAttribute("data-theme") && window.matchMedia("(prefers-color-scheme: dark)").matches);
    root.setAttribute("data-theme", isDark ? "light" : "dark");
  });

  function setFeedback(msg) {
    feedbackEl.textContent = msg || "";
  }

  function labelForProfile(st, id) {
    if (id === 0) return "Custom";
    if (id === 0xAB) return "G-Mode";
    const found = (st.profiles || []).find((p) => p.ID === id);
    if (found) {
      return id === st.balanced_id ? "Balanced" : found.Name;
    }
    return id === st.balanced_id ? "Balanced" : "0x" + id.toString(16).toUpperCase();
  }

  function renderMetrics(container, items) {
    container.innerHTML = "";
    for (const item of items) {
      const card = document.createElement("div");
      card.className = "metric";
      const lbl = document.createElement("div");
      lbl.className = "label";
      lbl.textContent = item.label;
      const val = document.createElement("div");
      val.className = "value";
      val.textContent = item.value;
      card.appendChild(lbl);
      card.appendChild(val);
      container.appendChild(card);
    }
  }

  async function api(path, method = "GET", body = null) {
    const opts = {
      method,
      headers: {
        "X-G15Ctrl-Token": token,
      },
    };
    if (body !== null) {
      opts.headers["Content-Type"] = "application/json";
      opts.headers["Origin"] = origin;
      opts.body = JSON.stringify(body);
    }
    const resp = await fetch(path, opts);
    let data = null;
    try {
      data = await resp.json();
    } catch (_) {}
    if (!resp.ok) {
      throw new Error((data && data.error) || `HTTP ${resp.status}`);
    }
    return data;
  }

  function renderCurveSVG() {
    const w = 420, h = 180, padL = 36, padR = 14, padT = 14, padB = 26;
    const minT = 20, maxT = 110;
    const maxB = Math.max(100, ...curvePoints.map((p) => p.boost || 0));
    const sx = (t) => padL + ((Math.max(minT, Math.min(maxT, t)) - minT) / (maxT - minT)) * (w - padL - padR);
    const sy = (b) => padT + (1 - Math.max(0, Math.min(maxB, b)) / maxB) * (h - padT - padB);

    const ns = "http://www.w3.org/2000/svg";
    curveSvgEl.innerHTML = "";
    const add = (tag, attrs, text) => {
      const el = document.createElementNS(ns, tag);
      for (const [k, v] of Object.entries(attrs)) el.setAttribute(k, v);
      if (text !== undefined) el.textContent = text;
      curveSvgEl.appendChild(el);
    };

    // Grid lines & labels
    for (const t of [20, 40, 60, 80, 100]) {
      const x = sx(t);
      add("line", { x1: x, y1: padT, x2: x, y2: h - padB, stroke: "var(--border)", "stroke-width": 1 });
      add("text", { x, y: h - 8, fill: "var(--muted)", "font-size": 10, "text-anchor": "middle" }, `${t}°`);
    }
    for (const frac of [0, 0.5, 1]) {
      const b = Math.round(maxB * frac);
      const y = sy(b);
      add("line", { x1: padL, y1: y, x2: w - padR, y2: y, stroke: "var(--border)", "stroke-width": 1 });
      add("text", { x: padL - 6, y: y + 3, fill: "var(--muted)", "font-size": 10, "text-anchor": "end" }, String(b));
    }

    if (curvePoints.length >= 2) {
      const d = curvePoints.map((p, i) => `${i === 0 ? "M" : "L"}${sx(p.temp_c).toFixed(1)},${sy(p.boost).toFixed(1)}`).join(" ");
      add("path", { d, fill: "none", stroke: "var(--accent)", "stroke-width": 2 });
    }
    for (const p of curvePoints) {
      add("circle", { cx: sx(p.temp_c), cy: sy(p.boost), r: 4, fill: "var(--accent)" });
    }
    if (liveMaxTemp !== null) {
      const x = sx(liveMaxTemp);
      add("line", { x1: x, y1: padT, x2: x, y2: h - padB, stroke: "var(--danger)", "stroke-width": 1.5, "stroke-dasharray": "4 3" });
    }
  }

  function renderCurveRows() {
    curveRowsEl.innerHTML = "";
    curvePoints.forEach((p, idx) => {
      const row = document.createElement("div");
      row.className = "curve-row";

      const tLbl = document.createElement("span");
      tLbl.className = "muted";
      tLbl.textContent = "°C:";
      const tIn = document.createElement("input");
      tIn.type = "number";
      tIn.min = "20";
      tIn.max = "110";
      tIn.value = String(p.temp_c);
      tIn.disabled = lastReadOnly;
      tIn.addEventListener("input", () => {
        curvePoints[idx].temp_c = Number(tIn.value);
        renderCurveSVG();
      });

      const bLbl = document.createElement("span");
      bLbl.className = "muted";
      bLbl.textContent = "Boost:";
      const bIn = document.createElement("input");
      bIn.type = "number";
      bIn.min = "0";
      bIn.max = "255";
      bIn.value = String(p.boost);
      bIn.disabled = lastReadOnly;
      bIn.addEventListener("input", () => {
        curvePoints[idx].boost = Number(bIn.value);
        renderCurveSVG();
      });

      const rm = document.createElement("button");
      rm.type = "button";
      rm.textContent = "Remove";
      rm.disabled = lastReadOnly || curvePoints.length <= 2;
      rm.addEventListener("click", () => {
        curvePoints.splice(idx, 1);
        renderCurveRows();
        renderCurveSVG();
      });

      row.append(tLbl, tIn, bLbl, bIn, rm);
      curveRowsEl.appendChild(row);
    });
    curveEnabledEl.disabled = lastReadOnly;
    curveAddBtn.disabled = lastReadOnly;
    curveSaveBtn.disabled = lastReadOnly;
  }

  async function loadCurve() {
    try {
      const data = await api("/api/curve");
      if (data.curve && Array.isArray(data.curve.points)) {
        curveEnabledEl.checked = Boolean(data.curve.enabled);
        curvePoints = data.curve.points.map((p) => ({ temp_c: p.temp_c, boost: p.boost }));
      }
      if (data.failsafe_cpu_c) {
        failsafeInfoEl.textContent = `Failsafe: CPU ≥ ${data.failsafe_cpu_c}°C / GPU ≥ ${data.failsafe_gpu_c}°C (release −${data.failsafe_release_diff}°C)`;
      }
      renderCurveRows();
      renderCurveSVG();
    } catch (err) {
      setFeedback(`Curve load error: ${err.message}`);
    }
  }

  curveAddBtn.addEventListener("click", () => {
    const last = curvePoints[curvePoints.length - 1] || { temp_c: 50, boost: 0 };
    curvePoints.push({ temp_c: Math.min(110, last.temp_c + 5), boost: Math.min(255, last.boost + 10) });
    renderCurveRows();
    renderCurveSVG();
  });

  curveSaveBtn.addEventListener("click", async () => {
    try {
      const payload = {
        enabled: curveEnabledEl.checked,
        points: curvePoints.map((p) => ({ temp_c: Number(p.temp_c), boost: Number(p.boost) })),
      };
      await api("/api/curve", "POST", payload);
      setFeedback(payload.enabled ? "Fan curve saved and enabled" : "Fan curve saved (disabled)");
      await poll();
    } catch (err) {
      setFeedback(err.message);
    }
  });

  function renderStatus(st) {
    const inGMode = st.profile === 0xAB;
    lastReadOnly = Boolean(st.read_only);
    modeBadge.textContent = labelForProfile(st, st.profile);
    modeBadge.className = inGMode ? "badge gmode" : "badge";
    if (st.read_only) {
      readonlyBanner.textContent = st.awcc_process
        ? `AWCC is running (${st.awcc_process}) — dashboard is read-only.`
        : "AWCC is running — dashboard is read-only.";
    }
    readonlyBanner.classList.toggle("hidden", !st.read_only);

    let maxT = null;
    const temps = (st.sensors || []).map((s) => {
      const v = st.temps && st.temps[s.ID] !== undefined ? st.temps[s.ID] : null;
      if (v !== null && (maxT === null || v > maxT)) maxT = v;
      return {
        label: s.Name || `Sensor ${s.ID}`,
        value: v !== null ? `${v} °C` : "--",
      };
    });
    liveMaxTemp = maxT;
    renderMetrics(tempsEl, temps);
    renderCurveSVG();

    const fans = (st.fans || []).map((f) => {
      const rpm = st.rpms && st.rpms[f.ID] !== undefined ? `${st.rpms[f.ID]} RPM` : "--";
      const boost = st.has_boost && st.boosts && st.boosts[f.ID] !== undefined ? ` (boost ${st.boosts[f.ID]})` : "";
      return {
        label: f.Name || `Fan ${f.ID}`,
        value: rpm + boost,
      };
    });
    renderMetrics(fansEl, fans);

    const list = (st.profiles || []).filter((p) => p.ID !== 0xAB);
    const key = list.map((p) => p.ID).join(",");
    if (key !== lastProfilesKey) {
      profilesEl.innerHTML = "";
      for (const p of list) {
        const btn = document.createElement("button");
        btn.type = "button";
        btn.dataset.id = String(p.ID);
        btn.textContent = labelForProfile(st, p.ID);
        btn.addEventListener("click", async () => {
          try {
            await api("/api/profile", "POST", { id: p.ID });
            setFeedback(`Switched to ${labelForProfile(st, p.ID)}`);
            await poll();
          } catch (err) {
            setFeedback(err.message);
          }
        });
        profilesEl.appendChild(btn);
      }
      lastProfilesKey = key;
    }

    for (const btn of profilesEl.querySelectorAll("button")) {
      const id = Number(btn.dataset.id);
      btn.classList.toggle("active", !inGMode && st.profile === id);
      btn.disabled = st.read_only;
    }

    gmodeBtn.classList.toggle("active", inGMode);
    gmodeBtn.textContent = inGMode ? "G-Mode: ON" : "G-Mode: OFF";
    gmodeBtn.disabled = st.read_only;
    resetBtn.disabled = st.read_only;
    curveEnabledEl.disabled = lastReadOnly;
    curveAddBtn.disabled = lastReadOnly;
    curveSaveBtn.disabled = lastReadOnly;
  }

  gmodeBtn.addEventListener("click", async () => {
    try {
      const res = await api("/api/gmode", "POST", {});
      setFeedback(res.gmode ? "G-Mode enabled" : "G-Mode disabled");
      await poll();
    } catch (err) {
      setFeedback(err.message);
    }
  });

  resetBtn.addEventListener("click", async () => {
    try {
      await api("/api/reset", "POST", {});
      setFeedback("Reset to Safe Auto");
      await poll();
    } catch (err) {
      setFeedback(err.message);
    }
  });

  loadCurve();
  poll();
  setInterval(poll, 2000);

  async function poll() {
    try {
      const st = await api("/api/status");
      renderStatus(st);
    } catch (err) {
      setFeedback(`Status error: ${err.message}`);
    }
  }
})();
