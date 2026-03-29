const TOKEN_KEY = "token";

export function getToken() {
  return localStorage.getItem(TOKEN_KEY);
}

export function setToken(t) {
  if (t) localStorage.setItem(TOKEN_KEY, t);
  else localStorage.removeItem(TOKEN_KEY);
}

export async function api(path, opts = {}) {
  const headers = { "Content-Type": "application/json", ...(opts.headers || {}) };
  const t = getToken();
  if (t) headers["Authorization"] = "Bearer " + t;
  const r = await fetch("/api" + path, {
    ...opts,
    headers,
    credentials: "include",
  });
  return r;
}

export async function apiJson(path, opts = {}) {
  const r = await api(path, opts);
  const j = await r.json().catch(() => ({}));
  return { ok: r.ok, status: r.status, data: j };
}

export async function ensureAuth() {
  if (getToken()) return true;
  const r = await fetch("/api/me", { credentials: "include" });
  return r.ok;
}

export async function logout() {
  await api("/logout", { method: "POST" }).catch(() => {});
  setToken(null);
  window.location.href = "/";
}

/** Multipart upload; `kind` is optional: avatar | cover (restricts to images). */
export async function uploadFile(file, kind) {
  const fd = new FormData();
  fd.append("file", file);
  const headers = {};
  const t = getToken();
  if (t) headers["Authorization"] = "Bearer " + t;
  const q = kind ? `?kind=${encodeURIComponent(kind)}` : "";
  const r = await fetch("/api/upload" + q, {
    method: "POST",
    headers,
    body: fd,
    credentials: "include",
  });
  const j = await r.json().catch(() => ({}));
  return { ok: r.ok, status: r.status, data: j };
}
