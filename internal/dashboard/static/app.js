(() => {
  const token = new URLSearchParams(window.location.search).get("token") || "";

  const modeBadge = document.getElementById("mode-badge");
  const pillCpu = document.getElementById("pill-cpu");
  const pillGpu = document.getElementById("pill-gpu");
  const pillFans = document.getElementById("pill-fans");
  const pillBatt = document.getElementById("pill-batt");
  const readonlyBanner = document.getElementById("readonly-banner");
  const feedbackEl = document.getElementById("feedback");
  const themeBtn = document.getElementById("theme-toggle");

  const tabBtns = Array.from(document.querySelectorAll(".tab"));
  const panels = {
    thermal: document.getElementById("panel-thermal"),
    charging: document.getElementById("panel-charging"),
    curve: document.getElementById("panel-curve"),
  };

  const thermalCardsEl = document.getElementById("thermal-cards");
  const resetBtn = document.getElementById("reset-btn");

  const chargeMetaEl = document.getElementById("charge-meta");
  const chargeUnsupportedEl = document.getElementById("charge-unsupported");
  const chargeCardsEl = document.getElementById("charge-cards");

  const curveEnabledEl = document.getElementById("curve-enabled");
  const curveSvgEl = document.getElementById("curve-svg");
  const curveRowsEl = document.getElementById("curve-rows");
  const curveAddBtn = document.getElementById("curve-add");
  const curveSaveBtn = document.getElementById("curve-save");
  const failsafeInfoEl = document.getElementById("failsafe-info");

  const ICONS = {
    battery: `<svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M11 20A7 7 0 0 1 9.8 6.1C15.5 5 17 4.48 19 2c1 2 2 4.18 2 8 0 5.5-4.78 10-10 10Z"/><path d="M2 21c0-3 1.85-5.36 5.08-6C9.5 14.52 12 13 13 12"/></svg>`,
    quiet: `<svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M11 5L6 9H2v6h4l5 4V5z"/><line x1="22" y1="9" x2="16" y2="15"/><line x1="16" y1="9" x2="22" y2="15"/></svg>`,
    balanced: `<svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="4" width="18" height="16" rx="2"/><path d="M7 12h2l2-4 2 8 2-4h2"/></svg>`,
    performance: `<svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M12 14l4-4"/><path d="M3.34 19a10 10 0 1 1 17.32 0"/></svg>`,
    gmode: `<svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M8.5 14.5A2.5 2.5 0 0 0 11 12c0-1.38-.5-2-1-3-1.072-2.143-.224-4.054 2-6 .5 2.5 2 4.9 4 6.5 2 1.6 3 3.5 3 5.5a7 7 0 1 1-14 0c0-1.153.433-2.294 1-3a2.5 2.5 0 0 0 2.5 2.5z"/></svg>`,
    custom: `<svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><line x1="4" y1="21" x2="4" y2="14"/><line x1="4" y1="10" x2="4" y2="3"/><line x1="12" y1="21" x2="12" y2="12"/><line x1="12" y1="8" x2="12" y2="3"/><line x1="20" y1="21" x2="20" y2="16"/><line x1="20" y1="12" x2="20" y2="3"/><line x1="2" y1="14" x2="6" y2="14"/><line x1="10" y1="8" x2="14" y2="8"/><line x1="18" y1="16" x2="22" y2="16"/></svg>`,
    adaptive: `<svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M17 2l4 4-4 4"/><path d="M3 11v-1a4 4 0 0 1 4-4h14"/><path d="M7 22l-4-4 4-4"/><path d="M21 13v1a4 4 0 0 1-4 4H3"/></svg>`,
    alwaysAC: `<svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M12 22v-5"/><path d="M9 8V2"/><path d="M15 8V2"/><path d="M18 8v5a4 4 0 0 1-4 4h-4a4 4 0 0 1-4-4V8Z"/></svg>`,
    express: `<svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><polygon points="13 2 3 14 12 14 11 22 21 10 12 10 13 2"/></svg>`,
    standard: `<svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="9"/><path d="M12 12l3-4"/></svg>`,
  };

  const THERMAL_META = {
    0xA5: { icon: ICONS.battery, desc: "Minimizes power draw and fan activity to maximize battery runtime." },
    0xA3: { icon: ICONS.quiet, desc: "Processor and cooling fan speed are adjusted to reduce fan noise." },
    0xA0: { icon: ICONS.balanced, desc: "Standard setting balancing performance, fan noise, and temperature." },
    0xA1: { icon: ICONS.performance, desc: "Processor and cooling fan speed are increased for higher performance." },
    0xAB: { icon: ICONS.gmode, desc: "Maximum thermal headroom and boosted fan cooling for heavy loads." },
    0x00: { icon: ICONS.custom, desc: "User-defined custom fan boost preset." },
  };

  const CHARGE_META = {
    Adaptive: {
      title: "Adaptive",
      icon: ICONS.adaptive,
      recommended: true,
      desc: "Let the system adaptively optimize your battery settings based on your typical usage pattern.",
    },
    PrimAcUse: {
      title: "Always AC",
      icon: ICONS.alwaysAC,
      desc: "For users who primarily operate their system while plugged into an external power source.",
    },
    Express: {
      title: "ExpressCharge™",
      icon: ICONS.express,
      desc: "Recommended for users who need the battery charged over a short period of time.",
    },
    Standard: {
      title: "Standard",
      icon: ICONS.standard,
      desc: "For users who switch between battery power and an external power source.",
    },
    Custom: {
      title: "Custom",
      icon: ICONS.custom,
      desc: "For advanced users that desire greater control over when their battery starts and stops charging.",
    },
  };

  let lastThermalKey = "";
  let lastChargeKey = "";
  let lastReadOnly = false;
  let lastStatus = null;
  let curvePoints = [];
  let liveMaxTemp = null;
  let customDraft = { start: 70, stop: 80, dirty: false };
  let chargeBounds = { minStart: 50, maxStart: 95, minStop: 55, maxStop: 100 };
  let stateSeq = 0;
  let writeInFlight = false;

  // Theme toggle (dark default)
  themeBtn.addEventListener("click", () => {
    const root = document.documentElement;
    const next = root.getAttribute("data-theme") === "light" ? "dark" : "light";
    root.setAttribute("data-theme", next);
  });

  // Tab switching
  for (const btn of tabBtns) {
    btn.addEventListener("click", () => {
      const target = btn.dataset.tab;
      for (const b of tabBtns) {
        const active = b.dataset.tab === target;
        b.classList.toggle("active", active);
        b.setAttribute("aria-selected", String(active));
      }
      for (const [key, panel] of Object.entries(panels)) {
        panel.classList.toggle("active", key === target);
      }
    });
  }

  function setFeedback(msg, kind = "") {
    feedbackEl.textContent = msg || "";
    feedbackEl.className = kind ? `feedback ${kind}` : "feedback";
  }

  function setBusy(busy) {
    document.body.classList.toggle("busy", busy);
    for (const card of document.querySelectorAll(".mode-card")) {
      card.classList.toggle("pending", busy);
      const btn = card.querySelector(".mode-card-btn");
      if (btn) btn.disabled = busy || (card.closest("#thermal-cards") !== null && lastReadOnly);
    }
    resetBtn.disabled = busy || lastReadOnly;
    const applyBtn = document.getElementById("custom-apply-btn");
    if (applyBtn) applyBtn.disabled = busy;
    curveSaveBtn.disabled = busy || lastReadOnly;
  }

  async function runAction(pendingLabel, fn, successLabel) {
    if (writeInFlight) return;
    writeInFlight = true;
    stateSeq++;
    setBusy(true);
    setFeedback(pendingLabel);
    try {
      const res = await fn();
      if (res && res.status) {
        renderStatus(res.status);
      }
      if (typeof successLabel === "function") {
        setFeedback(successLabel(res), "ok");
      } else if (successLabel) {
        setFeedback(successLabel, "ok");
      }
    } catch (err) {
      setFeedback(err.message || "Request failed", "error");
      if (lastStatus) {
        renderStatus(lastStatus);
      }
    } finally {
      writeInFlight = false;
      setBusy(false);
    }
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

  async function api(path, method = "GET", body = null) {
    const opts = {
      method,
      headers: { "X-G15Ctrl-Token": token },
    };
    if (body !== null) {
      opts.headers["Content-Type"] = "application/json";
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

  function buildThermalCards(st) {
    const items = (st.profiles || []).filter((p) => p.ID !== 0xAB && p.ID !== 0x00);
    if (st.has_gameshift || (st.profiles || []).some((p) => p.ID === 0xAB)) {
      items.push({ ID: 0xAB, Name: "G-Mode" });
    }
    const key = items.map((p) => p.ID).join(",");
    if (key === lastThermalKey) return;
    lastThermalKey = key;

    thermalCardsEl.innerHTML = "";
    for (const p of items) {
      const meta = THERMAL_META[p.ID] || {
        icon: ICONS.balanced,
        desc: "Firmware-managed thermal profile.",
      };
      const card = document.createElement("div");
      card.className = p.ID === 0xAB ? "mode-card gmode" : "mode-card";
      card.dataset.id = String(p.ID);

      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "mode-card-btn";

      const icon = document.createElement("span");
      icon.className = "mode-icon";
      icon.innerHTML = meta.icon;

      const body = document.createElement("div");
      body.className = "mode-body";

      const titleRow = document.createElement("div");
      titleRow.className = "mode-title-row";
      const title = document.createElement("span");
      title.className = "mode-title";
      title.textContent = labelForProfile(st, p.ID);
      titleRow.appendChild(title);
      if (p.ID === 0xAB) {
        const hk = document.createElement("span");
        hk.className = "hotkey-tag";
        hk.textContent = "Fn+F9";
        titleRow.appendChild(hk);
      }

      const desc = document.createElement("p");
      desc.className = "mode-desc";
      desc.textContent = meta.desc;

      body.append(titleRow, desc);
      btn.append(icon, body);
      btn.addEventListener("click", () => {
        if (p.ID === 0xAB) {
          runAction(
            "Toggling G-Mode…",
            () => api("/api/gmode", "POST", {}),
            (res) => (res && res.gmode ? "G-Mode enabled" : "G-Mode disabled")
          );
        } else {
          const name = labelForProfile(lastStatus || st, p.ID);
          runAction(
            `Switching to ${name}…`,
            () => api("/api/profile", "POST", { id: p.ID }),
            `Thermal mode set to ${name}`
          );
        }
      });

      card.appendChild(btn);
      thermalCardsEl.appendChild(card);
    }
  }

  function buildChargeCards(ch) {
    const modes = ch.modes || [];
    const key = modes.join(",");
    if (key === lastChargeKey) return;
    lastChargeKey = key;

    chargeCardsEl.innerHTML = "";
    for (const mode of modes) {
      const meta = CHARGE_META[mode] || { title: mode, icon: ICONS.standard, desc: "" };
      const card = document.createElement("div");
      card.className = "mode-card";
      card.dataset.mode = mode;

      if (meta.recommended) {
        const badge = document.createElement("span");
        badge.className = "rec-badge";
        badge.textContent = "RECOMMENDED";
        card.appendChild(badge);
      }

      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "mode-card-btn";

      const icon = document.createElement("span");
      icon.className = "mode-icon";
      icon.innerHTML = meta.icon;

      const body = document.createElement("div");
      body.className = "mode-body";

      const titleRow = document.createElement("div");
      titleRow.className = "mode-title-row";
      const title = document.createElement("span");
      title.className = "mode-title";
      title.textContent = meta.title;
      titleRow.appendChild(title);

      const desc = document.createElement("p");
      desc.className = "mode-desc";
      desc.textContent = meta.desc;

      body.append(titleRow, desc);
      btn.append(icon, body);

      btn.addEventListener("click", () => {
        if (mode === "Custom") {
          const start = customDraft.start;
          const stop = customDraft.stop;
          runAction(
            `Applying Custom (${start}–${stop}%)…`,
            async () => {
              const res = await api("/api/charge", "POST", {
                mode: "Custom",
                custom_start: start,
                custom_stop: stop,
              });
              customDraft.dirty = false;
              return res;
            },
            `Charging mode set to Custom (${start}–${stop}%)`
          );
        } else {
          runAction(
            `Setting charging mode to ${meta.title}…`,
            () => api("/api/charge", "POST", { mode }),
            `Charging mode set to ${meta.title}`
          );
        }
      });

      card.appendChild(btn);

      if (mode === "Custom") {
        const panel = document.createElement("div");
        panel.className = "custom-panel hidden";
        panel.id = "custom-charge-panel";
        panel.innerHTML = `
          <div class="threshold-grid">
            <div class="threshold-field">
              <div class="threshold-label">
                <span>Start charging below</span>
                <span id="custom-start-val">${customDraft.start}%</span>
              </div>
              <input id="custom-start-range" type="range" min="${chargeBounds.minStart}" max="${chargeBounds.maxStart}" step="1" value="${customDraft.start}">
            </div>
            <div class="threshold-field">
              <div class="threshold-label">
                <span>Stop charging at</span>
                <span id="custom-stop-val">${customDraft.stop}%</span>
              </div>
              <input id="custom-stop-range" type="range" min="${chargeBounds.minStop}" max="${chargeBounds.maxStop}" step="1" value="${customDraft.stop}">
            </div>
          </div>
          <div class="custom-actions">
            <span class="custom-hint">Minimum 5% gap between start and stop thresholds.</span>
            <button id="custom-apply-btn" type="button" class="ghost-btn">Apply Thresholds</button>
          </div>
        `;
        card.appendChild(panel);

        const startIn = panel.querySelector("#custom-start-range");
        const stopIn = panel.querySelector("#custom-stop-range");
        const startLbl = panel.querySelector("#custom-start-val");
        const stopLbl = panel.querySelector("#custom-stop-val");
        const applyBtn = panel.querySelector("#custom-apply-btn");

        startIn.addEventListener("input", () => {
          customDraft.dirty = true;
          let s = Number(startIn.value);
          let e = Number(stopIn.value);
          if (e - s < 5) {
            e = Math.min(chargeBounds.maxStop, s + 5);
            s = Math.min(s, e - 5);
            startIn.value = String(s);
            stopIn.value = String(e);
          }
          customDraft.start = s;
          customDraft.stop = e;
          startLbl.textContent = `${s}%`;
          stopLbl.textContent = `${e}%`;
        });

        stopIn.addEventListener("input", () => {
          customDraft.dirty = true;
          let s = Number(startIn.value);
          let e = Number(stopIn.value);
          if (e - s < 5) {
            s = Math.max(chargeBounds.minStart, e - 5);
            e = Math.max(e, s + 5);
            startIn.value = String(s);
            stopIn.value = String(e);
          }
          customDraft.start = s;
          customDraft.stop = e;
          startLbl.textContent = `${s}%`;
          stopLbl.textContent = `${e}%`;
        });

        applyBtn.addEventListener("click", () => {
          const start = customDraft.start;
          const stop = customDraft.stop;
          runAction(
            `Saving Custom (${start}–${stop}%)…`,
            async () => {
              const res = await api("/api/charge", "POST", {
                mode: "Custom",
                custom_start: start,
                custom_stop: stop,
              });
              customDraft.dirty = false;
              return res;
            },
            `Custom thresholds saved (${start}–${stop}%)`
          );
        });
      }

      chargeCardsEl.appendChild(card);
    }
  }

  function renderCurveSVG() {
    const w = 560, h = 200, padL = 38, padR = 16, padT = 16, padB = 28;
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

    for (const t of [20, 40, 60, 80, 100]) {
      const x = sx(t);
      add("line", { x1: x, y1: padT, x2: x, y2: h - padB, stroke: "var(--border)", "stroke-width": 1 });
      add("text", { x, y: h - 9, fill: "var(--muted)", "font-size": 10, "text-anchor": "middle" }, `${t}°`);
    }
    for (const frac of [0, 0.5, 1]) {
      const b = Math.round(maxB * frac);
      const y = sy(b);
      add("line", { x1: padL, y1: y, x2: w - padR, y2: y, stroke: "var(--border)", "stroke-width": 1 });
      add("text", { x: padL - 7, y: y + 3, fill: "var(--muted)", "font-size": 10, "text-anchor": "end" }, String(b));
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
      tLbl.textContent = "°C";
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
      bLbl.textContent = "Boost";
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
      rm.className = "ghost-btn";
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
        failsafeInfoEl.textContent = `Failsafe CPU ≥ ${data.failsafe_cpu_c}°C · GPU ≥ ${data.failsafe_gpu_c}°C`;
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

  curveSaveBtn.addEventListener("click", () => {
    const payload = {
      enabled: curveEnabledEl.checked,
      points: curvePoints.map((p) => ({ temp_c: Number(p.temp_c), boost: Number(p.boost) })),
    };
    runAction(
      "Saving fan curve…",
      () => api("/api/curve", "POST", payload),
      payload.enabled ? "Fan curve saved and enabled" : "Fan curve saved (disabled)"
    );
  });

  resetBtn.addEventListener("click", () => {
    runAction(
      "Resetting to Safe Auto…",
      () => api("/api/reset", "POST", {}),
      "Reset to Safe Auto (Balanced)"
    );
  });

  function renderStatus(st) {
    lastStatus = st;
    const inGMode = st.profile === 0xAB;
    lastReadOnly = Boolean(st.read_only);
    modeBadge.textContent = labelForProfile(st, st.profile);
    modeBadge.className = inGMode ? "pill gmode" : "pill";

    if (st.read_only) {
      readonlyBanner.textContent = st.awcc_process
        ? `AWCC is running (${st.awcc_process}) — read-only mode.`
        : "AWCC is running — read-only mode.";
    }
    readonlyBanner.classList.toggle("hidden", !st.read_only);

    // Telemetry strip
    let maxT = null;
    const sensors = st.sensors || [];
    if (sensors[0] && st.temps && st.temps[sensors[0].ID] !== undefined) {
      const v = st.temps[sensors[0].ID];
      pillCpu.textContent = `CPU ${v}°`;
      maxT = v;
    }
    if (sensors[1] && st.temps && st.temps[sensors[1].ID] !== undefined) {
      const v = st.temps[sensors[1].ID];
      pillGpu.textContent = `GPU ${v}°`;
      if (maxT === null || v > maxT) maxT = v;
    }
    liveMaxTemp = maxT;
    renderCurveSVG();

    const fanVals = (st.fans || []).map((f) => {
      return st.rpms && st.rpms[f.ID] !== undefined ? `${st.rpms[f.ID]}` : "--";
    });
    if (fanVals.length > 0) {
      pillFans.textContent = `${fanVals.join(" / ")} RPM`;
    }

    // Thermal cards
    buildThermalCards(st);
    for (const card of thermalCardsEl.querySelectorAll(".mode-card")) {
      const id = Number(card.dataset.id);
      const isActive = id === 0xAB ? inGMode : !inGMode && st.profile === id;
      card.classList.toggle("active", isActive);
      card.classList.toggle("disabled", lastReadOnly);
      const btn = card.querySelector("button");
      if (btn) btn.disabled = lastReadOnly;
    }
    resetBtn.disabled = lastReadOnly;

    // Charging cards
    const ch = st.charge;
    if (ch && ch.supported) {
      chargeUnsupportedEl.classList.add("hidden");
      chargeBounds = {
        minStart: ch.min_start || 50,
        maxStart: ch.max_start || 95,
        minStop: ch.min_stop || 55,
        maxStop: ch.max_stop || 100,
      };
      if (!customDraft.dirty) {
        if (ch.custom_start > 0) customDraft.start = ch.custom_start;
        if (ch.custom_stop > 0) customDraft.stop = ch.custom_stop;
      }

      if (ch.battery_pct >= 0) {
        const stateTxt = ch.charging ? "Charging" : ch.ac_online ? "Plugged in" : "On battery";
        pillBatt.textContent = `${ch.battery_pct}%`;
        pillBatt.classList.remove("hidden");
        chargeMetaEl.textContent = `${ch.battery_pct}% · ${stateTxt}`;
      } else {
        pillBatt.classList.add("hidden");
        chargeMetaEl.textContent = "";
      }

      buildChargeCards(ch);
      for (const card of chargeCardsEl.querySelectorAll(".mode-card")) {
        const active = card.dataset.mode === ch.mode;
        card.classList.toggle("active", active);
        const btn = card.querySelector(".mode-card-btn");
        if (btn) btn.disabled = false;
      }

      const customPanel = document.getElementById("custom-charge-panel");
      if (customPanel) {
        customPanel.classList.toggle("hidden", ch.mode !== "Custom");
        const startIn = customPanel.querySelector("#custom-start-range");
        const stopIn = customPanel.querySelector("#custom-stop-range");
        const startLbl = customPanel.querySelector("#custom-start-val");
        const stopLbl = customPanel.querySelector("#custom-stop-val");
        if (startIn && !customDraft.dirty) {
          startIn.value = String(customDraft.start);
          stopIn.value = String(customDraft.stop);
          startLbl.textContent = `${customDraft.start}%`;
          stopLbl.textContent = `${customDraft.stop}%`;
        }
      }
    } else {
      chargeUnsupportedEl.classList.remove("hidden");
      chargeCardsEl.innerHTML = "";
      lastChargeKey = "";
      pillBatt.classList.add("hidden");
      chargeMetaEl.textContent = "";
    }

    curveEnabledEl.disabled = lastReadOnly;
    curveAddBtn.disabled = lastReadOnly;
    curveSaveBtn.disabled = lastReadOnly;
  }

  loadCurve();
  poll();
  setInterval(poll, 2000);

  async function poll() {
    if (writeInFlight) return;
    const seq = stateSeq;
    try {
      const st = await api("/api/status");
      if (writeInFlight || seq !== stateSeq) return;
      renderStatus(st);
    } catch (err) {
      if (!writeInFlight && seq === stateSeq) {
        setFeedback(`Status error: ${err.message}`, "error");
      }
    }
  }
})();
