(() => {
  "use strict";

  const SVG_NS = "http://www.w3.org/2000/svg";

  function createLucideIcon(paths, extraClass = "") {
    const svg = document.createElementNS(SVG_NS, "svg");
    svg.setAttribute("viewBox", "0 0 24 24");
    svg.setAttribute("aria-hidden", "true");
    svg.setAttribute("class", extraClass ? `icon ${extraClass}` : "icon");
    paths.forEach((d) => {
      if (d.startsWith("circle:")) {
        const [, cx, cy, r] = d.split(":");
        const c = document.createElementNS(SVG_NS, "circle");
        c.setAttribute("cx", cx);
        c.setAttribute("cy", cy);
        c.setAttribute("r", r);
        svg.appendChild(c);
      } else {
        const p = document.createElementNS(SVG_NS, "path");
        p.setAttribute("d", d);
        svg.appendChild(p);
      }
    });
    return svg;
  }

  const ICONS = {
    grip: [
      "circle:9:5:1", "circle:9:12:1", "circle:9:19:1",
      "circle:15:5:1", "circle:15:12:1", "circle:15:19:1"
    ],
    arrowUp: ["m18 15-6-6-6 6"],
    arrowDown: ["m6 9 6 6 6-6"],
    play: ["M6 3 20 12 6 21 6 3Z"],
    pause: ["M6 4h4v16H6z", "M14 4h4v16h-4z"],
    close: ["M18 6 6 18", "m6 6 12 12"],
    checkCircle: ["circle:12:12:10", "m9 12 2 2 4-4"],
    alertCircle: ["circle:12:12:10", "M12 8v4", "M12 16h.01"],
    infoCircle: ["circle:12:12:10", "M12 16v-4", "M12 8h.01"],
    minus: ["M5 12h14"],
    plus: ["M5 12h14", "M12 5v14"],
    image: ["M3 5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2Z", "circle:9:9:2", "m21 15-3.086-3.086a2 2 0 0 0-2.828 0L6 21"],
    type: ["M4 7V4h16v3", "M9 20h6", "M12 4v16"],
    trash: ["M3 6h18", "M19 6v14c0 1-1 2-2 2H7c-1 0-2-1-2-2V6", "M8 6V4c0-1 1-2 2-2h4c1 0 2 1 2 2v2"],
    folderOpen: [
      "m6 14 1.5-2.9A2 2 0 0 1 9.24 10H20a2 2 0 0 1 1.94 2.5l-1.54 6a2 2 0 0 1-1.95 1.5H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h3.9a2 2 0 0 1 1.69.9l.81 1.2a2 2 0 0 0 1.67.9H18a2 2 0 0 1 2 2v2"
    ]
  };

  const state = {
    theme: "system",
    settings: null,
    presets: [],
    sourcePath: "",
    isDir: true,
    files: [],
    activeIndex: -1,
    previewTime: 0,
    previewMode: "frame", // "frame" | "clip"
    previewAbort: null,
    previewTimer: null,
    configSaveTimer: null,
    previewObjectURL: null,
    jobRunning: false,
    dragIndex: -1,
    activeSort: null, // "name" | "date" | "duration" | "size" | null
    sortDir: {},      // { [key]: true (asc) | false (desc) }
    railTab: "look",  // "look" | "layers" | "output"
    selectedLayerId: null,
    queueCollapsed: false,
    lastOutputPath: "",
    detectedEncoder: null,
    systemInfo: null,
    updateInfo: null,
    updating: false
  };

  const els = {
    themeMeta: document.querySelector('meta[name="color-scheme"]'),
    themeBtns: document.querySelectorAll(".theme-btn"),
    pickFolderBtn: document.getElementById("pickFolderBtn"),
    pickFileBtn: document.getElementById("pickFileBtn"),
    sourcePathInput: document.getElementById("sourcePathInput"),
    scanBtn: document.getElementById("scanBtn"),

    toastStack: document.getElementById("toastStack"),

    studioMain: document.querySelector(".studio-main"),
    railBtns: document.querySelectorAll("[data-rail-tab]"),
    tabLook: document.getElementById("tabLook"),
    tabLayers: document.getElementById("tabLayers"),
    tabOutput: document.getElementById("tabOutput"),

    addImageLayerBtn: document.getElementById("addImageLayerBtn"),
    addTextLayerBtn: document.getElementById("addTextLayerBtn"),
    layersList: document.getElementById("layersList"),
    layerEditor: document.getElementById("layerEditor"),
    layerImageFields: document.getElementById("layerImageFields"),
    changeLayerImageBtn: document.getElementById("changeLayerImageBtn"),
    layerImagePathText: document.getElementById("layerImagePathText"),
    layerScaleInput: document.getElementById("layerScaleInput"),
    layerScaleVal: document.getElementById("layerScaleVal"),
    layerTextFields: document.getElementById("layerTextFields"),
    layerTextInput: document.getElementById("layerTextInput"),
    layerFontSelect: document.getElementById("layerFontSelect"),
    layerFontSizeInput: document.getElementById("layerFontSizeInput"),
    layerFontSizeVal: document.getElementById("layerFontSizeVal"),
    layerTextColorInput: document.getElementById("layerTextColorInput"),
    layerBoldInput: document.getElementById("layerBoldInput"),
    layerAlignBtns: document.querySelectorAll(".layer-align-btn"),
    layerBgEnabledInput: document.getElementById("layerBgEnabledInput"),
    layerBgColorInput: document.getElementById("layerBgColorInput"),
    layerBgOpacityRow: document.getElementById("layerBgOpacityRow"),
    layerBgOpacityInput: document.getElementById("layerBgOpacityInput"),
    layerBgOpacityVal: document.getElementById("layerBgOpacityVal"),
    layerXInput: document.getElementById("layerXInput"),
    layerXVal: document.getElementById("layerXVal"),
    layerQxBtns: document.querySelectorAll(".layer-qx-btn"),
    layerYInput: document.getElementById("layerYInput"),
    layerYVal: document.getElementById("layerYVal"),
    layerQyBtns: document.querySelectorAll(".layer-qy-btn"),
    layerOpacityInput: document.getElementById("layerOpacityInput"),
    layerOpacityVal: document.getElementById("layerOpacityVal"),

    previewFileName: document.getElementById("previewFileName"),
    previewMetaText: document.getElementById("previewMetaText"),
    previewSpinner: document.getElementById("previewSpinner"),
    renderFrameBtn: document.getElementById("renderFrameBtn"),
    renderClipBtn: document.getElementById("renderClipBtn"),
    previewImg: document.getElementById("previewImg"),
    previewVideo: document.getElementById("previewVideo"),
    previewEmpty: document.getElementById("previewEmpty"),
    clipPlayPauseBtn: document.getElementById("clipPlayPauseBtn"),
    timeSlider: document.getElementById("timeSlider"),
    timeSliderLabel: document.getElementById("timeSliderLabel"),
    timeLabel: document.getElementById("timeLabel"),

    presetSelect: document.getElementById("presetSelect"),
    resetPresetBtn: document.getElementById("resetPresetBtn"),
    toggleSavePresetBtn: document.getElementById("toggleSavePresetBtn"),
    presetSavePopover: document.getElementById("presetSavePopover"),
    presetNameInput: document.getElementById("presetNameInput"),
    savePresetBtn: document.getElementById("savePresetBtn"),
    cancelSavePresetBtn: document.getElementById("cancelSavePresetBtn"),
    deletePresetBtn: document.getElementById("deletePresetBtn"),

    bgModeBtns: document.querySelectorAll("[data-bg-mode]"),
    colorControls: document.getElementById("colorControls"),
    ambientControls: document.getElementById("ambientControls"),
    bgColorInput: document.getElementById("bgColorInput"),
    bgColorHex: document.getElementById("bgColorHex"),
    swatches: document.querySelectorAll(".swatch"),
    eyedropperBtn: document.getElementById("eyedropperBtn"),

    blurInput: document.getElementById("blurInput"),
    blurVal: document.getElementById("blurVal"),
    brightnessInput: document.getElementById("brightnessInput"),
    brightnessVal: document.getElementById("brightnessVal"),
    saturationInput: document.getElementById("saturationInput"),
    saturationVal: document.getElementById("saturationVal"),

    featherInput: document.getElementById("featherInput"),
    featherVal: document.getElementById("featherVal"),
    positionInput: document.getElementById("positionInput"),
    positionVal: document.getElementById("positionVal"),
    posBtns: document.querySelectorAll(".pos-btn"),

    procModeBtns: document.querySelectorAll("[data-proc-mode]"),
    batchControls: document.getElementById("batchControls"),
    concatControls: document.getElementById("concatControls"),
    fadeBatchInput: document.getElementById("fadeBatchInput"),
    fadeBatchVal: document.getElementById("fadeBatchVal"),
    xfadeInput: document.getElementById("xfadeInput"),
    xfadeVal: document.getElementById("xfadeVal"),
    fadeConcatInput: document.getElementById("fadeConcatInput"),
    fadeConcatVal: document.getElementById("fadeConcatVal"),
    outputNameInput: document.getElementById("outputNameInput"),

    outputDirInput: document.getElementById("outputDirInput"),
    pickOutputDirBtn: document.getElementById("pickOutputDirBtn"),
    clearOutputDirBtn: document.getElementById("clearOutputDirBtn"),
    muteInput: document.getElementById("muteInput"),
    overwriteInput: document.getElementById("overwriteInput"),
    encoderBtns: document.querySelectorAll("[data-encoder-mode]"),
    encoderBadge: document.getElementById("encoderBadge"),

    singleFileBar: document.getElementById("singleFileBar"),
    singleFileName: document.getElementById("singleFileName"),
    singleFileMeta: document.getElementById("singleFileMeta"),
    singleFileSizes: document.getElementById("singleFileSizes"),
    singleFileStatus: document.getElementById("singleFileStatus"),
    singleFileDest: document.getElementById("singleFileDest"),

    queuePanel: document.getElementById("queuePanel"),
    queueTitle: document.getElementById("queueTitle"),
    selectionActions: document.getElementById("selectionActions"),
    sortActions: document.getElementById("sortActions"),
    selectAllBtn: document.getElementById("selectAllBtn"),
    selectNoneBtn: document.getElementById("selectNoneBtn"),
    invertSelectionBtn: document.getElementById("invertSelectionBtn"),
    sortBtns: document.querySelectorAll(".sort-btn"),
    shuffleBtn: document.getElementById("shuffleBtn"),
    toggleQueueBtn: document.getElementById("toggleQueueBtn"),
    tableWrapper: document.getElementById("tableWrapper"),
    filesTbody: document.getElementById("filesTbody"),

    selectionSummary: document.getElementById("selectionSummary"),
    jobProgressText: document.getElementById("jobProgressText"),
    overallProgress: document.getElementById("overallProgress"),
    startJobBtn: document.getElementById("startJobBtn"),
    startJobLabel: document.getElementById("startJobLabel"),
    revealOutputBtn: document.getElementById("revealOutputBtn"),
    cancelJobBtn: document.getElementById("cancelJobBtn"),

    updateBadgeBtn: document.getElementById("updateBadgeBtn"),
    updateBadgeText: document.getElementById("updateBadgeText"),
    updateModal: document.getElementById("updateModal"),
    closeUpdateModalBtn: document.getElementById("closeUpdateModalBtn"),
    updateCurVer: document.getElementById("updateCurVer"),
    updateLatestVer: document.getElementById("updateLatestVer"),
    updateStatusMsg: document.getElementById("updateStatusMsg"),
    updateProgressWrap: document.getElementById("updateProgressWrap"),
    updateProgress: document.getElementById("updateProgress"),
    updateProgressLabel: document.getElementById("updateProgressLabel"),
    checkUpdateBtn: document.getElementById("checkUpdateBtn"),
    openReleaseLink: document.getElementById("openReleaseLink"),
    applyUpdateBtn: document.getElementById("applyUpdateBtn"),

    ffmpegModal: document.getElementById("ffmpegModal"),
    ffmpegStatusMsg: document.getElementById("ffmpegStatusMsg"),
    ffmpegProgressWrap: document.getElementById("ffmpegProgressWrap"),
    ffmpegProgress: document.getElementById("ffmpegProgress"),
    ffmpegProgressLabel: document.getElementById("ffmpegProgressLabel"),
    downloadFfmpegBtn: document.getElementById("downloadFfmpegBtn")
  };

  async function api(url, opts = {}) {
    const res = await fetch(url, {
      headers: { "Content-Type": "application/json", ...(opts.headers || {}) },
      ...opts
    });
    if (!res.ok) {
      let msg = res.statusText;
      try {
        const data = await res.json();
        if (data && data.error) msg = data.error;
      } catch (_) {}
      throw new Error(msg || `HTTP ${res.status}`);
    }
    return res.json();
  }

  function showBanner(msg, kind = "info", action = null) {
    if (!msg) return;
    const toast = document.createElement("div");
    toast.className = `toast ${kind}`;

    const body = document.createElement("div");
    body.className = "toast-body";
    const statusIcon = kind === "success" ? ICONS.checkCircle : kind === "error" ? ICONS.alertCircle : ICONS.infoCircle;
    body.appendChild(createLucideIcon(statusIcon, "toast-icon"));

    const text = document.createElement("span");
    text.textContent = msg;
    body.appendChild(text);
    toast.appendChild(body);

    const actions = document.createElement("div");
    actions.className = "toast-actions";

    if (action && action.label && action.onClick) {
      const actBtn = document.createElement("button");
      actBtn.type = "button";
      actBtn.className = "btn btn-xs btn-secondary";
      if (action.icon) {
        actBtn.appendChild(createLucideIcon(action.icon, "icon-xs"));
      }
      const sp = document.createElement("span");
      sp.textContent = action.label;
      actBtn.appendChild(sp);
      actBtn.addEventListener("click", () => {
        action.onClick();
      });
      actions.appendChild(actBtn);
    }

    const closeBtn = document.createElement("button");
    closeBtn.type = "button";
    closeBtn.className = "btn-icon btn-icon-xs";
    closeBtn.setAttribute("aria-label", "Закрыть");
    closeBtn.appendChild(createLucideIcon(ICONS.close, "icon-xs"));
    const removeToast = () => toast.remove();
    closeBtn.addEventListener("click", removeToast);
    actions.appendChild(closeBtn);

    toast.appendChild(actions);
    els.toastStack.appendChild(toast);

    const ttl = kind === "error" ? 7000 : action ? 9000 : 3800;
    setTimeout(removeToast, ttl);
  }

  async function revealPath(targetPath) {
    if (!targetPath) return;
    try {
      await api("/api/reveal", {
        method: "POST",
        body: JSON.stringify({ path: targetPath })
      });
    } catch (err) {
      showBanner(err.message, "error");
    }
  }

  function initRangeSteppers() {
    document.querySelectorAll('.tool-scroll input[type="range"]').forEach((input) => {
      if (input.parentElement && input.parentElement.classList.contains("range-stepper")) return;
      const wrap = document.createElement("div");
      wrap.className = "range-stepper";
      input.parentNode.insertBefore(wrap, input);

      const stepBy = (dir) => {
        if (input.disabled) return;
        const step = Number(input.step) || 1;
        const min = input.min !== "" ? Number(input.min) : -Infinity;
        const max = input.max !== "" ? Number(input.max) : Infinity;
        const cur = Number(input.value) || 0;
        const decimals = (String(input.step).split(".")[1] || "").length;
        const next = Math.max(min, Math.min(max, Number((cur + dir * step).toFixed(decimals))));
        if (next === cur) return;
        input.value = String(next);
        input.dispatchEvent(new Event("input", { bubbles: true }));
      };

      const makeBtn = (dir, icon, label) => {
        const btn = document.createElement("button");
        btn.type = "button";
        btn.className = "range-step-btn";
        btn.setAttribute("aria-label", label);
        btn.title = label;
        btn.appendChild(createLucideIcon(icon));

        let holdTimer = null;
        let repeatTimer = null;
        const stopHold = () => {
          clearTimeout(holdTimer);
          clearInterval(repeatTimer);
          holdTimer = null;
          repeatTimer = null;
        };

        btn.addEventListener("pointerdown", (e) => {
          if (e.button !== 0) return;
          e.preventDefault();
          stepBy(dir);
          holdTimer = setTimeout(() => {
            repeatTimer = setInterval(() => stepBy(dir), 75);
          }, 380);
        });
        btn.addEventListener("pointerup", stopHold);
        btn.addEventListener("pointerleave", stopHold);
        btn.addEventListener("pointercancel", stopHold);
        btn.addEventListener("keydown", (e) => {
          if (e.key === "Enter" || e.key === " ") {
            e.preventDefault();
            stepBy(dir);
          }
        });
        return btn;
      };

      wrap.appendChild(makeBtn(-1, ICONS.minus, "Уменьшить"));
      wrap.appendChild(input);
      wrap.appendChild(makeBtn(1, ICONS.plus, "Увеличить"));
    });
  }

  function updateAllRangeFills() {
    document.querySelectorAll('input[type="range"]').forEach(updateRangeFill);
  }

  function updateRangeFill(input) {
    const min = Number(input.min || 0);
    const max = Number(input.max || 100);
    const val = Number(input.value || 0);
    const span = max - min || 1;
    const pct = Math.max(0, Math.min(100, ((val - min) / span) * 100));
    if (min < 0 && max > 0) {
      const zeroPct = ((0 - min) / span) * 100;
      input.style.setProperty("--fill-start", `${Math.min(zeroPct, pct)}%`);
      input.style.setProperty("--fill-end", `${Math.max(zeroPct, pct)}%`);
    } else {
      input.style.setProperty("--fill-start", "0%");
      input.style.setProperty("--fill-end", `${pct}%`);
    }
  }

  function initSegmentedIndicators() {
    document.querySelectorAll(".segmented").forEach((group) => {
      if (group.querySelector(".seg-indicator")) return;
      const ind = document.createElement("span");
      ind.className = "seg-indicator";
      ind.setAttribute("aria-hidden", "true");
      group.prepend(ind);
      group.classList.add("has-indicator");
    });
    updateSegmentedIndicators();
  }

  function updateSegmentedIndicators() {
    document.querySelectorAll(".segmented.has-indicator").forEach((group) => {
      const ind = group.querySelector(".seg-indicator");
      const active = group.querySelector(".seg-btn.active");
      if (!ind) return;
      if (!active || active.disabled || group.offsetParent === null) {
        ind.style.opacity = "0";
        return;
      }
      ind.style.opacity = "1";
      ind.style.width = `${active.offsetWidth}px`;
      ind.style.transform = `translateX(${active.offsetLeft}px)`;
    });
  }

  function applyTheme(theme, persist = false) {
    if (persist) {
      document.documentElement.classList.add("theme-anim");
      setTimeout(() => document.documentElement.classList.remove("theme-anim"), 280);
    }
    state.theme = theme || "system";
    const metaVal = state.theme === "light" || state.theme === "dark" ? state.theme : "light dark";
    els.themeMeta.content = metaVal;
    try {
      if (state.theme === "light" || state.theme === "dark") {
        localStorage.setItem("arena-theme", state.theme);
      } else {
        localStorage.removeItem("arena-theme");
      }
    } catch (_) {}
    els.themeBtns.forEach((btn) => {
      btn.classList.toggle("active", btn.dataset.themeOpt === state.theme);
    });
    requestAnimationFrame(updateSegmentedIndicators);
    if (persist) scheduleConfigSave();
  }

  function switchRailTab(tab) {
    state.railTab = tab;
    els.railBtns.forEach((btn) => {
      const active = btn.dataset.railTab === tab;
      btn.classList.toggle("active", active);
      btn.setAttribute("aria-selected", String(active));
    });
    els.tabLook.hidden = tab !== "look";
    els.tabLayers.hidden = tab !== "layers";
    els.tabOutput.hidden = tab !== "output";
    requestAnimationFrame(updateSegmentedIndicators);
  }

  function syncPreviewModeUI() {
    const isFrame = state.previewMode === "frame";
    els.renderFrameBtn.classList.toggle("active", isFrame);
    els.renderClipBtn.classList.toggle("active", !isFrame);
    els.timeSliderLabel.textContent = isFrame ? "Момент кадра" : "Старт превью";
    els.clipPlayPauseBtn.hidden = isFrame || state.activeIndex < 0;
    syncClipPlayPauseIcon();
    requestAnimationFrame(updateSegmentedIndicators);
  }

  function syncClipPlayPauseIcon() {
    const paused = els.previewVideo.paused;
    els.clipPlayPauseBtn.innerHTML = "";
    els.clipPlayPauseBtn.appendChild(createLucideIcon(paused ? ICONS.play : ICONS.pause, "icon-xs"));
    els.clipPlayPauseBtn.title = paused ? "Воспроизвести" : "Пауза";
  }

  function renderPresetsSelect() {
    const sel = els.presetSelect;
    const prev = sel.value;
    sel.innerHTML = "";
    const placeholder = document.createElement("option");
    placeholder.value = "";
    placeholder.textContent = "Пресет…";
    sel.appendChild(placeholder);

    state.presets.forEach((p) => {
      const opt = document.createElement("option");
      opt.value = p.name;
      opt.textContent = p.builtin ? p.name : `${p.name} ★`;
      sel.appendChild(opt);
    });

    if (state.presets.some((p) => p.name === prev)) {
      sel.value = prev;
    }
    updateDeletePresetBtn();
  }

  function settingsMatchPreset(s, p) {
    if (!s || !p || !p.settings) return false;
    const ps = p.settings;
    return (
      s.bgMode === ps.bgMode &&
      String(s.bgColor).toLowerCase() === String(ps.bgColor).toLowerCase() &&
      Number(s.featherPx) === Number(ps.featherPx) &&
      Number(s.blur) === Number(ps.blur) &&
      Number(s.brightness) === Number(ps.brightness) &&
      Number(s.saturation) === Number(ps.saturation) &&
      Number(s.position) === Number(ps.position) &&
      s.mode === ps.mode &&
      Number(s.fadeSec) === Number(ps.fadeSec) &&
      Number(s.xfadeSec) === Number(ps.xfadeSec) &&
      Boolean(s.mute) === Boolean(ps.mute) &&
      normalizeLayersForCompare(s.layers) === normalizeLayersForCompare(ps.layers)
    );
  }

  function normalizeLayersForCompare(layers) {
    if (!Array.isArray(layers) || layers.length === 0) return "[]";
    return JSON.stringify(layers.map((l) => ({ ...l, textPng: undefined })));
  }

  function getSelectedLayer() {
    if (!state.settings || !Array.isArray(state.settings.layers)) return null;
    return state.settings.layers.find((l) => l.id === state.selectedLayerId) || null;
  }

  function resolveCanvasFontFamily(family) {
    switch (family) {
      case "Montserrat":
        return '"Montserrat", sans-serif';
      case "Oswald":
        return '"Oswald", sans-serif';
      case "Russo One":
        return '"Russo One", sans-serif';
      case "Rubik":
        return '"Rubik", sans-serif';
      case "Impact":
        return 'Impact, "Arial Black", sans-serif';
      case "Arial":
        return 'Arial, "Helvetica Neue", sans-serif';
      case "Georgia":
        return 'Georgia, "Times New Roman", serif';
      default:
        return '-apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif';
    }
  }

  function preloadBundledFonts() {
    if (!document.fonts || typeof document.fonts.load !== "function") return;
    [
      '500 48px "Montserrat"',
      '700 48px "Montserrat"',
      '500 48px "Oswald"',
      '700 48px "Oswald"',
      '400 48px "Russo One"',
      '500 48px "Rubik"',
      '700 48px "Rubik"'
    ].forEach((spec) => {
      document.fonts.load(spec, "АБВГДЕЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯабвгдеёжзийклмнопрстуфхцчшщъыьэюя0123456789").catch(() => {});
    });
  }

  function renderTextLayerPNG(layer) {
    const text = (layer.text || "").trimEnd();
    if (!text) return "";
    const lines = text.split(/\r?\n/);
    const fontSize = Math.max(20, Math.min(180, Number(layer.fontSize) || 56));
    const lineHeight = Math.round(fontSize * 1.25);
    const weight = layer.bold ? "700" : "500";
    const family = resolveCanvasFontFamily(layer.fontFamily || "Montserrat");
    const font = `${weight} ${fontSize}px ${family}`;

    const measureCanvas = document.createElement("canvas");
    const mctx = measureCanvas.getContext("2d");
    mctx.font = font;
    let maxW = 0;
    for (const line of lines) {
      const w = mctx.measureText(line || " ").width;
      if (w > maxW) maxW = w;
    }

    const padX = layer.bgEnabled ? Math.round(fontSize * 0.48) : 14;
    const padY = layer.bgEnabled ? Math.round(fontSize * 0.34) : 12;
    const width = Math.max(4, Math.ceil(maxW + padX * 2));
    const height = Math.max(4, Math.ceil(lines.length * lineHeight + padY * 2));

    const canvas = document.createElement("canvas");
    canvas.width = width;
    canvas.height = height;
    const ctx = canvas.getContext("2d");

    if (layer.bgEnabled && (Number(layer.bgOpacity) || 0) > 0) {
      const rad = Math.min(24, Math.round(fontSize * 0.28));
      ctx.save();
      ctx.globalAlpha = Math.max(0, Math.min(1, (Number(layer.bgOpacity) || 0) / 100));
      ctx.fillStyle = layer.bgColor || "#000000";
      ctx.beginPath();
      if (typeof ctx.roundRect === "function") {
        ctx.roundRect(0, 0, width, height, rad);
      } else {
        ctx.rect(0, 0, width, height);
      }
      ctx.fill();
      ctx.restore();
    }

    ctx.font = font;
    ctx.fillStyle = layer.textColor || "#ffffff";
    ctx.textBaseline = "middle";
    const align = layer.align === "left" || layer.align === "right" ? layer.align : "center";
    ctx.textAlign = align;

    if (!layer.bgEnabled || (Number(layer.bgOpacity) || 0) < 25) {
      ctx.shadowColor = "rgba(0, 0, 0, 0.72)";
      ctx.shadowBlur = Math.max(4, Math.round(fontSize * 0.16));
      ctx.shadowOffsetY = 2;
    }

    const xPos = align === "left" ? padX : align === "right" ? width - padX : width / 2;
    lines.forEach((line, idx) => {
      const yPos = padY + idx * lineHeight + lineHeight / 2;
      ctx.fillText(line, xPos, yPos);
    });

    return canvas.toDataURL("image/png");
  }

  function settingsForRender() {
    if (!state.settings) return null;
    const layers = Array.isArray(state.settings.layers) ? state.settings.layers : [];
    return {
      ...state.settings,
      layers: layers.map((l) => {
        if (l.type === "text" && l.enabled && (l.text || "").trim()) {
          return { ...l, textPng: renderTextLayerPNG(l) };
        }
        return { ...l, textPng: "" };
      })
    };
  }

  function renderLayersUI() {
    if (!state.settings) return;
    if (!Array.isArray(state.settings.layers)) state.settings.layers = [];
    const layers = state.settings.layers;

    if (state.selectedLayerId && !layers.some((l) => l.id === state.selectedLayerId)) {
      state.selectedLayerId = layers.length > 0 ? layers[0].id : null;
    }

    els.layersList.innerHTML = "";
    if (layers.length === 0) {
      const empty = document.createElement("div");
      empty.className = "layers-empty";
      empty.textContent = "Добавьте логотип, QR-код или текст — слои автоматически подстроятся под пропорции стены и сохранятся в пресетах.";
      els.layersList.appendChild(empty);
    } else {
      layers.forEach((layer, idx) => {
        const item = document.createElement("div");
        item.className = "layer-item";
        if (layer.id === state.selectedLayerId) item.classList.add("active");
        if (!layer.enabled) item.classList.add("disabled-layer");
        item.addEventListener("click", () => {
          state.selectedLayerId = layer.id;
          renderLayersUI();
        });

        const chk = document.createElement("input");
        chk.type = "checkbox";
        chk.checked = Boolean(layer.enabled);
        chk.title = "Включить или скрыть слой";
        chk.addEventListener("click", (e) => e.stopPropagation());
        chk.addEventListener("change", () => {
          layer.enabled = chk.checked;
          onSettingsChanged(true);
        });
        item.appendChild(chk);

        item.appendChild(createLucideIcon(layer.type === "image" ? ICONS.image : ICONS.type, "icon-xs"));

        const name = document.createElement("span");
        name.className = "layer-item-name";
        name.textContent = layer.name || (layer.type === "image" ? "Изображение" : "Текст");
        item.appendChild(name);

        const actions = document.createElement("div");
        actions.className = "layer-item-actions";
        actions.addEventListener("click", (e) => e.stopPropagation());

        if (layers.length > 1) {
          const upBtn = document.createElement("button");
          upBtn.type = "button";
          upBtn.className = "btn-icon btn-icon-xs";
          upBtn.title = "Поднять слой";
          upBtn.disabled = idx === 0;
          upBtn.appendChild(createLucideIcon(ICONS.arrowUp, "icon-xs"));
          upBtn.addEventListener("click", () => {
            [layers[idx - 1], layers[idx]] = [layers[idx], layers[idx - 1]];
            onSettingsChanged(true);
          });
          actions.appendChild(upBtn);

          const downBtn = document.createElement("button");
          downBtn.type = "button";
          downBtn.className = "btn-icon btn-icon-xs";
          downBtn.title = "Опустить слой";
          downBtn.disabled = idx === layers.length - 1;
          downBtn.appendChild(createLucideIcon(ICONS.arrowDown, "icon-xs"));
          downBtn.addEventListener("click", () => {
            [layers[idx + 1], layers[idx]] = [layers[idx], layers[idx + 1]];
            onSettingsChanged(true);
          });
          actions.appendChild(downBtn);
        }

        const delBtn = document.createElement("button");
        delBtn.type = "button";
        delBtn.className = "btn-icon btn-icon-xs btn-icon-danger";
        delBtn.title = "Удалить слой";
        delBtn.appendChild(createLucideIcon(ICONS.trash, "icon-xs"));
        delBtn.addEventListener("click", () => {
          layers.splice(idx, 1);
          if (state.selectedLayerId === layer.id) {
            state.selectedLayerId = layers.length > 0 ? layers[Math.max(0, idx - 1)].id : null;
          }
          onSettingsChanged(true);
        });
        actions.appendChild(delBtn);

        item.appendChild(actions);
        els.layersList.appendChild(item);
      });
    }

    const sel = getSelectedLayer();
    els.layerEditor.hidden = !sel;
    if (!sel) return;

    const isImg = sel.type === "image";
    els.layerImageFields.hidden = !isImg;
    els.layerTextFields.hidden = isImg;

    if (isImg) {
      els.layerImagePathText.textContent = sel.imagePath || "Файл не выбран";
      els.layerImagePathText.title = sel.imagePath || "";
      els.layerScaleInput.value = sel.scale ?? 35;
      els.layerScaleVal.textContent = `${sel.scale ?? 35}%`;
    } else {
      if (els.layerTextInput.value !== (sel.text || "")) {
        els.layerTextInput.value = sel.text || "";
      }
      els.layerFontSelect.value = sel.fontFamily || "Montserrat";
      els.layerFontSizeInput.value = sel.fontSize ?? 56;
      els.layerFontSizeVal.textContent = `${sel.fontSize ?? 56} px`;
      els.layerTextColorInput.value = sel.textColor || "#ffffff";
      els.layerBoldInput.checked = Boolean(sel.bold);
      els.layerAlignBtns.forEach((b) => b.classList.toggle("active", b.dataset.align === (sel.align || "center")));
      els.layerBgEnabledInput.checked = Boolean(sel.bgEnabled);
      els.layerBgColorInput.value = sel.bgColor || "#000000";
      els.layerBgOpacityRow.hidden = !sel.bgEnabled;
      els.layerBgOpacityInput.value = sel.bgOpacity ?? 65;
      els.layerBgOpacityVal.textContent = `${sel.bgOpacity ?? 65}%`;
    }

    els.layerXInput.value = sel.x ?? 96;
    els.layerXVal.textContent = `${sel.x ?? 96}%`;
    els.layerYInput.value = sel.y ?? 50;
    els.layerYVal.textContent = `${sel.y ?? 50}%`;
    els.layerOpacityInput.value = sel.opacity ?? 100;
    els.layerOpacityVal.textContent = `${sel.opacity ?? 100}%`;

    updateAllRangeFills();
    requestAnimationFrame(updateSegmentedIndicators);
  }

  function updatePresetButtons() {
    const name = els.presetSelect.value;
    const found = state.presets.find((p) => p.name === name);
    els.deletePresetBtn.disabled = !found || found.builtin;
    els.resetPresetBtn.hidden = !found || settingsMatchPreset(state.settings, found);
  }

  function updateDeletePresetBtn() {
    updatePresetButtons();
  }

  function syncUIFromSettings() {
    const s = state.settings;
    if (!s) return;

    els.bgModeBtns.forEach((b) => b.classList.toggle("active", b.dataset.bgMode === s.bgMode));
    els.colorControls.hidden = s.bgMode !== "color";
    els.ambientControls.hidden = s.bgMode !== "ambient";

    els.bgColorInput.value = s.bgColor;
    els.bgColorHex.textContent = s.bgColor.toUpperCase();
    els.swatches.forEach((sw) => sw.classList.toggle("active", sw.dataset.color.toLowerCase() === s.bgColor.toLowerCase()));

    els.blurInput.value = s.blur;
    els.blurVal.textContent = String(s.blur);
    els.brightnessInput.value = s.brightness;
    els.brightnessVal.textContent = `${s.brightness}%`;
    els.saturationInput.value = s.saturation;
    els.saturationVal.textContent = `${s.saturation}%`;

    els.featherInput.value = s.featherPx;
    els.featherVal.textContent = `${s.featherPx} px`;

    els.positionInput.value = s.position;
    els.positionVal.textContent = `${s.position}%`;
    els.posBtns.forEach((b) => b.classList.toggle("active", Number(b.dataset.pos) === Number(s.position)));

    els.procModeBtns.forEach((b) => b.classList.toggle("active", b.dataset.procMode === s.mode));
    els.batchControls.hidden = s.mode !== "batch";
    els.concatControls.hidden = s.mode !== "concat";

    els.fadeBatchInput.value = s.fadeSec;
    els.fadeBatchVal.textContent = `${Number(s.fadeSec).toFixed(1)} с`;
    els.fadeConcatInput.value = s.fadeSec;
    els.fadeConcatVal.textContent = `${Number(s.fadeSec).toFixed(1)} с`;
    els.xfadeInput.value = s.xfadeSec;
    els.xfadeVal.textContent = `${Number(s.xfadeSec).toFixed(1)} с`;
    els.outputNameInput.value = s.outputName;
    els.outputDirInput.value = s.outputDir;

    els.muteInput.checked = Boolean(s.mute);
    els.overwriteInput.checked = Boolean(s.overwrite);
    const encPref = s.encoder === "cpu" ? "cpu" : "auto";
    els.encoderBtns.forEach((b) => b.classList.toggle("active", b.dataset.encoderMode === encPref));
    updateEncoderBadge();

    els.startJobLabel.textContent = s.mode === "concat" ? "Склеить в один файл" : "Конвертировать";
    renderLayersUI();
    updatePresetButtons();
    updateSingleFileBar();
    updateAllRangeFills();
    requestAnimationFrame(updateSegmentedIndicators);
  }

  function scheduleConfigSave() {
    clearTimeout(state.configSaveTimer);
    state.configSaveTimer = setTimeout(async () => {
      if (!state.settings) return;
      try {
        await api("/api/config", {
          method: "PUT",
          body: JSON.stringify({ theme: state.theme, settings: state.settings })
        });
      } catch (_) {}
    }, 350);
  }

  function onSettingsChanged(rerenderPreview = true) {
    syncUIFromSettings();
    scheduleConfigSave();
    if (rerenderPreview && state.activeIndex >= 0) {
      schedulePreview();
    }
  }

  function schedulePreview() {
    clearTimeout(state.previewTimer);
    state.previewTimer = setTimeout(() => {
      if (state.previewMode === "clip") {
        requestPreviewClip();
      } else {
        requestPreviewFrame();
      }
    }, 300);
  }

  async function requestPreviewFrame() {
    const file = state.files[state.activeIndex];
    if (!file || !state.settings) return;

    if (state.previewAbort) {
      state.previewAbort.abort();
    }
    const ctrl = new AbortController();
    state.previewAbort = ctrl;
    state.previewMode = "frame";
    syncPreviewModeUI();
    els.previewSpinner.hidden = false;

    try {
      const res = await fetch("/api/preview/frame", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        signal: ctrl.signal,
        body: JSON.stringify({
          path: file.path,
          time: state.previewTime,
          settings: settingsForRender()
        })
      });
      if (!res.ok) {
        if (res.status === 499) return;
        const data = await res.json().catch(() => ({}));
        throw new Error(data.error || `Ошибка превью (${res.status})`);
      }
      const blob = await res.blob();
      if (state.previewObjectURL) {
        URL.revokeObjectURL(state.previewObjectURL);
      }
      state.previewObjectURL = URL.createObjectURL(blob);
      els.previewVideo.pause();
      els.previewVideo.hidden = true;
      els.previewVideo.removeAttribute("src");
      els.previewImg.src = state.previewObjectURL;
      els.previewImg.hidden = false;
      els.previewEmpty.hidden = true;
    } catch (err) {
      if (err.name !== "AbortError") {
        showBanner(err.message, "error");
      }
    } finally {
      if (state.previewAbort === ctrl) {
        els.previewSpinner.hidden = true;
      }
    }
  }

  async function requestPreviewClip() {
    const file = state.files[state.activeIndex];
    if (!file || !state.settings) return;

    if (state.previewAbort) {
      state.previewAbort.abort();
    }
    const ctrl = new AbortController();
    state.previewAbort = ctrl;
    state.previewMode = "clip";
    syncPreviewModeUI();
    els.previewSpinner.hidden = false;

    try {
      const res = await fetch("/api/preview/clip", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        signal: ctrl.signal,
        body: JSON.stringify({
          path: file.path,
          time: state.previewTime,
          settings: settingsForRender()
        })
      });
      if (!res.ok) {
        if (res.status === 499) return;
        const data = await res.json().catch(() => ({}));
        throw new Error(data.error || `Ошибка видео-превью (${res.status})`);
      }
      const data = await res.json();
      els.previewImg.hidden = true;
      els.previewEmpty.hidden = true;
      els.previewVideo.src = data.url;
      els.previewVideo.hidden = false;
      els.previewVideo.play().catch(() => {});
    } catch (err) {
      if (err.name !== "AbortError") {
        showBanner(err.message, "error");
      }
    } finally {
      if (state.previewAbort === ctrl) {
        els.previewSpinner.hidden = true;
      }
    }
  }

  function updateTimeDisplay(file) {
    const cur = formatTime(state.previewTime);
    const total = file ? formatTime(file.duration) : "00:00.0";
    els.timeLabel.textContent = `${cur} / ${total}`;
  }

  function selectActiveFile(index) {
    if (index < 0 || index >= state.files.length) {
      state.activeIndex = -1;
      els.previewFileName.textContent = "Выберите файл или папку";
      els.previewMetaText.textContent = "";
      els.timeSlider.disabled = true;
      els.renderFrameBtn.disabled = true;
      els.renderClipBtn.disabled = true;
      els.previewImg.hidden = true;
      els.previewVideo.hidden = true;
      els.previewEmpty.hidden = false;
      els.timeLabel.textContent = "00:00.0";
      renderFilesView();
      return;
    }

    state.activeIndex = index;
    const f = state.files[index];
    const maxT = Math.max(0.1, Number((f.duration - 0.1).toFixed(1)));
    els.timeSlider.max = String(maxT);
    state.previewTime = Math.min(state.previewTime, maxT);
    if (state.previewTime === 0 && f.duration > 2) {
      state.previewTime = Number(Math.min(2.0, f.duration * 0.25).toFixed(1));
    }
    els.timeSlider.value = String(state.previewTime);
    updateRangeFill(els.timeSlider);
    updateTimeDisplay(f);
    els.timeSlider.disabled = false;
    els.renderFrameBtn.disabled = false;
    els.renderClipBtn.disabled = false;
    els.previewFileName.textContent = f.name;
    els.previewMetaText.textContent = `${f.width}×${f.height} · ${Math.round(f.fps)} fps`;

    renderFilesView();
    requestAnimationFrame(updateSegmentedIndicators);
    if (state.previewMode === "clip") {
      requestPreviewClip();
    } else {
      requestPreviewFrame();
    }
  }

  function updateSortButtonsUI() {
    const labels = { name: "А–Я", date: "Дата", duration: "Длит.", size: "Размер" };
    els.sortBtns.forEach((btn) => {
      const key = btn.dataset.sort;
      const isActive = state.activeSort === key;
      btn.classList.toggle("active", isActive);
      btn.setAttribute("aria-pressed", String(isActive));
      btn.textContent = isActive ? `${labels[key]} ${state.sortDir[key] ? "↑" : "↓"}` : labels[key];
    });
    const isShuffled = state.activeSort === "shuffle";
    els.shuffleBtn.classList.toggle("active", isShuffled);
    els.shuffleBtn.setAttribute("aria-pressed", String(isShuffled));
  }

  function updateSingleFileBar() {
    const isSingle = state.files.length === 1;
    els.studioMain.classList.toggle("mode-single", isSingle);
    els.singleFileBar.hidden = !isSingle;
    els.queuePanel.hidden = isSingle;

    if (!isSingle) return;
    const f = state.files[0];
    els.singleFileName.textContent = f.name;
    const audioTag = f.hasAudio ? "звук" : "без звука";
    els.singleFileMeta.textContent = `${f.width}×${f.height} · ${Math.round(f.fps)} fps · ${formatTime(f.duration)} · ${audioTag}`;
    const est = formatBytes(f.estimatedBytes);
    els.singleFileSizes.textContent = f.actualBytes > 0
      ? `${formatBytes(f.sizeBytes)} → ${formatBytes(f.actualBytes)}`
      : `${formatBytes(f.sizeBytes)} → ~${est}`;
    els.singleFileStatus.innerHTML = "";
    els.singleFileStatus.appendChild(renderStatusBadge(f));

    if (state.settings && state.settings.outputDir) {
      els.singleFileDest.textContent = `→ ${state.settings.outputDir}`;
    } else if (state.isDir) {
      els.singleFileDest.textContent = "→ output/";
    } else {
      const base = f.name.replace(/\.[^.]+$/, "");
      els.singleFileDest.textContent = `→ ${base}_arena.mp4`;
    }
  }

  function renderFilesView() {
    updateSingleFileBar();
    updateSortButtonsUI();

    const hasMany = state.files.length > 1;
    els.selectionActions.hidden = !hasMany;
    els.sortActions.hidden = !hasMany;
    els.queueTitle.textContent = state.files.length > 0 ? `Очередь (${state.files.length})` : "Файлы";

    const tbody = els.filesTbody;
    tbody.innerHTML = "";

    if (state.files.length === 0) {
      const tr = document.createElement("tr");
      tr.className = "empty-row";
      const td = document.createElement("td");
      td.colSpan = 8;
      td.textContent = "Нажмите «Файл» или «Папка» сверху, чтобы загрузить видео.";
      tr.appendChild(td);
      tbody.appendChild(tr);
      updateSelectionSummary();
      return;
    }

    if (state.files.length === 1) {
      updateSelectionSummary();
      return;
    }

    state.files.forEach((f, idx) => {
      const tr = document.createElement("tr");
      tr.draggable = !state.jobRunning;
      tr.dataset.index = String(idx);
      if (idx === state.activeIndex) {
        tr.classList.add("active-row");
      }

      tr.addEventListener("click", (e) => {
        if (e.target.closest("input, button")) return;
        selectActiveFile(idx);
      });

      tr.addEventListener("dragstart", (e) => {
        if (state.jobRunning) return;
        state.dragIndex = idx;
        tr.classList.add("dragging");
        e.dataTransfer.effectAllowed = "move";
      });
      tr.addEventListener("dragend", () => {
        tr.classList.remove("dragging");
        state.dragIndex = -1;
        tbody.querySelectorAll(".drag-over").forEach((n) => n.classList.remove("drag-over"));
      });
      tr.addEventListener("dragover", (e) => {
        if (state.dragIndex < 0 || state.dragIndex === idx) return;
        e.preventDefault();
        tr.classList.add("drag-over");
      });
      tr.addEventListener("dragleave", () => tr.classList.remove("drag-over"));
      tr.addEventListener("drop", (e) => {
        e.preventDefault();
        tr.classList.remove("drag-over");
        if (state.dragIndex >= 0 && state.dragIndex !== idx) {
          moveRow(state.dragIndex, idx);
        }
      });

      // 1. Grip + checkbox
      const tdCheck = document.createElement("td");
      const dragWrap = document.createElement("div");
      dragWrap.className = "drag-cell";
      const handle = document.createElement("span");
      handle.className = "drag-handle";
      handle.title = "Перетащить для изменения порядка";
      handle.appendChild(createLucideIcon(ICONS.grip, "icon-xs"));
      const cb = document.createElement("input");
      cb.type = "checkbox";
      cb.checked = Boolean(f.selected);
      cb.disabled = state.jobRunning;
      cb.setAttribute("aria-label", `Выбрать ${f.name}`);
      cb.addEventListener("change", () => {
        f.selected = cb.checked;
        updateSelectionSummary();
      });
      dragWrap.append(handle, cb);
      tdCheck.appendChild(dragWrap);

      // 2. File name
      const tdName = document.createElement("td");
      const nameDiv = document.createElement("div");
      nameDiv.className = "file-name";
      nameDiv.title = f.path;
      nameDiv.textContent = f.name;
      tdName.appendChild(nameDiv);

      // 3. Specs
      const tdSpecs = document.createElement("td");
      tdSpecs.className = "mono";
      const audioTag = f.hasAudio ? "звук" : "без звука";
      const uwTag = f.isUltrawide ? " · 3:1" : "";
      tdSpecs.textContent = `${f.width}×${f.height} · ${Math.round(f.fps)} fps · ${audioTag}${uwTag}`;

      // 4. Duration
      const tdDur = document.createElement("td");
      tdDur.className = "mono";
      tdDur.textContent = formatTime(f.duration);

      // 5. Source size
      const tdSrcSize = document.createElement("td");
      tdSrcSize.className = "mono";
      tdSrcSize.textContent = formatBytes(f.sizeBytes);

      // 6. Estimate -> Actual
      const tdOutSize = document.createElement("td");
      tdOutSize.className = "mono";
      const est = formatBytes(f.estimatedBytes);
      tdOutSize.textContent = f.actualBytes > 0 ? `${est} → ${formatBytes(f.actualBytes)}` : `~${est}`;

      // 7. Status
      const tdStatus = document.createElement("td");
      tdStatus.appendChild(renderStatusBadge(f));

      // 8. Order arrows (Lucide)
      const tdOrder = document.createElement("td");
      const orderWrap = document.createElement("div");
      orderWrap.className = "order-btns";
      const upBtn = document.createElement("button");
      upBtn.type = "button";
      upBtn.className = "btn-icon btn-icon-xs";
      upBtn.appendChild(createLucideIcon(ICONS.arrowUp, "icon-xs"));
      upBtn.disabled = state.jobRunning || idx === 0;
      upBtn.title = "Выше";
      upBtn.setAttribute("aria-label", `Поднять ${f.name}`);
      upBtn.addEventListener("click", () => moveRow(idx, idx - 1));

      const downBtn = document.createElement("button");
      downBtn.type = "button";
      downBtn.className = "btn-icon btn-icon-xs";
      downBtn.appendChild(createLucideIcon(ICONS.arrowDown, "icon-xs"));
      downBtn.disabled = state.jobRunning || idx === state.files.length - 1;
      downBtn.title = "Ниже";
      downBtn.setAttribute("aria-label", `Опустить ${f.name}`);
      downBtn.addEventListener("click", () => moveRow(idx, idx + 1));

      orderWrap.append(upBtn, downBtn);
      tdOrder.appendChild(orderWrap);

      tr.append(tdCheck, tdName, tdSpecs, tdDur, tdSrcSize, tdOutSize, tdStatus, tdOrder);
      tbody.appendChild(tr);
    });

    updateSelectionSummary();
  }

  function renderStatusBadge(f) {
    const span = document.createElement("span");
    span.className = "badge";
    switch (f.status) {
      case "ready":
        span.classList.add("badge-ready");
        span.textContent = "Уже готов";
        break;
      case "processing":
        span.classList.add("badge-accent");
        span.textContent = `${Math.round(f.progress || 0)}%`;
        break;
      case "done":
        span.classList.add("badge-ready");
        span.textContent = "Готово";
        break;
      case "skipped":
        span.classList.add("badge-warn");
        span.textContent = "Пропущен";
        break;
      case "error":
        span.classList.add("badge-err");
        span.textContent = "Ошибка";
        span.title = f.errorMsg || "";
        break;
      default:
        span.textContent = "Ожидает";
    }
    return span;
  }

  function moveRow(fromIdx, toIdx) {
    if (fromIdx === toIdx || fromIdx < 0 || toIdx < 0 || fromIdx >= state.files.length || toIdx >= state.files.length) {
      return;
    }
    const activePath = state.files[state.activeIndex]?.path;
    const [moved] = state.files.splice(fromIdx, 1);
    state.files.splice(toIdx, 0, moved);
    // Manual reorder clears active sort highlight
    state.activeSort = null;
    if (activePath) {
      state.activeIndex = state.files.findIndex((f) => f.path === activePath);
    }
    renderFilesView();
  }

  function sortFiles(kind) {
    const activePath = state.files[state.activeIndex]?.path;
    const asc = state.activeSort === kind ? !state.sortDir[kind] : true;
    state.activeSort = kind;
    state.sortDir[kind] = asc;
    const mul = asc ? 1 : -1;

    state.files.sort((a, b) => {
      switch (kind) {
        case "name":
          return mul * a.name.localeCompare(b.name, "ru", { sensitivity: "base" });
        case "date":
          return mul * (a.modTime - b.modTime);
        case "duration":
          return mul * (a.duration - b.duration);
        case "size":
          return mul * (a.sizeBytes - b.sizeBytes);
        default:
          return 0;
      }
    });

    if (activePath) {
      state.activeIndex = state.files.findIndex((f) => f.path === activePath);
    }
    renderFilesView();
  }

  function shuffleFiles() {
    const activePath = state.files[state.activeIndex]?.path;
    const prevOrder = state.files.map((f) => f.path).join("|");
    for (let attempt = 0; attempt < 6; attempt++) {
      for (let i = state.files.length - 1; i > 0; i--) {
        const j = Math.floor(Math.random() * (i + 1));
        [state.files[i], state.files[j]] = [state.files[j], state.files[i]];
      }
      if (state.files.length < 2 || state.files.map((f) => f.path).join("|") !== prevOrder) {
        break;
      }
    }
    state.activeSort = "shuffle";
    if (activePath) {
      state.activeIndex = state.files.findIndex((f) => f.path === activePath);
    }
    els.shuffleBtn.classList.remove("shuffling");
    void els.shuffleBtn.offsetWidth;
    els.shuffleBtn.classList.add("shuffling");
    renderFilesView();
  }

  function updateSelectionSummary() {
    const selected = state.files.filter((f) => f.selected);
    const totalDur = selected.reduce((acc, f) => acc + f.duration, 0);
    if (state.files.length === 0) {
      els.selectionSummary.textContent = "Файлов нет";
    } else if (state.files.length === 1) {
      els.selectionSummary.textContent = selected.length === 1
        ? `1 файл · ${formatTime(totalDur)}`
        : "Файл уже готов (пропущен)";
    } else {
      els.selectionSummary.textContent = `Выбрано: ${selected.length} из ${state.files.length} · ${formatTime(totalDur)}`;
    }
    els.startJobBtn.disabled = state.jobRunning || selected.length === 0;
    els.cancelJobBtn.disabled = !state.jobRunning;
  }

  async function scanPath(path) {
    if (!path || !path.trim()) return;
    showBanner("");
    els.scanBtn.disabled = true;
    els.pickFileBtn.disabled = true;
    els.pickFolderBtn.disabled = true;
    const scanIcon = els.scanBtn.querySelector(".icon");
    if (scanIcon) scanIcon.classList.add("spinning");

    state.scanning = true;
    els.studioMain.classList.remove("mode-single");
    els.singleFileBar.hidden = true;
    els.queuePanel.hidden = false;
    els.tableWrapper.hidden = false;
    els.queueTitle.textContent = "Сканирование…";
    els.selectionSummary.textContent = "Анализ видеофайлов…";
    els.filesTbody.innerHTML = `<tr class="empty-row"><td colspan="8"><div class="scan-loading-cell"><span class="scan-spinner" aria-hidden="true"></span><span id="scanStatusText">Поиск и анализ видеофайлов…</span></div></td></tr>`;

    try {
      const data = await api("/api/scan", {
        method: "POST",
        body: JSON.stringify({ path: path.trim() })
      });
      state.sourcePath = data.path;
      state.isDir = Boolean(data.isDir);
      state.activeSort = null;
      els.sourcePathInput.value = data.path;
      state.files = (data.files || []).map((f) => ({ ...f, actualBytes: 0, progress: 0 }));
      if (state.files.length > 0) {
        const firstPending = state.files.findIndex((f) => f.selected);
        selectActiveFile(firstPending >= 0 ? firstPending : 0);
      } else {
        selectActiveFile(-1);
        showBanner("В выбранной папке не найдено поддерживаемых видеофайлов.", "info");
      }
    } catch (err) {
      renderFilesView();
      showBanner(err.message, "error");
    } finally {
      state.scanning = false;
      els.scanBtn.disabled = false;
      els.pickFileBtn.disabled = false;
      els.pickFolderBtn.disabled = false;
      if (scanIcon) scanIcon.classList.remove("spinning");
    }
  }

  async function startJob() {
    const selected = state.files.filter((f) => f.selected);
    if (selected.length === 0 || !state.settings) return;

    showBanner("");
    state.jobRunning = true;
    els.overallProgress.value = 0;
    els.jobProgressText.textContent = "0%";
    selected.forEach((f) => {
      f.status = "pending";
      f.progress = 0;
      f.errorMsg = "";
    });
    renderFilesView();

    try {
      await api("/api/jobs/start", {
        method: "POST",
        body: JSON.stringify({
          sourcePath: state.sourcePath,
          isDir: state.isDir,
          files: selected,
          settings: settingsForRender()
        })
      });
    } catch (err) {
      state.jobRunning = false;
      renderFilesView();
      showBanner(err.message, "error");
    }
  }

  function connectSSE() {
    const es = new EventSource("/api/events");
    es.onmessage = (e) => {
      if (!e.data) return;
      let ev;
      try {
        ev = JSON.parse(e.data);
      } catch (_) {
        return;
      }

      if (ev.type === "scan_progress") {
        if (state.scanning) {
          const msg = ev.message || `Анализ видео: ${ev.index || 0} из ${ev.total || 0}…`;
          const el = document.getElementById("scanStatusText");
          if (el) el.textContent = msg;
          els.selectionSummary.textContent = msg;
        }
        return;
      }
      if (ev.type === "update_progress") {
        els.updateModal.hidden = false;
        els.updateProgressWrap.hidden = false;
        const p = Math.max(0, Math.min(100, ev.filePct || 0));
        els.updateProgress.value = p;
        els.updateProgressLabel.textContent = `${Math.round(p)}%`;
        if (ev.message) els.updateStatusMsg.textContent = ev.message;
        return;
      }
      if (ev.type === "update_restarting") {
        els.updateModal.hidden = false;
        els.updateProgressWrap.hidden = false;
        els.updateProgress.value = 100;
        els.updateProgressLabel.textContent = "100%";
        els.updateStatusMsg.textContent = "Обновление установлено. Перезапуск приложения…";
        waitForRestart();
        return;
      }
      if (ev.type === "update_error") {
        state.updating = false;
        els.applyUpdateBtn.disabled = false;
        els.checkUpdateBtn.disabled = false;
        els.updateStatusMsg.textContent = ev.message || "Ошибка обновления";
        showBanner(ev.message || "Ошибка обновления", "error");
        return;
      }
      if (ev.type === "ffmpeg_progress") {
        els.ffmpegModal.hidden = false;
        els.ffmpegProgressWrap.hidden = false;
        const p = Math.max(0, Math.min(100, ev.filePct || 0));
        els.ffmpegProgress.value = p;
        els.ffmpegProgressLabel.textContent = `${Math.round(p)}%`;
        if (ev.message) els.ffmpegStatusMsg.textContent = ev.message;
        return;
      }
      if (ev.type === "ffmpeg_ready") {
        els.ffmpegModal.hidden = true;
        showBanner(ev.message || "FFmpeg установлен", "success");
        loadSystemInfo();
        return;
      }
      if (ev.type === "ffmpeg_error") {
        els.downloadFfmpegBtn.disabled = false;
        els.ffmpegStatusMsg.textContent = ev.message || "Не удалось скачать FFmpeg";
        showBanner(ev.message || "Ошибка загрузки FFmpeg", "error");
        return;
      }

      if (typeof ev.overallPct === "number") {
        const pct = Math.max(0, Math.min(100, ev.overallPct));
        els.overallProgress.value = pct;
        els.jobProgressText.textContent = `${Math.round(pct)}%`;
      }

      if (ev.path) {
        const row = state.files.find((f) => f.path === ev.path);
        if (row) {
          if (ev.type === "file_progress") {
            row.status = "processing";
            row.progress = ev.filePct || 0;
          } else if (ev.type === "file_done") {
            row.status = ev.status || "done";
            row.progress = 100;
            if (ev.actualBytes > 0) row.actualBytes = ev.actualBytes;
            if (ev.message) row.errorMsg = ev.message;
          }
          renderFilesView();
        }
      }

      if (ev.type === "job_done") {
        state.jobRunning = false;
        els.overallProgress.value = 100;
        els.jobProgressText.textContent = "100%";
        if (ev.outputPath) {
          state.lastOutputPath = ev.outputPath;
          els.revealOutputBtn.hidden = false;
        }
        renderFilesView();
        showBanner(
          ev.message || "Обработка завершена",
          "success",
          state.lastOutputPath
            ? { label: "Показать файлы", icon: ICONS.folderOpen, onClick: () => revealPath(state.lastOutputPath) }
            : null
        );
      } else if (ev.type === "job_error") {
        state.jobRunning = false;
        renderFilesView();
        showBanner(ev.message || "Ошибка обработки", "error");
      } else if (ev.type === "job_cancelled") {
        state.jobRunning = false;
        renderFilesView();
        showBanner("Обработка отменена", "info");
      }
    };
  }

  function formatTime(sec) {
    const s = Math.max(0, Number(sec) || 0);
    const mins = Math.floor(s / 60);
    const rem = (s % 60).toFixed(1).padStart(4, "0");
    return `${String(mins).padStart(2, "0")}:${rem}`;
  }

  function formatBytes(bytes) {
    const b = Number(bytes) || 0;
    if (b <= 0) return "0 Б";
    const units = ["Б", "КБ", "МБ", "ГБ"];
    let i = 0;
    let val = b;
    while (val >= 1024 && i < units.length - 1) {
      val /= 1024;
      i++;
    }
    return `${val >= 10 || i === 0 ? val.toFixed(0) : val.toFixed(1)} ${units[i]}`;
  }

  function bindEvents() {
    els.themeBtns.forEach((btn) => {
      btn.addEventListener("click", () => applyTheme(btn.dataset.themeOpt, true));
    });

    els.railBtns.forEach((btn) => {
      btn.addEventListener("click", () => switchRailTab(btn.dataset.railTab));
    });

    els.pickFolderBtn.addEventListener("click", async () => {
      try {
        const res = await api("/api/dialog/folder", { method: "POST", body: "{}" });
        if (res.path) scanPath(res.path);
      } catch (err) {
        showBanner(err.message, "error");
      }
    });

    els.pickFileBtn.addEventListener("click", async () => {
      try {
        const res = await api("/api/dialog/file", { method: "POST", body: "{}" });
        if (res.path) scanPath(res.path);
      } catch (err) {
        showBanner(err.message, "error");
      }
    });

    els.scanBtn.addEventListener("click", () => scanPath(els.sourcePathInput.value));
    els.sourcePathInput.addEventListener("keydown", (e) => {
      if (e.key === "Enter") scanPath(els.sourcePathInput.value);
    });

    els.timeSlider.addEventListener("input", () => {
      state.previewTime = Number(els.timeSlider.value);
      updateRangeFill(els.timeSlider);
      updateTimeDisplay(state.files[state.activeIndex]);
      schedulePreview();
    });
    els.renderFrameBtn.addEventListener("click", () => requestPreviewFrame());
    els.renderClipBtn.addEventListener("click", () => requestPreviewClip());
    const toggleClipPlayback = () => {
      if (els.previewVideo.hidden) return;
      if (els.previewVideo.paused) {
        els.previewVideo.play().catch(() => {});
      } else {
        els.previewVideo.pause();
      }
    };
    els.previewVideo.addEventListener("click", toggleClipPlayback);
    els.clipPlayPauseBtn.addEventListener("click", toggleClipPlayback);
    els.previewVideo.addEventListener("play", syncClipPlayPauseIcon);
    els.previewVideo.addEventListener("pause", syncClipPlayPauseIcon);

    els.presetSelect.addEventListener("change", () => {
      const p = state.presets.find((x) => x.name === els.presetSelect.value);
      updateDeletePresetBtn();
      if (p) {
        state.settings = { ...p.settings };
        onSettingsChanged(true);
      }
    });

    els.resetPresetBtn.addEventListener("click", () => {
      const p = state.presets.find((x) => x.name === els.presetSelect.value);
      if (!p) return;
      state.settings = { ...p.settings };
      onSettingsChanged(true);
      showBanner(`Настройки сброшены к «${p.name}»`, "info");
    });

    els.toggleSavePresetBtn.addEventListener("click", (e) => {
      e.stopPropagation();
      els.presetSavePopover.hidden = !els.presetSavePopover.hidden;
      if (!els.presetSavePopover.hidden) {
        els.presetNameInput.focus();
      }
    });

    document.addEventListener("click", (e) => {
      if (!els.presetSavePopover.hidden && !e.target.closest(".popover-anchor")) {
        els.presetSavePopover.hidden = true;
      }
    });

    els.revealOutputBtn.addEventListener("click", () => revealPath(state.lastOutputPath));

    els.cancelSavePresetBtn.addEventListener("click", () => {
      els.presetSavePopover.hidden = true;
      els.presetNameInput.value = "";
    });

    const doSavePreset = async () => {
      const name = els.presetNameInput.value.trim();
      if (!name || !state.settings) return;
      try {
        const resp = await api("/api/presets", {
          method: "POST",
          body: JSON.stringify({ name, settings: state.settings })
        });
        state.presets = resp.presets || [];
        renderPresetsSelect();
        els.presetSelect.value = name;
        els.presetNameInput.value = "";
        els.presetSavePopover.hidden = true;
        updateDeletePresetBtn();
        showBanner(`Пресет «${name}» сохранён`, "success");
      } catch (err) {
        showBanner(err.message, "error");
      }
    };

    els.savePresetBtn.addEventListener("click", doSavePreset);
    els.presetNameInput.addEventListener("keydown", (e) => {
      if (e.key === "Enter") doSavePreset();
      if (e.key === "Escape") {
        els.presetSavePopover.hidden = true;
        els.presetNameInput.value = "";
      }
    });

    els.deletePresetBtn.addEventListener("click", async () => {
      const name = els.presetSelect.value;
      if (!name) return;
      try {
        const resp = await api(`/api/presets/${encodeURIComponent(name)}`, { method: "DELETE" });
        state.presets = resp.presets || [];
        renderPresetsSelect();
        showBanner(`Пресет «${name}» удалён`, "info");
      } catch (err) {
        showBanner(err.message, "error");
      }
    });

    els.bgModeBtns.forEach((btn) => {
      btn.addEventListener("click", () => {
        state.settings.bgMode = btn.dataset.bgMode;
        onSettingsChanged(true);
      });
    });

    els.bgColorInput.addEventListener("input", () => {
      state.settings.bgColor = els.bgColorInput.value;
      onSettingsChanged(true);
    });

    els.swatches.forEach((sw) => {
      sw.addEventListener("click", () => {
        state.settings.bgColor = sw.dataset.color;
        onSettingsChanged(true);
      });
    });

    if ("EyeDropper" in window) {
      els.eyedropperBtn.hidden = false;
      els.eyedropperBtn.addEventListener("click", async () => {
        try {
          const picker = new window.EyeDropper();
          const res = await picker.open();
          if (res && res.sRGBHex) {
            state.settings.bgColor = res.sRGBHex;
            onSettingsChanged(true);
          }
        } catch (_) {}
      });
    }

    els.blurInput.addEventListener("input", () => {
      state.settings.blur = Number(els.blurInput.value);
      onSettingsChanged(true);
    });
    els.brightnessInput.addEventListener("input", () => {
      state.settings.brightness = Number(els.brightnessInput.value);
      onSettingsChanged(true);
    });
    els.saturationInput.addEventListener("input", () => {
      state.settings.saturation = Number(els.saturationInput.value);
      onSettingsChanged(true);
    });
    els.featherInput.addEventListener("input", () => {
      state.settings.featherPx = Number(els.featherInput.value);
      onSettingsChanged(true);
    });

    els.positionInput.addEventListener("input", () => {
      state.settings.position = Number(els.positionInput.value);
      onSettingsChanged(true);
    });
    els.posBtns.forEach((btn) => {
      btn.addEventListener("click", () => {
        state.settings.position = Number(btn.dataset.pos);
        onSettingsChanged(true);
      });
    });

    els.procModeBtns.forEach((btn) => {
      btn.addEventListener("click", () => {
        state.settings.mode = btn.dataset.procMode;
        onSettingsChanged(false);
      });
    });

    els.fadeBatchInput.addEventListener("input", () => {
      state.settings.fadeSec = Number(els.fadeBatchInput.value);
      onSettingsChanged(false);
    });
    els.fadeConcatInput.addEventListener("input", () => {
      state.settings.fadeSec = Number(els.fadeConcatInput.value);
      onSettingsChanged(false);
    });
    els.xfadeInput.addEventListener("input", () => {
      state.settings.xfadeSec = Number(els.xfadeInput.value);
      onSettingsChanged(false);
    });
    els.outputNameInput.addEventListener("input", () => {
      state.settings.outputName = els.outputNameInput.value;
      onSettingsChanged(false);
    });
    els.outputDirInput.addEventListener("input", () => {
      state.settings.outputDir = els.outputDirInput.value;
      onSettingsChanged(false);
    });

    els.pickOutputDirBtn.addEventListener("click", async () => {
      try {
        const res = await api("/api/dialog/folder", {
          method: "POST",
          body: JSON.stringify({ title: "Выберите папку для сохранения" })
        });
        if (res.path) {
          state.settings.outputDir = res.path;
          onSettingsChanged(false);
        }
      } catch (err) {
        showBanner(err.message, "error");
      }
    });
    els.clearOutputDirBtn.addEventListener("click", () => {
      state.settings.outputDir = "";
      onSettingsChanged(false);
    });

    els.muteInput.addEventListener("change", () => {
      state.settings.mute = els.muteInput.checked;
      onSettingsChanged(false);
    });
    els.overwriteInput.addEventListener("change", () => {
      state.settings.overwrite = els.overwriteInput.checked;
      onSettingsChanged(false);
    });
    els.encoderBtns.forEach((btn) => {
      btn.addEventListener("click", () => {
        state.settings.encoder = btn.dataset.encoderMode;
        onSettingsChanged(false);
      });
    });

    els.addImageLayerBtn.addEventListener("click", async () => {
      try {
        const res = await api("/api/dialog/image", {
          method: "POST",
          body: JSON.stringify({ title: "Выберите картинку, логотип или QR-код" })
        });
        if (!res.path) return;
        const base = res.path.split(/[\\/]/).pop() || "Изображение";
        const id = `layer-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`;
        if (!Array.isArray(state.settings.layers)) state.settings.layers = [];
        state.settings.layers.push({
          id,
          type: "image",
          enabled: true,
          name: base,
          imagePath: res.path,
          x: 96,
          y: 50,
          scale: 35,
          opacity: 100
        });
        state.selectedLayerId = id;
        onSettingsChanged(true);
      } catch (err) {
        showBanner(err.message, "error");
      }
    });

    els.addTextLayerBtn.addEventListener("click", () => {
      const id = `layer-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`;
      if (!Array.isArray(state.settings.layers)) state.settings.layers = [];
      state.settings.layers.push({
        id,
        type: "text",
        enabled: true,
        name: "Текст акции",
        text: "Текст акции",
        fontFamily: "Montserrat",
        fontSize: 56,
        textColor: "#ffffff",
        bgEnabled: true,
        bgColor: "#000000",
        bgOpacity: 65,
        bold: true,
        align: "center",
        x: 96,
        y: 50,
        scale: 100,
        opacity: 100
      });
      state.selectedLayerId = id;
      onSettingsChanged(true);
    });

    els.changeLayerImageBtn.addEventListener("click", async () => {
      const sel = getSelectedLayer();
      if (!sel || sel.type !== "image") return;
      try {
        const res = await api("/api/dialog/image", {
          method: "POST",
          body: JSON.stringify({ title: "Выберите изображение для слоя" })
        });
        if (!res.path) return;
        sel.imagePath = res.path;
        sel.name = res.path.split(/[\\/]/).pop() || "Изображение";
        onSettingsChanged(true);
      } catch (err) {
        showBanner(err.message, "error");
      }
    });

    els.layerScaleInput.addEventListener("input", () => {
      const sel = getSelectedLayer();
      if (!sel) return;
      sel.scale = Number(els.layerScaleInput.value);
      onSettingsChanged(true);
    });
    els.layerTextInput.addEventListener("input", () => {
      const sel = getSelectedLayer();
      if (!sel) return;
      sel.text = els.layerTextInput.value;
      const firstLine = sel.text.trim().split(/\r?\n/)[0] || "Текст";
      sel.name = firstLine.slice(0, 28);
      onSettingsChanged(true);
    });
    els.layerFontSelect.addEventListener("change", () => {
      const sel = getSelectedLayer();
      if (!sel) return;
      sel.fontFamily = els.layerFontSelect.value;
      onSettingsChanged(true);
    });
    els.layerFontSizeInput.addEventListener("input", () => {
      const sel = getSelectedLayer();
      if (!sel) return;
      sel.fontSize = Number(els.layerFontSizeInput.value);
      onSettingsChanged(true);
    });
    els.layerTextColorInput.addEventListener("input", () => {
      const sel = getSelectedLayer();
      if (!sel) return;
      sel.textColor = els.layerTextColorInput.value;
      onSettingsChanged(true);
    });
    els.layerBoldInput.addEventListener("change", () => {
      const sel = getSelectedLayer();
      if (!sel) return;
      sel.bold = els.layerBoldInput.checked;
      onSettingsChanged(true);
    });
    els.layerAlignBtns.forEach((btn) => {
      btn.addEventListener("click", () => {
        const sel = getSelectedLayer();
        if (!sel) return;
        sel.align = btn.dataset.align;
        onSettingsChanged(true);
      });
    });
    els.layerBgEnabledInput.addEventListener("change", () => {
      const sel = getSelectedLayer();
      if (!sel) return;
      sel.bgEnabled = els.layerBgEnabledInput.checked;
      onSettingsChanged(true);
    });
    els.layerBgColorInput.addEventListener("input", () => {
      const sel = getSelectedLayer();
      if (!sel) return;
      sel.bgColor = els.layerBgColorInput.value;
      onSettingsChanged(true);
    });
    els.layerBgOpacityInput.addEventListener("input", () => {
      const sel = getSelectedLayer();
      if (!sel) return;
      sel.bgOpacity = Number(els.layerBgOpacityInput.value);
      onSettingsChanged(true);
    });
    els.layerXInput.addEventListener("input", () => {
      const sel = getSelectedLayer();
      if (!sel) return;
      sel.x = Number(els.layerXInput.value);
      onSettingsChanged(true);
    });
    els.layerQxBtns.forEach((btn) => {
      btn.addEventListener("click", () => {
        const sel = getSelectedLayer();
        if (!sel) return;
        sel.x = Number(btn.dataset.qx);
        onSettingsChanged(true);
      });
    });
    els.layerYInput.addEventListener("input", () => {
      const sel = getSelectedLayer();
      if (!sel) return;
      sel.y = Number(els.layerYInput.value);
      onSettingsChanged(true);
    });
    els.layerQyBtns.forEach((btn) => {
      btn.addEventListener("click", () => {
        const sel = getSelectedLayer();
        if (!sel) return;
        sel.y = Number(btn.dataset.qy);
        onSettingsChanged(true);
      });
    });
    els.layerOpacityInput.addEventListener("input", () => {
      const sel = getSelectedLayer();
      if (!sel) return;
      sel.opacity = Number(els.layerOpacityInput.value);
      onSettingsChanged(true);
    });

    els.selectAllBtn.addEventListener("click", () => {
      state.files.forEach((f) => { f.selected = true; });
      renderFilesView();
    });
    els.selectNoneBtn.addEventListener("click", () => {
      state.files.forEach((f) => { f.selected = false; });
      renderFilesView();
    });
    els.invertSelectionBtn.addEventListener("click", () => {
      state.files.forEach((f) => { f.selected = !f.selected; });
      renderFilesView();
    });

    els.sortBtns.forEach((btn) => {
      btn.addEventListener("click", () => sortFiles(btn.dataset.sort));
    });
    els.shuffleBtn.addEventListener("click", shuffleFiles);

    els.toggleQueueBtn.addEventListener("click", () => {
      state.queueCollapsed = !state.queueCollapsed;
      els.queuePanel.classList.toggle("collapsed", state.queueCollapsed);
      els.tableWrapper.hidden = state.queueCollapsed;
      els.toggleQueueBtn.innerHTML = "";
      els.toggleQueueBtn.appendChild(
        createLucideIcon(state.queueCollapsed ? ICONS.arrowUp : ICONS.arrowDown)
      );
      els.toggleQueueBtn.setAttribute("aria-label", state.queueCollapsed ? "Развернуть таблицу" : "Свернуть таблицу");
    });

    els.startJobBtn.addEventListener("click", startJob);
    els.cancelJobBtn.addEventListener("click", async () => {
      try {
        await api("/api/jobs/cancel", { method: "POST", body: "{}" });
      } catch (err) {
        showBanner(err.message, "error");
      }
    });

    els.updateBadgeBtn.addEventListener("click", () => {
      renderUpdateModal();
      els.updateModal.hidden = false;
    });
    els.closeUpdateModalBtn.addEventListener("click", () => {
      if (!state.updating) els.updateModal.hidden = true;
    });
    els.updateModal.addEventListener("click", (e) => {
      if (e.target === els.updateModal && !state.updating) {
        els.updateModal.hidden = true;
      }
    });
    els.checkUpdateBtn.addEventListener("click", checkForUpdates);
    els.applyUpdateBtn.addEventListener("click", applyUpdate);
    els.downloadFfmpegBtn.addEventListener("click", startFFmpegDownload);
  }

  function updateEncoderBadge() {
    if (!els.encoderBadge) return;
    const pref = state.settings && state.settings.encoder === "cpu" ? "cpu" : "auto";
    if (pref === "cpu") {
      els.encoderBadge.textContent = "CPU (x264)";
      return;
    }
    if (state.detectedEncoder && state.detectedEncoder.label) {
      els.encoderBadge.textContent = state.detectedEncoder.label;
    } else {
      els.encoderBadge.textContent = "проверка…";
    }
  }

  function renderUpdateBadge() {
    if (!els.updateBadgeBtn || !els.updateBadgeText) return;
    const ver = (state.systemInfo && state.systemInfo.version) || "dev";
    const upd = state.updateInfo;
    if (upd && upd.available && upd.latestVersion) {
      els.updateBadgeBtn.classList.add("has-update");
      els.updateBadgeText.textContent = `Обновить ${upd.latestVersion}`;
    } else {
      els.updateBadgeBtn.classList.remove("has-update");
      els.updateBadgeText.textContent = ver;
    }
  }

  function renderUpdateModal() {
    const ver = (state.systemInfo && state.systemInfo.version) || "dev";
    const upd = state.updateInfo;
    els.updateCurVer.textContent = ver;
    els.updateLatestVer.textContent = (upd && upd.latestVersion) || "—";
    if (!upd) {
      els.updateStatusMsg.textContent = "Нажмите «Проверить», чтобы узнать о новых версиях на GitHub.";
      els.applyUpdateBtn.hidden = true;
      els.openReleaseLink.hidden = true;
      return;
    }
    if (upd.releaseUrl) {
      els.openReleaseLink.href = upd.releaseUrl;
      els.openReleaseLink.hidden = false;
    } else {
      els.openReleaseLink.hidden = true;
    }
    if (upd.available) {
      els.updateStatusMsg.textContent = upd.canSelfUpdate
        ? `Доступна новая версия ${upd.latestVersion}. Обновление скачает только ArenaConverter.exe и перезапустит программу.`
        : `Доступна новая версия ${upd.latestVersion} на GitHub.`;
      els.applyUpdateBtn.hidden = !upd.canSelfUpdate;
    } else {
      els.updateStatusMsg.textContent = ver === "dev"
        ? "Запущена локальная dev-сборка. Автообновление работает в релизном ArenaConverter.exe на Windows."
        : "У вас установлена актуальная версия.";
      els.applyUpdateBtn.hidden = true;
    }
  }

  async function checkForUpdates() {
    els.checkUpdateBtn.disabled = true;
    els.updateStatusMsg.textContent = "Проверка обновлений на GitHub…";
    try {
      const info = await api("/api/update/check", { method: "POST", body: "{}" });
      state.updateInfo = info;
      renderUpdateBadge();
      renderUpdateModal();
    } catch (err) {
      els.updateStatusMsg.textContent = err.message;
      showBanner(err.message, "error");
    } finally {
      els.checkUpdateBtn.disabled = false;
    }
  }

  async function applyUpdate() {
    if (state.jobRunning) {
      showBanner("Сначала остановите или дождитесь завершения конвертации", "error");
      return;
    }
    state.updating = true;
    els.applyUpdateBtn.disabled = true;
    els.checkUpdateBtn.disabled = true;
    els.updateProgressWrap.hidden = false;
    els.updateProgress.value = 0;
    els.updateProgressLabel.textContent = "0%";
    try {
      await api("/api/update/apply", { method: "POST", body: "{}" });
    } catch (err) {
      state.updating = false;
      els.applyUpdateBtn.disabled = false;
      els.checkUpdateBtn.disabled = false;
      els.updateStatusMsg.textContent = err.message;
      showBanner(err.message, "error");
    }
  }

  function waitForRestart() {
    const prevVer = (state.systemInfo && state.systemInfo.version) || "";
    const poll = async () => {
      try {
        const res = await fetch("/api/health", { cache: "no-store" });
        if (res.ok) {
          const data = await res.json();
          if (!prevVer || data.version !== prevVer) {
            window.location.reload();
            return;
          }
        }
      } catch (_) {}
      setTimeout(poll, 500);
    };
    setTimeout(poll, 1000);
  }

  async function startFFmpegDownload() {
    els.downloadFfmpegBtn.disabled = true;
    els.ffmpegProgressWrap.hidden = false;
    els.ffmpegProgress.value = 0;
    els.ffmpegProgressLabel.textContent = "0%";
    try {
      await api("/api/ffmpeg/download", { method: "POST", body: "{}" });
    } catch (err) {
      els.downloadFfmpegBtn.disabled = false;
      els.ffmpegStatusMsg.textContent = err.message;
      showBanner(err.message, "error");
    }
  }

  async function loadSystemInfo() {
    try {
      const sys = await api("/api/system");
      state.systemInfo = sys;
      if (sys && sys.encoder) {
        state.detectedEncoder = sys.encoder;
        updateEncoderBadge();
      }
      if (sys && sys.update) {
        state.updateInfo = sys.update;
      }
      renderUpdateBadge();

      if (sys && sys.ffmpegReady === false) {
        els.ffmpegModal.hidden = false;
        if (sys.os !== "windows") {
          els.downloadFfmpegBtn.hidden = true;
          els.ffmpegStatusMsg.textContent = "FFmpeg не найден. Установите ffmpeg и ffprobe (например, через brew install ffmpeg) и перезапустите программу.";
        }
      }

      const params = new URLSearchParams(window.location.search);
      if (params.get("checkUpdate") === "1") {
        window.history.replaceState({}, "", window.location.pathname);
        renderUpdateModal();
        els.updateModal.hidden = false;
        checkForUpdates();
      }
    } catch (_) {}
  }

  async function init() {
    preloadBundledFonts();
    initRangeSteppers();
    initSegmentedIndicators();
    window.addEventListener("resize", () => requestAnimationFrame(updateSegmentedIndicators));
    bindEvents();
    connectSSE();
    loadSystemInfo();
    try {
      const cfg = await api("/api/config");
      state.settings = cfg.settings;
      state.presets = cfg.presets || [];
      applyTheme(cfg.theme || "system", false);
      renderPresetsSelect();
      syncUIFromSettings();
      renderFilesView();
      updateAllRangeFills();
      requestAnimationFrame(updateSegmentedIndicators);
    } catch (err) {
      showBanner(`Не удалось загрузить настройки: ${err.message}`, "error");
    }
  }

  init();
})();
