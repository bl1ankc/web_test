/**
 * Shared header: auth visibility, guarded links, logout, mobile menu.
 * Depends on AppAPI (load api.js first).
 */
(function () {
  function syncAuthButtons(loggedIn) {
    var login = document.getElementById("nav-login");
    var reg = document.getElementById("nav-register");
    var profile = document.getElementById("nav-profile");
    var logout = document.getElementById("nav-logout");
    if (login) login.hidden = !!loggedIn;
    if (reg) reg.hidden = !!loggedIn;
    if (profile) profile.hidden = !loggedIn;
    if (logout) logout.hidden = !loggedIn;
  }

  function syncAuthLinks(loggedIn) {
    if (!window.AppAPI) return;
    var t = AppAPI.getToken();
    var ok = !!t || !!loggedIn;
    document.querySelectorAll("[data-auth-dest]").forEach(function (a) {
      var dest = a.getAttribute("data-auth-dest");
      if (!dest) return;
      if (!dest.startsWith("/")) dest = "/" + dest;
      a.href = ok ? dest : "/login?next=" + encodeURIComponent(dest);
    });
  }

  async function syncAuthFromServer() {
    if (!window.AppAPI) return false;
    if (AppAPI.getToken()) {
      syncAuthButtons(true);
      return true;
    }
    var r = await fetch("/api/me", { credentials: "include" });
    syncAuthButtons(r.ok);
    return r.ok;
  }

  function wireLogout() {
    var btn = document.getElementById("nav-logout");
    if (!btn || btn.dataset.wired) return;
    btn.dataset.wired = "1";
    btn.addEventListener("click", function () {
      if (window.AppAPI && AppAPI.logout) AppAPI.logout();
    });
  }

  function wireNavToggle() {
    var toggle = document.getElementById("nav-toggle");
    var nav = document.getElementById("nav-links");
    if (!toggle || !nav) return;
    toggle.removeAttribute("hidden");
    toggle.addEventListener("click", function () {
      var open = nav.classList.toggle("is-open");
      toggle.setAttribute("aria-expanded", open ? "true" : "false");
    });
    document.addEventListener("click", function (e) {
      if (!nav.classList.contains("is-open")) return;
      if (toggle.contains(e.target) || nav.contains(e.target)) return;
      nav.classList.remove("is-open");
      toggle.setAttribute("aria-expanded", "false");
    });
  }

  document.addEventListener("DOMContentLoaded", async function () {
    var loggedIn = await syncAuthFromServer();
    syncAuthLinks(loggedIn);
    wireLogout();
    wireNavToggle();
  });
})();
