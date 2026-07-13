const stateEl = document.getElementById("session-label");
const timeEl = document.getElementById("time-remaining");
const ringEl = document.getElementById("timer-ring");
const completedEl = document.getElementById("completed-count");
const focusedEl = document.getElementById("focused-time");
const errorEl = document.getElementById("error-message");
const primaryAction = document.getElementById("primary-action");
const resetAction = document.getElementById("reset-action");
const skipAction = document.getElementById("skip-action");

let currentState = null;
let pollTimer = null;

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
  const resp = await fetch(path, {
    headers: { "Content-Type": "application/json" },
    ...options,
  });

  const body = await resp.json().catch(() => ({}));
  if (!resp.ok) {
    throw new Error(body.error || "通信エラーが発生しました");
  }
  return body;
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
