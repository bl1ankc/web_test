<template>
  <div class="app-root">
    <a class="skip-link" href="#main">跳到正文</a>
    <header class="site-header glass-header">
      <div class="brand-wrap">
        <router-link class="brand" to="/">
          <span class="brand-mark">创</span>
          <span>{{ siteName }}</span>
        </router-link>
        <button
          type="button"
          class="nav-toggle"
          aria-label="菜单"
          @click="navOpen = !navOpen"
        >
          ☰
        </button>
      </div>
      <nav class="nav-links" :class="{ 'is-open': navOpen }" aria-label="主导航">
        <router-link
          to="/"
          class="nav-link"
          active-class="active"
          exact-active-class="active"
          @click="closeMobileNav"
        >
          首页
        </router-link>
        <template v-if="loggedIn">
          <router-link
            v-for="l in navLoggedIn"
            :key="l.to"
            :to="l.to"
            class="nav-link"
            active-class="active"
            @click="closeMobileNav"
          >
            {{ l.label }}
          </router-link>
        </template>
      </nav>
      <div class="header-actions">
        <template v-if="!loggedIn">
          <router-link class="btn btn-sm btn-ghost" to="/login">登录</router-link>
          <router-link class="btn btn-sm btn-primary" to="/register">注册</router-link>
        </template>
        <div v-else ref="userMenuRef" class="user-menu">
          <button
            type="button"
            class="user-avatar-btn"
            aria-haspopup="menu"
            :aria-expanded="userMenuOpen"
            aria-label="用户菜单"
            @click.stop="userMenuOpen = !userMenuOpen"
          >
            <img v-if="avatarUrl" class="avatar-img" :src="avatarUrl" alt="" />
            <span v-else class="avatar-letter">{{ userInitial }}</span>
          </button>
          <div v-show="userMenuOpen" class="user-dropdown" role="menu">
            <router-link to="/profile" role="menuitem" @click="closeUserMenu">个人主页</router-link>
            <button type="button" role="menuitem" @click="doLogout">退出</button>
          </div>
        </div>
      </div>
    </header>
    <main id="main" class="main-shell">
      <router-view v-slot="{ Component }">
        <transition name="fade-slide" mode="out-in">
          <component :is="Component" />
        </transition>
      </router-view>
    </main>
    <footer class="site-footer glass-footer">
      <p>© {{ year }} {{ siteName }} · <a href="/chat">留言</a> 需登录</p>
    </footer>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from "vue";
import { useRouter } from "vue-router";
import { getToken, logout, apiJson } from "@/api/client";

const siteName = ref("创作空间");
const year = new Date().getFullYear();
const loggedIn = ref(!!getToken());
const navOpen = ref(false);
const userMenuOpen = ref(false);
const userMenuRef = ref(null);
const username = ref("");
const avatarUrl = ref("");

const navLoggedIn = [{ to: "/about", label: "关于" }];

const userInitial = computed(() => {
  const u = username.value.trim();
  if (u.length) return u.slice(0, 1).toUpperCase();
  return "我";
});

const router = useRouter();

function closeMobileNav() {
  navOpen.value = false;
}

function closeUserMenu() {
  userMenuOpen.value = false;
}

function onDocClick(e) {
  if (!userMenuRef.value?.contains(e.target)) userMenuOpen.value = false;
}

async function loadMe() {
  const { ok, data } = await apiJson("/me");
  if (ok && data?.username) {
    username.value = data.username;
    avatarUrl.value = data.avatar_url || "";
  } else {
    username.value = "";
    avatarUrl.value = "";
  }
}

async function syncAuth() {
  if (getToken()) {
    loggedIn.value = true;
    await loadMe();
    return;
  }
  const r = await fetch("/api/me", { credentials: "include" });
  loggedIn.value = r.ok;
  if (r.ok) await loadMe();
  else username.value = "";
}

router.afterEach(() => {
  syncAuth();
  navOpen.value = false;
  userMenuOpen.value = false;
});

function doLogout() {
  closeUserMenu();
  logout();
}

onMounted(async () => {
  document.addEventListener("click", onDocClick);
  await syncAuth();
  try {
    const r = await fetch("/api/site");
    const j = await r.json();
    if (j.site_name) siteName.value = j.site_name;
  } catch (_) {}
});

onUnmounted(() => {
  document.removeEventListener("click", onDocClick);
});
</script>

<style scoped>
.nav-links :deep(a.nav-link.active),
.nav-links :deep(a.router-link-active.nav-link) {
  color: var(--text) !important;
  background: rgba(255, 255, 255, 0.45);
  text-decoration: none;
}

.user-menu {
  position: relative;
}

.user-avatar-btn {
  width: 36px;
  height: 36px;
  border-radius: 50%;
  border: 1px solid var(--border);
  background: linear-gradient(145deg, rgba(99, 102, 241, 0.22), rgba(14, 165, 233, 0.18));
  cursor: pointer;
  padding: 0;
  display: grid;
  place-items: center;
  transition: transform 0.15s ease, box-shadow 0.2s ease;
}
.user-avatar-btn:hover {
  box-shadow: 0 4px 14px rgba(37, 99, 235, 0.2);
}
.user-avatar-btn:active {
  transform: scale(0.96);
}

.avatar-letter {
  font-size: 0.9rem;
  font-weight: 800;
  color: var(--text);
  line-height: 1;
}

.avatar-img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  border-radius: 50%;
}

.user-dropdown {
  position: absolute;
  right: 0;
  top: calc(100% + 8px);
  min-width: 148px;
  background: rgba(255, 255, 255, 0.96);
  backdrop-filter: blur(14px);
  -webkit-backdrop-filter: blur(14px);
  border: 1px solid var(--border);
  border-radius: var(--radius);
  box-shadow: 0 12px 36px rgba(15, 23, 42, 0.12);
  padding: 0.35rem;
  z-index: 200;
}

.user-dropdown a,
.user-dropdown button {
  display: block;
  width: 100%;
  text-align: left;
  padding: 0.5rem 0.75rem;
  border: none;
  background: none;
  font: inherit;
  font-size: 0.9rem;
  color: var(--text);
  cursor: pointer;
  border-radius: 8px;
  text-decoration: none;
}
.user-dropdown a:hover,
.user-dropdown button:hover {
  background: rgba(255, 255, 255, 0.75);
  text-decoration: none;
}
</style>
