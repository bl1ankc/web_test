/**
 * API client: JWT in localStorage + HttpOnly cookie (same session).
 * Prefer ensureAuth() on protected pages — works with cookie-only sessions.
 */
(function (global) {
  const TOKEN_KEY = "token";

  function getToken() {
    return localStorage.getItem(TOKEN_KEY);
  }

  function setToken(t) {
    if (t) localStorage.setItem(TOKEN_KEY, t);
    else localStorage.removeItem(TOKEN_KEY);
  }

  function authHeaders(extra) {
    const headers = Object.assign({}, extra || {});
    const t = getToken();
    if (t) headers["Authorization"] = "Bearer " + t;
    return headers;
  }

  function api(path, opts) {
    const headers = Object.assign(
      { "Content-Type": "application/json" },
      (opts && opts.headers) || {}
    );
    const t = getToken();
    if (t) headers["Authorization"] = "Bearer " + t;
    return fetch("/api" + path, Object.assign({}, opts, {
      headers,
      credentials: "include",
    }));
  }

  async function uploadFile(file) {
    const fd = new FormData();
    fd.append("file", file);
    const r = await fetch("/api/upload", {
      method: "POST",
      headers: authHeaders(),
      body: fd,
      credentials: "include",
    });
    const j = await r.json().catch(function () {
      return {};
    });
    if (!r.ok) throw new Error(j.error || "上传失败");
    return j;
  }

  /**
   * Redirects to login if neither Bearer nor session cookie is valid.
   * @returns {Promise<boolean>}
   */
  async function ensureAuth() {
    if (getToken()) return true;
    const r = await fetch("/api/me", { credentials: "include" });
    if (r.ok) return true;
    window.location.href =
      "/login?next=" +
      encodeURIComponent(location.pathname + location.search);
    return false;
  }

  /** @deprecated Use ensureAuth — kept for existing pages */
  async function requireAuthAsync() {
    return ensureAuth();
  }

  async function logout() {
    await fetch("/api/logout", {
      method: "POST",
      headers: authHeaders({ "Content-Type": "application/json" }),
      credentials: "include",
    }).catch(function () {});
    setToken(null);
    window.location.href = "/";
  }

  global.AppAPI = {
    getToken,
    setToken,
    api,
    uploadFile,
    ensureAuth,
    requireAuthAsync,
    logout,
  };
})(typeof window !== "undefined" ? window : globalThis);
