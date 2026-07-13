const stateEl = document.getElementById("session-label");
const timeEl = document.getElementById("time-remaining");
const ringEl = document.getElementById("timer-ring");
const completedEl = document.getElementById("completed-count");
const focusedEl = document.getElementById("focused-time");
const errorEl = document.getElementById("error-message");
const primaryAction = document.getElementById("primary-action");
const resetAction = document.getElementById("reset-action");
const skipAction = document.getElementById("skip-action");

const APP_STORAGE_KEY = "pomodoro-app-state-v1";
const DEFAULT_CONFIG = {
  workDurationSec: 25 * 60,
  shortBreakDurationSec: 5 * 60,
  longBreakDurationSec: 15 * 60,
  longBreakInterval: 4,
};

let currentState = null;
let pollTimer = null;
let appState = createInitialAppState();

function createInitialAppState() {
  return {
    currentState: {
      status: "idle",
      sessionType: "work",
      durationSec: DEFAULT_CONFIG.workDurationSec,
      remainingSec: DEFAULT_CONFIG.workDurationSec,
      baseRemainingSec: DEFAULT_CONFIG.workDurationSec,
      startedAt: null,
      cycleIndex: 0,
    },
    todayStats: {
      completedPomodoros: 0,
      focusedSec: 0,
      dateKey: todayKey(),
    },
  };
}

function todayKey() {
  const d = new Date();
  const y = d.getFullYear();
  const m = String(d.getMonth() + 1).padStart(2, "0");
  const day = String(d.getDate()).padStart(2, "0");
  return `${y}-${m}-${day}`;
}

function saveState() {
  try {
    window.localStorage.setItem(APP_STORAGE_KEY, JSON.stringify(appState));
  } catch (_err) {
    // localStorage が使えない場合でもタイマー動作を継続する
  }
}

function normalizeStateShape(raw) {
  if (!raw || typeof raw !== "object") {
    return createInitialAppState();
  }

  const fallback = createInitialAppState();
  const state = raw.currentState || {};
  const stats = raw.todayStats || {};
  const duration = Number(state.durationSec) || fallback.currentState.durationSec;
  const remaining = Number(state.remainingSec);
  const normalizedRemaining = Number.isFinite(remaining) ? Math.max(0, remaining) : duration;

  return {
    currentState: {
      status: ["idle", "running", "paused", "finished"].includes(state.status) ? state.status : "idle",
      sessionType: ["work", "short_break", "long_break"].includes(state.sessionType)
        ? state.sessionType
        : "work",
      durationSec: duration,
      remainingSec: normalizedRemaining,
      baseRemainingSec: Number(state.baseRemainingSec) || normalizedRemaining,
      startedAt: typeof state.startedAt === "string" ? state.startedAt : null,
      cycleIndex: Number(state.cycleIndex) || 0,
    },
    todayStats: {
      completedPomodoros: Number(stats.completedPomodoros) || 0,
      focusedSec: Number(stats.focusedSec) || 0,
      dateKey: typeof stats.dateKey === "string" ? stats.dateKey : todayKey(),
    },
  };
}

function loadState() {
  try {
    const raw = window.localStorage.getItem(APP_STORAGE_KEY);
    if (!raw) {
      appState = createInitialAppState();
      saveState();
      return;
    }
    appState = normalizeStateShape(JSON.parse(raw));
  } catch (_err) {
    appState = createInitialAppState();
  }

  resetStatsIfDateChanged();
  refreshRunningState();
  saveState();
}

function durationBySession(sessionType) {
  if (sessionType === "short_break") {
    return DEFAULT_CONFIG.shortBreakDurationSec;
  }
  if (sessionType === "long_break") {
    return DEFAULT_CONFIG.longBreakDurationSec;
  }
  return DEFAULT_CONFIG.workDurationSec;
}

function newStateForSession(sessionType) {
  const duration = durationBySession(sessionType);
  return {
    status: "idle",
    sessionType,
    durationSec: duration,
    remainingSec: duration,
    baseRemainingSec: duration,
    startedAt: null,
    cycleIndex: appState.currentState.cycleIndex || 0,
  };
}

function resetStatsIfDateChanged() {
  const key = todayKey();
  if (appState.todayStats.dateKey === key) {
    return;
  }
  appState.todayStats = {
    completedPomodoros: 0,
    focusedSec: 0,
    dateKey: key,
  };
}

function advanceSession(completed) {
  const state = appState.currentState;
  let nextCycleIndex = Number(state.cycleIndex) || 0;

  if (state.sessionType === "work") {
    if (completed) {
      appState.todayStats.completedPomodoros += 1;
      appState.todayStats.focusedSec += state.durationSec;
      nextCycleIndex += 1;
    }

    const useLongBreak = completed && nextCycleIndex > 0 && nextCycleIndex % DEFAULT_CONFIG.longBreakInterval === 0;
    const nextType = useLongBreak ? "long_break" : "short_break";
    appState.currentState = newStateForSession(nextType);
    appState.currentState.cycleIndex = nextCycleIndex;
    return;
  }

  appState.currentState = newStateForSession("work");
  appState.currentState.cycleIndex = nextCycleIndex;
}

function refreshRunningState() {
  const state = appState.currentState;
  if (state.status !== "running" || !state.startedAt) {
    return;
  }

  const startedAtMs = Date.parse(state.startedAt);
  if (Number.isNaN(startedAtMs)) {
    state.status = "paused";
    state.startedAt = null;
    return;
  }

  const elapsed = Math.max(0, Math.floor((Date.now() - startedAtMs) / 1000));
  const nextRemaining = state.baseRemainingSec - elapsed;
  if (nextRemaining <= 0) {
    advanceSession(true);
    return;
  }

  state.remainingSec = nextRemaining;
}

function getSnapshot() {
  resetStatsIfDateChanged();
  refreshRunningState();
  saveState();
  return {
    currentState: appState.currentState,
    todayStats: {
      completedPomodoros: appState.todayStats.completedPomodoros,
      focusedSec: appState.todayStats.focusedSec,
    },
  };
}

function startTimer() {
  const state = appState.currentState;
  if (state.status === "running") {
    throw new Error("タイマーはすでに開始しています");
  }
  state.status = "running";
  state.baseRemainingSec = state.remainingSec;
  state.startedAt = new Date().toISOString();
}

function pauseTimer() {
  const state = appState.currentState;
  if (state.status !== "running") {
    throw new Error("一時停止できる状態ではありません");
  }
  refreshRunningState();
  state.status = "paused";
  state.baseRemainingSec = state.remainingSec;
  state.startedAt = null;
}

function resetTimer() {
  appState.currentState = {
    status: "idle",
    sessionType: "work",
    durationSec: DEFAULT_CONFIG.workDurationSec,
    remainingSec: DEFAULT_CONFIG.workDurationSec,
    baseRemainingSec: DEFAULT_CONFIG.workDurationSec,
    startedAt: null,
    cycleIndex: 0,
  };
}

function skipTimer() {
  advanceSession(false);
}

function formatTime(totalSec) {
  const sec = Math.max(0, Number(totalSec) || 0);
  const mm = String(Math.floor(sec / 60)).padStart(2, "0");
  const ss = String(sec % 60).padStart(2, "0");
  return `${mm}:${ss}`;
}

function formatFocusedTime(totalSec) {
  const sec = Math.max(0, Number(totalSec) || 0);
  const hours = Math.floor(sec / 3600);
  const minutes = Math.floor((sec % 3600) / 60);
  if (hours > 0) {
    return `${hours}時間${minutes}分`;
  }
  return `${minutes}分`;
}

function sessionLabel(sessionType) {
  switch (sessionType) {
    case "short_break":
      return "短い休憩";
    case "long_break":
      return "長い休憩";
    default:
      return "作業中";
  }
}

function nextPrimaryLabel(state) {
  if (!state) {
    return "開始";
  }
  if (state.status === "running") {
    return "一時停止";
  }
  if (state.status === "paused") {
    return "再開";
  }
  return "開始";
}

function updateRing(state) {
  const duration = Math.max(1, Number(state.durationSec) || 1);
  const remaining = Math.max(0, Number(state.remainingSec) || 0);
  const progress = ((duration - remaining) / duration) * 100;
  const rounded = Math.max(0, Math.min(100, progress));
  ringEl.style.background = `conic-gradient(var(--accent) 0 ${rounded}%, #d9dce5 ${rounded}% 100%)`;
  ringEl.setAttribute("aria-label", `進捗 ${Math.round(rounded)}%`);
}

function render(payload) {
  currentState = payload.currentState;
  const stats = payload.todayStats || { completedPomodoros: 0, focusedSec: 0 };

  stateEl.textContent = sessionLabel(currentState.sessionType);
  timeEl.textContent = formatTime(currentState.remainingSec);
  completedEl.textContent = String(stats.completedPomodoros || 0);
  focusedEl.textContent = formatFocusedTime(stats.focusedSec || 0);
  primaryAction.textContent = nextPrimaryLabel(currentState);

  const isRunning = currentState.status === "running";
  primaryAction.setAttribute("aria-label", `${primaryAction.textContent}ボタン`);
  primaryAction.disabled = false;
  resetAction.disabled = false;
  skipAction.disabled = false;
  if (isRunning && currentState.remainingSec <= 0) {
    primaryAction.disabled = true;
  }

  updateRing(currentState);
}

function setError(message) {
  if (!message) {
    errorEl.hidden = true;
    errorEl.textContent = "";
    return;
  }
  errorEl.hidden = false;
  errorEl.textContent = message;
}

async function fetchJSON(path, options = {}) {
  const method = (options.method || "GET").toUpperCase();

  if (path === "/api/state" && method === "GET") {
    return getSnapshot();
  }

  if (path === "/api/start" && method === "POST") {
    startTimer();
    return getSnapshot();
  }

  if (path === "/api/pause" && method === "POST") {
    pauseTimer();
    return getSnapshot();
  }

  if (path === "/api/reset" && method === "POST") {
    resetTimer();
    return getSnapshot();
  }

  if (path === "/api/skip" && method === "POST") {
    skipTimer();
    return getSnapshot();
  }

  throw new Error("未対応の操作です");
}

async function refreshState() {
  const payload = await fetchJSON("/api/state");
  render(payload);
}

async function invoke(path) {
  setError("");
  try {
    const payload = await fetchJSON(path, { method: "POST" });
    render(payload);
  } catch (err) {
    setError(err.message);
  }
}

function wireEvents() {
  primaryAction.addEventListener("click", async () => {
    if (!currentState || currentState.status === "idle" || currentState.status === "paused") {
      await invoke("/api/start");
      return;
    }
    if (currentState.status === "running") {
      await invoke("/api/pause");
    }
  });

  resetAction.addEventListener("click", async () => {
    await invoke("/api/reset");
  });

  skipAction.addEventListener("click", async () => {
    await invoke("/api/skip");
  });
}

async function bootstrap() {
  loadState();
  wireEvents();
  try {
    await refreshState();
    setError("");
  } catch (err) {
    setError(err.message);
  }

  pollTimer = window.setInterval(async () => {
    try {
      await refreshState();
      setError("");
    } catch (err) {
      setError(err.message);
    }
  }, 1000);
}

window.addEventListener("beforeunload", () => {
  if (pollTimer) {
    window.clearInterval(pollTimer);
  }
});

bootstrap();
