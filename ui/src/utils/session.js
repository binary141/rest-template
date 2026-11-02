// Client-side session idle tracking.
//
// The API expires a session 15 minutes after its last request (sessionTimeout in
// db/session.go). Every request made with the token extends it. This module tracks
// when the user last did something, so the UI can sign out on its own after the
// same idle period and tell the user why, instead of waiting for a request to fail.

// Keep in sync with sessionTimeout in db/session.go.
const IDLE_LIMIT_MS = 15 * 60 * 1000;

// While the user is active, call GET /me this often to keep the server session alive.
const KEEP_ALIVE_MS = 5 * 60 * 1000;

// How often the watcher checks. Checks also run when the tab regains focus.
const CHECK_MS = 30 * 1000;

// Writing to localStorage on every event would be wasteful, so writes are throttled.
const ACTIVITY_WRITE_MS = 30 * 1000;

// Shared across tabs, so activity in one tab keeps the others signed in.
const ACTIVITY_KEY = 'lastActivity';

let lastWrite = 0;
let lastServerCall = Date.now();

function readActivity() {
  try {
    const value = Number(localStorage.getItem(ACTIVITY_KEY));
    return Number.isFinite(value) ? value : 0;
  } catch {
    return 0;
  }
}

function writeActivity(now) {
  try {
    localStorage.setItem(ACTIVITY_KEY, String(now));
  } catch {
    // Storage is unavailable (private mode, blocked). Idle tracking then falls back to the server's 401.
  }
  lastWrite = now;
}

// Records user activity. Pass force=true when a session starts.
export function touchActivity(force = false) {
  const now = Date.now();
  if (force || now - lastWrite >= ACTIVITY_WRITE_MS) {
    writeActivity(now);
  }
}

export function clearActivity() {
  try {
    localStorage.removeItem(ACTIVITY_KEY);
  } catch {
    // Nothing to clear if storage is unavailable.
  }
}

// Called after a successful API response, since that also extends the server session.
export function markServerCall() {
  lastServerCall = Date.now();
}

// True if the user has been idle longer than the server's session timeout.
export function isIdleExpired(now = Date.now()) {
  const last = readActivity();
  return last > 0 && now - last > IDLE_LIMIT_MS;
}

// Starts the watcher. It calls onExpire once the user has been idle too long, and
// keepAlive while the user is active and the server has not been called recently.
// Returns a function that stops the watcher.
export function startSessionWatch({ isSignedIn, onExpire, keepAlive }) {
  const onActivity = () => touchActivity();

  const check = () => {
    if (!isSignedIn()) return;
    if (isIdleExpired()) {
      onExpire();
      return;
    }
    const now = Date.now();
    const recentlyActive = now - readActivity() < KEEP_ALIVE_MS;
    if (recentlyActive && now - lastServerCall >= KEEP_ALIVE_MS) {
      keepAlive();
    }
  };

  const activityEvents = ['pointerdown', 'keydown', 'touchstart', 'scroll'];
  for (const event of activityEvents) {
    window.addEventListener(event, onActivity, { passive: true });
  }
  window.addEventListener('focus', check);
  document.addEventListener('visibilitychange', check);
  const timer = setInterval(check, CHECK_MS);

  return () => {
    for (const event of activityEvents) {
      window.removeEventListener(event, onActivity);
    }
    window.removeEventListener('focus', check);
    document.removeEventListener('visibilitychange', check);
    clearInterval(timer);
  };
}
