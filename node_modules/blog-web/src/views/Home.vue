<template>
  <div class="gh-dashboard">
    <!-- 左栏：个人文章 / 仓库式检索 -->
    <aside class="gh-col gh-col-left glass-panel">
      <div class="sidebar-user">
        <div v-if="me" class="user-chip">
          <router-link to="/profile" class="avatar sm" aria-label="个人主页">
            <img v-if="me.avatar_url" :src="me.avatar_url" alt="" />
            <span v-else>{{ userInitial }}</span>
          </router-link>
          <div class="user-meta">
            <router-link to="/profile" class="user-name">{{ me.display_name_effective || me.username }}</router-link>
            <span class="user-handle">@{{ me.username }}</span>
          </div>
        </div>
        <div v-else class="guest-hint">
          <p class="guest-title">创作空间</p>
          <router-link class="btn btn-sm btn-primary" to="/login">登录</router-link>
          <span class="guest-or">或</span>
          <router-link class="btn btn-sm" to="/register">注册</router-link>
        </div>
      </div>

      <div class="sidebar-section">
        <div class="sidebar-head">
          <h2 class="sidebar-title">个人文章</h2>
          <router-link v-if="loggedIn" class="btn btn-new" to="/write">新建</router-link>
        </div>
        <form class="sidebar-search" @submit.prevent>
          <span class="search-ico" aria-hidden="true">⌕</span>
          <input
            v-model="repoQ"
            type="search"
            placeholder="查找文章…"
            autocomplete="off"
            aria-label="查找文章"
          />
        </form>
        <ul class="repo-list" aria-label="文章列表">
          <li v-for="p in sidebarPosts" :key="'s' + p.id">
            <router-link :to="'/p/' + p.id" class="repo-link">
              <span class="repo-ico" aria-hidden="true">◇</span>
              <span class="repo-name">{{ p.title }}</span>
            </router-link>
          </li>
        </ul>
        <p v-if="!sidebarPosts.length" class="sidebar-empty">暂无匹配文章</p>
      </div>
    </aside>

    <!-- 中栏：首页 Feed -->
    <main class="gh-col gh-col-center">
      <header class="center-hero">
        <h1 class="gh-home-title">首页</h1>
        <p class="gh-tagline">{{ siteIntro || "阅读、写作与讨论。" }}</p>
        <div class="quick-actions" role="toolbar" aria-label="快捷操作">
          <router-link v-if="loggedIn" class="pill" to="/write">发表文章</router-link>
          <router-link class="pill" to="/about">关于</router-link>
        </div>
      </header>

      <section class="feed-toolbar glass-panel">
        <div class="feed-head">
          <h2 class="feed-title">动态</h2>
          <div class="feed-controls">
            <label class="sr-only" for="feed-sort">排序</label>
            <select id="feed-sort" v-model="sort" class="select-input" @change="onSort">
              <option value="time">最新</option>
              <option value="reads">阅读</option>
              <option value="likes">点赞</option>
            </select>
            <select v-model="order" class="select-input" @change="onSort">
              <option value="desc">降序</option>
              <option value="asc">升序</option>
            </select>
          </div>
        </div>
        <form class="feed-search" @submit.prevent="applySearch">
          <input
            id="main-q"
            v-model="q"
            type="search"
            placeholder="搜索标题或正文…（回车筛选）"
            autocomplete="off"
            aria-label="搜索标题或正文"
          />
        </form>
      </section>

      <div v-if="loading" class="feed-loading glass-panel">加载中…</div>
      <div v-else-if="!posts.length" class="feed-empty glass-panel">暂无公开文章</div>
      <article v-for="p in posts" v-else :key="p.id" class="feed-card glass-panel">
        <header class="card-top">
          <div class="actor">
            <span class="actor-avatar" aria-hidden="true">{{ authorInitial(p) }}</span>
            <div class="actor-text">
              <span class="actor-name">{{ p.user?.username || "作者" }}</span>
              <span class="actor-action">发布了</span>
              <time class="actor-time" :datetime="p.created_at">{{ timeAgo(p.created_at) }}</time>
            </div>
          </div>
        </header>
        <router-link :to="'/p/' + p.id" class="card-title">{{ p.title }}</router-link>
        <p class="card-body">{{ excerpt(p.content, 220) }}</p>
        <footer class="card-foot">
          <div class="contributors" aria-label="作者">
            <span class="contrib-label">贡献者</span>
            <span class="contrib-avatars" :title="p.user?.username || ''">
              <span class="mini-av">{{ authorInitial(p) }}</span>
            </span>
          </div>
          <div class="reactions" aria-label="互动">
            <span class="rx" title="点赞">♥ {{ p.like_count ?? 0 }}</span>
            <span class="rx" title="浏览">◎ {{ p.view_count ?? 0 }}</span>
          </div>
        </footer>
      </article>
    </main>

    <!-- 右栏：本站动态 / 时间线 -->
    <aside class="gh-col gh-col-right">
      <section class="changelog glass-panel">
        <h2 class="changelog-title">本站动态</h2>
        <p class="changelog-lead">{{ siteName }} · 共 {{ postCount }} 篇公开文章</p>
        <ul class="timeline">
          <li v-for="(item, i) in timelineItems" :key="i" class="timeline-item">
            <span class="timeline-dot" />
            <div class="timeline-body">
              <time class="timeline-when">{{ item.when }}</time>
              <p class="timeline-text">{{ item.text }}</p>
            </div>
          </li>
        </ul>
        <router-link class="changelog-more" to="/about">了解更多 →</router-link>
      </section>
    </aside>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { apiJson, getToken } from "@/api/client";

const route = useRoute();
const router = useRouter();

const q = ref("");
const activeQ = ref("");
const sort = ref("time");
const order = ref("desc");
const posts = ref([]);
const loading = ref(true);
const repoQ = ref("");
const me = ref(null);
const loggedIn = ref(!!getToken());
const siteName = ref("创作空间");
const siteIntro = ref("");
const postCount = ref(0);

const userInitial = computed(() => {
  const u = (me.value?.display_name_effective || me.value?.username || "?").trim();
  return u.slice(0, 1).toUpperCase();
});

const sidebarPosts = computed(() => {
  const list = posts.value;
  const rq = repoQ.value.trim().toLowerCase();
  let out = rq
    ? list.filter((p) => (p.title || "").toLowerCase().includes(rq) || (p.content || "").toLowerCase().includes(rq))
    : list;
  return out.slice(0, 10);
});

const timelineItems = computed(() => {
  const intro = (siteIntro.value || "").trim();
  const lines = intro ? intro.split(/[。；\n]/).map((s) => s.trim()).filter(Boolean).slice(0, 3) : [];
  const base = [
    { when: "今天", text: lines[0] || "欢迎阅读站内的公开文章与更新。" },
    { when: "本周", text: lines[1] || `全站已收录 ${postCount.value} 篇内容。` },
    { when: "常来看看", text: lines[2] || "登录后可发表评论、点赞与创作。" },
  ];
  return base;
});

function syncFromRoute() {
  const rq = route.query;
  q.value = (rq.q && String(rq.q)) || "";
  activeQ.value = q.value;
  if (rq.sort && ["time", "likes", "reads"].includes(String(rq.sort))) sort.value = String(rq.sort);
  if (rq.order && ["asc", "desc"].includes(String(rq.order))) order.value = String(rq.order);
}

watch(() => route.query, syncFromRoute, { deep: true });

async function loadMe() {
  if (getToken()) {
    loggedIn.value = true;
    const r = await apiJson("/me");
    if (r.ok) me.value = r.data;
    return;
  }
  const r = await fetch("/api/me", { credentials: "include" });
  loggedIn.value = r.ok;
  if (r.ok) {
    const j = await r.json().catch(() => ({}));
    me.value = j;
  } else me.value = null;
}

async function loadSite() {
  try {
    const r = await fetch("/api/site");
    const j = await r.json();
    if (j.site_name) siteName.value = j.site_name;
    if (j.site_intro != null) siteIntro.value = j.site_intro;
    if (typeof j.post_count === "number") postCount.value = j.post_count;
  } catch (_) {}
}

async function loadPosts() {
  loading.value = true;
  try {
    let url = `/posts?limit=24&sort=${encodeURIComponent(sort.value)}&order=${encodeURIComponent(order.value)}`;
    if (activeQ.value.trim()) url += "&q=" + encodeURIComponent(activeQ.value.trim());
    const r = await fetch("/api" + url);
    const j = await r.json().catch(() => ({}));
    posts.value = j.posts || [];
  } catch (_) {
    posts.value = [];
  } finally {
    loading.value = false;
  }
}

function applySearch() {
  activeQ.value = q.value;
  router.replace({ query: { ...route.query, q: q.value || undefined, sort: sort.value, order: order.value } });
}

function onSort() {
  router.replace({ query: { ...route.query, q: activeQ.value || undefined, sort: sort.value, order: order.value } });
}

function authorInitial(p) {
  const n = (p.user?.username || "?").trim();
  return n.slice(0, 1).toUpperCase();
}

function excerpt(s, max) {
  const t = (s || "").replace(/\s+/g, " ").trim();
  const runes = [...t];
  if (runes.length <= max) return t || "暂无摘要";
  return runes.slice(0, max).join("") + "…";
}

function timeAgo(iso) {
  if (!iso) return "";
  const t = new Date(iso).getTime();
  const sec = Math.floor((Date.now() - t) / 1000);
  if (sec < 60) return "刚刚";
  if (sec < 3600) return `${Math.floor(sec / 60)} 分钟前`;
  if (sec < 86400) return `${Math.floor(sec / 3600)} 小时前`;
  if (sec < 86400 * 7) return `${Math.floor(sec / 86400)} 天前`;
  return new Date(iso).toLocaleDateString("zh-CN");
}

watch(
  () => [route.query.q, route.query.sort, route.query.order],
  () => {
    syncFromRoute();
    loadPosts();
  },
  { deep: true }
);

onMounted(async () => {
  syncFromRoute();
  await loadMe();
  await loadSite();
  await loadPosts();
});
</script>

<style scoped>
.gh-dashboard {
  display: grid;
  grid-template-columns: minmax(200px, 0.22fr) minmax(0, 1fr) minmax(200px, 0.22fr);
  gap: 1.25rem;
  align-items: start;
  max-width: 1320px;
  margin: 0 auto;
}

@media (max-width: 1100px) {
  .gh-dashboard {
    grid-template-columns: 1fr;
  }
  .gh-col-center {
    order: -1;
  }
}

.gh-col {
  min-width: 0;
}

/* 左栏 */
.gh-col-left {
  padding: 1rem;
}
.sidebar-user {
  margin-bottom: 1.25rem;
  padding-bottom: 1rem;
  border-bottom: 1px solid var(--border);
}
.user-chip {
  display: flex;
  align-items: center;
  gap: 0.65rem;
}
.avatar.sm {
  width: 40px;
  height: 40px;
  border-radius: 50%;
  overflow: hidden;
  background: linear-gradient(145deg, rgba(99, 102, 241, 0.25), rgba(14, 165, 233, 0.2));
  display: grid;
  place-items: center;
  font-size: 0.95rem;
  font-weight: 700;
  color: var(--text);
  flex-shrink: 0;
  text-decoration: none;
}
.avatar.sm img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.user-meta {
  min-width: 0;
}
.user-name {
  display: block;
  font-weight: 600;
  color: var(--text);
  text-decoration: none;
  font-size: 0.92rem;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.user-name:hover {
  color: var(--accent);
}
.user-handle {
  display: block;
  font-size: 0.78rem;
  color: var(--muted);
}
.guest-hint {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.4rem;
}
.guest-title {
  width: 100%;
  margin: 0 0 0.35rem;
  font-size: 0.95rem;
  font-weight: 600;
}
.guest-or {
  font-size: 0.8rem;
  color: var(--muted);
}
.sidebar-section {
  margin-top: 0.5rem;
}
.sidebar-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem;
  margin-bottom: 0.65rem;
}
.sidebar-title {
  margin: 0;
  font-size: 0.82rem;
  font-weight: 600;
  color: var(--muted);
  text-transform: none;
  letter-spacing: 0.02em;
}
.btn-new {
  padding: 0.25rem 0.6rem;
  font-size: 0.78rem;
  font-weight: 600;
  border-radius: 6px;
  border: 1px solid rgba(26, 127, 55, 0.45);
  background: rgba(26, 127, 55, 0.12);
  color: #166534;
  text-decoration: none;
  white-space: nowrap;
}
.btn-new:hover {
  background: rgba(26, 127, 55, 0.2);
  text-decoration: none;
}
.sidebar-search {
  display: flex;
  align-items: center;
  gap: 0.35rem;
  padding: 0.35rem 0.5rem;
  border: 1px solid var(--border);
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.65);
  margin-bottom: 0.75rem;
}
.sidebar-search input {
  flex: 1;
  min-width: 0;
  border: none;
  background: transparent;
  font: inherit;
  font-size: 0.85rem;
}
.sidebar-search input:focus {
  outline: none;
}
.search-ico {
  color: var(--muted);
  font-size: 0.9rem;
}
.repo-list {
  list-style: none;
  margin: 0;
  padding: 0;
}
.repo-list li {
  margin-bottom: 0.35rem;
}
.repo-link {
  display: flex;
  align-items: baseline;
  gap: 0.35rem;
  font-size: 0.85rem;
  color: var(--accent);
  text-decoration: none;
  line-height: 1.35;
}
.repo-link:hover {
  text-decoration: underline;
}
.repo-ico {
  color: var(--muted);
  font-size: 0.65rem;
}
.repo-name {
  overflow: hidden;
  text-overflow: ellipsis;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
}
.sidebar-empty {
  margin: 0;
  font-size: 0.82rem;
  color: var(--muted);
}

/* 中栏 */
.center-hero {
  margin-bottom: 1rem;
}
.gh-home-title {
  margin: 0 0 0.35rem;
  font-size: 1.75rem;
  font-weight: 600;
  letter-spacing: -0.02em;
}
.gh-tagline {
  margin: 0 0 0.85rem;
  color: var(--muted);
  font-size: 0.95rem;
  max-width: 52ch;
}
.quick-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.45rem;
}
.pill {
  display: inline-flex;
  align-items: center;
  padding: 0.35rem 0.75rem;
  font-size: 0.82rem;
  font-weight: 500;
  border-radius: 999px;
  border: 1px solid var(--border);
  background: rgba(255, 255, 255, 0.55);
  color: var(--text);
  text-decoration: none;
  cursor: pointer;
  font: inherit;
  transition: background 0.15s, border-color 0.15s;
}
.pill:hover {
  background: rgba(255, 255, 255, 0.85);
  text-decoration: none;
}
.feed-toolbar {
  padding: 0.75rem 1rem;
  margin-bottom: 1rem;
}
.feed-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  margin-bottom: 0.65rem;
}
.feed-title {
  margin: 0;
  font-size: 1rem;
  font-weight: 600;
}
.feed-controls {
  display: flex;
  gap: 0.35rem;
}
.feed-search {
  display: flex;
  gap: 0.5rem;
  flex-wrap: wrap;
}
.feed-search input {
  flex: 1;
  min-width: 180px;
  padding: 0.45rem 0.75rem;
  border: 1px solid var(--border);
  border-radius: 10px;
  font: inherit;
  background: rgba(255, 255, 255, 0.85);
}
.feed-loading,
.feed-empty {
  padding: 2rem 1rem;
  text-align: center;
  color: var(--muted);
}

.feed-card {
  padding: 1rem 1.15rem;
  margin-bottom: 1rem;
  border: 1px solid var(--border);
  transition: box-shadow 0.2s;
}
.feed-card:hover {
  box-shadow: 0 4px 20px rgba(15, 23, 42, 0.06);
}
.card-top {
  margin-bottom: 0.5rem;
}
.actor {
  display: flex;
  align-items: flex-start;
  gap: 0.5rem;
}
.actor-avatar {
  width: 32px;
  height: 32px;
  border-radius: 50%;
  background: linear-gradient(145deg, rgba(99, 102, 241, 0.2), rgba(14, 165, 233, 0.15));
  display: grid;
  place-items: center;
  font-size: 0.78rem;
  font-weight: 700;
  color: var(--text);
  flex-shrink: 0;
}
.actor-text {
  font-size: 0.82rem;
  color: var(--muted);
  line-height: 1.4;
}
.actor-name {
  font-weight: 600;
  color: var(--text);
}
.actor-action {
  margin: 0 0.2rem;
}
.actor-time {
  display: inline-block;
  margin-left: 0.25rem;
  color: var(--muted);
  font-size: 0.78rem;
}
.card-title {
  display: block;
  font-size: 1.1rem;
  font-weight: 600;
  color: var(--text);
  text-decoration: none;
  margin-bottom: 0.45rem;
  line-height: 1.35;
}
.card-title:hover {
  color: var(--accent);
}
.card-body {
  margin: 0 0 0.85rem;
  font-size: 0.9rem;
  color: var(--muted);
  line-height: 1.5;
  display: -webkit-box;
  -webkit-line-clamp: 4;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
.card-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 0.5rem;
  padding-top: 0.65rem;
  border-top: 1px solid rgba(15, 23, 42, 0.06);
  font-size: 0.78rem;
  color: var(--muted);
}
.contributors {
  display: flex;
  align-items: center;
  gap: 0.4rem;
}
.contrib-label {
  opacity: 0.85;
}
.mini-av {
  display: inline-grid;
  place-items: center;
  width: 24px;
  height: 24px;
  border-radius: 50%;
  background: rgba(37, 99, 235, 0.15);
  font-size: 0.7rem;
  font-weight: 700;
  color: var(--accent);
}
.reactions {
  display: flex;
  gap: 0.75rem;
}
.rx {
  cursor: default;
}

/* 右栏 */
.changelog {
  padding: 1rem 1.1rem;
  position: sticky;
  top: calc(var(--header-h) + 0.5rem);
}
.changelog-title {
  margin: 0 0 0.5rem;
  font-size: 0.95rem;
  font-weight: 600;
}
.changelog-lead {
  margin: 0 0 1rem;
  font-size: 0.82rem;
  color: var(--muted);
  line-height: 1.45;
}
.timeline {
  list-style: none;
  margin: 0;
  padding: 0 0 0 0.5rem;
  border-left: 2px solid rgba(15, 23, 42, 0.08);
}
.timeline-item {
  position: relative;
  padding: 0 0 1rem 0.85rem;
}
.timeline-item:last-child {
  padding-bottom: 0;
}
.timeline-dot {
  position: absolute;
  left: -0.5rem;
  top: 0.35rem;
  width: 8px;
  height: 8px;
  margin-left: -5px;
  border-radius: 50%;
  background: var(--accent);
  border: 2px solid rgba(255, 255, 255, 0.95);
  box-shadow: 0 0 0 1px rgba(15, 23, 42, 0.12);
}
.timeline-when {
  display: block;
  font-size: 0.72rem;
  font-weight: 600;
  color: var(--muted);
  text-transform: uppercase;
  letter-spacing: 0.04em;
  margin-bottom: 0.25rem;
}
.timeline-text {
  margin: 0;
  font-size: 0.84rem;
  color: var(--text);
  line-height: 1.45;
}
.changelog-more {
  display: inline-block;
  margin-top: 1rem;
  font-size: 0.85rem;
  font-weight: 500;
}
.sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip: rect(0, 0, 0, 0);
}
</style>
