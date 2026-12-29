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
  let lastProfilesKey = "";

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

  function renderStatus(st) {
    const inGMode = st.profile === 0xAB;
    modeBadge.textContent = labelForProfile(st, st.profile);
    modeBadge.className = inGMode ? "badge gmode" : "badge";
    readonlyBanner.classList.toggle("hidden", !st.read_only);

    const temps = (st.sensors || []).map((s) => ({
      label: s.Name || `Sensor ${s.ID}`,
      value: st.temps && st.temps[s.ID] !== undefined ? `${st.temps[s.ID]} °C` : "--",
    }));
    renderMetrics(tempsEl, temps);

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

  async function poll() {
    try {
      const st = await api("/api/status");
      renderStatus(st);
    } catch (err) {
      setFeedback(`Status error: ${err.message}`);
    }
  }

  poll();
  setInterval(poll, 2000);
})();
