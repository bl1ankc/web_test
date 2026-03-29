<template>
  <div class="profile-page">
    <section class="cover" :style="coverStyle">
      <div class="cover-inner">
        <button v-if="me" type="button" class="cover-edit ghost" @click="openEditCover">
          <span class="icon">✎</span>
          设置封面
        </button>
      </div>
      <input ref="coverInputRef" type="file" accept="image/*" class="hidden" @change="onCoverFile" />
    </section>

    <div class="profile-head glass-panel">
      <div class="avatar-wrap">
        <div class="avatar">
          <img v-if="me?.avatar_url" :src="me.avatar_url" alt="" />
          <span v-else class="avatar-fallback">{{ avatarLetter }}</span>
        </div>
        <button v-if="me" type="button" class="avatar-edit" aria-label="编辑头像" @click="openEditAvatar" />
        <input ref="avatarInputRef" type="file" accept="image/*" class="hidden" @change="onAvatarFile" />
      </div>
      <div class="head-main">
        <h1 class="display-name">{{ displayEffective }}</h1>
        <p class="meta-line">
          <span v-if="me?.username" class="username">@{{ me.username }}</span>
          <span v-if="me?.age" class="dot">·</span>
          <span v-if="me?.age">{{ me.age }} 岁</span>
        </p>
        <p v-if="me?.github" class="sub">
          <a :href="githubHref" target="_blank" rel="noopener">{{ me.github }}</a>
        </p>
        <p v-if="me?.website" class="sub">
          <a :href="me.website" target="_blank" rel="noopener">{{ me.website }}</a>
        </p>
      </div>
      <div class="head-actions">
        <button type="button" class="btn btn-primary" @click="editOpen = true">编辑资料</button>
      </div>
    </div>

    <nav class="tabs" aria-label="个人页标签">
      <button type="button" class="tab" :class="{ on: tab === 'home' }" @click="tab = 'home'">主页</button>
      <button type="button" class="tab" :class="{ on: tab === 'drafts' }" @click="tab = 'drafts'">我的文章</button>
    </nav>

    <div v-if="tab === 'home'" class="grid-gh">
      <aside class="col-left">
        <section class="block glass-panel">
          <h2 class="block-title">文章</h2>
          <form class="search-mini" @submit.prevent="applyBlogQ">
            <input v-model="blogQ" type="search" placeholder="查找文章…" aria-label="查找文章" />
            <button type="submit" class="btn btn-sm btn-primary">搜索</button>
          </form>
          <p v-if="!filteredPosts.length" class="empty">暂无公开文章</p>
          <ul v-else class="repo-list">
            <li v-for="p in filteredPosts" :key="p.id" class="repo-item">
              <router-link :to="'/p/' + p.id" class="repo-title">{{ p.title }}</router-link>
              <p class="repo-desc">{{ p.excerpt || "暂无摘要" }}</p>
              <div class="repo-footer">
                <span class="author">{{ p.author_name }}</span>
                <span class="stats">{{ p.like_count || 0 }} 赞 · {{ p.view_count || 0 }} 浏览</span>
              </div>
            </li>
          </ul>
        </section>
      </aside>
      <aside class="col-right">
        <section class="block glass-panel">
          <h2 class="block-title">热门</h2>
          <p v-if="!trending.length" class="empty">暂无数据</p>
          <ol v-else class="trend-list">
            <li v-for="(p, i) in trending" :key="p.id">
              <span class="idx">{{ i + 1 }}</span>
              <router-link :to="'/p/' + p.id" class="trend-link">{{ p.title }}</router-link>
              <span class="trend-meta">{{ p.like_count || 0 }} 赞</span>
            </li>
          </ol>
        </section>
      </aside>
    </div>

    <section v-if="tab === 'drafts'" class="drafts glass-panel">
      <h2 class="block-title">全部文章（含草稿）</h2>
      <ul class="draft-ul">
        <li v-for="p in myPosts" :key="'d' + p.id" class="draft-row">
          <div>
            <router-link :to="'/p/' + p.id">{{ p.title }}</router-link>
            <span class="badge" :class="p.published ? 'pub' : 'draft'">{{ p.published ? "已发布" : "草稿" }}</span>
          </div>
          <div class="actions">
            <router-link class="btn btn-sm" :to="'/write?id=' + p.id">编辑</router-link>
            <button type="button" class="btn btn-sm" @click="del(p.id)">删除</button>
          </div>
        </li>
      </ul>
    </section>

    <!-- 编辑资料 -->
    <Teleport to="body">
      <div v-if="editOpen" class="modal-backdrop" @click.self="editOpen = false">
        <div class="modal glass-panel" role="dialog" aria-labelledby="edit-title">
          <header class="modal-head">
            <h2 id="edit-title">编辑个人资料</h2>
            <button type="button" class="modal-close" aria-label="关闭" @click="editOpen = false">×</button>
          </header>
          <div class="modal-cover" :style="modalCoverStyle" @click="openEditCover">
            <span class="ghost"><span class="icon">✎</span> 设置封面</span>
          </div>
          <div class="modal-body">
            <div class="field-row">
              <label>个人头像</label>
              <div class="avatar-edit-lg" @click="openEditAvatar">
                <img v-if="form.avatar_url" :src="form.avatar_url" alt="" />
                <span v-else class="ph">无</span>
                <span class="pen">✎</span>
              </div>
            </div>
            <div class="field-row">
              <label>昵称</label>
              <div class="input-with-hint">
                <input v-model="form.display_name" maxlength="15" type="text" />
                <span class="hint">{{ (form.display_name || "").length }}/15</span>
              </div>
              <p v-if="!me?.can_change_display_name" class="field-hint warn">
                一周内已修改过昵称，下次可改：{{ nextNameChange }}
              </p>
              <button
                type="button"
                class="btn btn-sm btn-primary"
                :disabled="!me?.can_change_display_name"
                @click="saveDisplayName"
              >
                保存昵称
              </button>
            </div>
            <div class="field-row">
              <label>自我介绍</label>
              <textarea v-model="form.bio" rows="4" placeholder="介绍一下自己…" />
            </div>
            <div class="field-row">
              <label>个人网站</label>
              <input v-model="form.website" type="url" placeholder="https://" />
            </div>
            <div class="field-row">
              <label>邮箱</label>
              <input :value="me?.email" type="email" readonly class="readonly" />
            </div>
            <div class="field-row inline">
              <input v-model="newEmail" type="email" placeholder="新邮箱" />
              <button type="button" class="btn btn-sm" @click="requestEmailChange">发送验证邮件</button>
            </div>
            <p v-if="emailMsg" class="field-hint">{{ emailMsg }}</p>
            <div class="field-row">
              <label>手机号</label>
              <input v-model="form.phone" type="tel" maxlength="32" />
            </div>
            <div class="field-row">
              <label>GitHub</label>
              <input v-model="form.github" maxlength="128" placeholder="用户名或链接" />
            </div>
            <div class="field-row">
              <label>年龄</label>
              <input v-model.number="form.age" type="number" min="0" max="130" />
            </div>
            <div class="modal-actions">
              <button type="button" class="btn" @click="editOpen = false">取消</button>
              <button type="button" class="btn btn-primary" @click="saveProfile">保存</button>
            </div>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from "vue";
import { apiJson, uploadFile } from "@/api/client";

const me = ref(null);
const publicPosts = ref([]);
const myPosts = ref([]);
const trending = ref([]);
const blogQ = ref("");
const activeBlogQ = ref("");
const tab = ref("home");
const editOpen = ref(false);
const coverInputRef = ref(null);
const avatarInputRef = ref(null);
const newEmail = ref("");
const emailMsg = ref("");

const form = ref({
  display_name: "",
  bio: "",
  website: "",
  phone: "",
  github: "",
  age: 0,
  avatar_url: "",
  cover_url: "",
});

const displayEffective = computed(() => {
  const m = me.value;
  if (!m) return "加载中…";
  return m.display_name_effective || m.display_name || m.username || "用户";
});

const avatarLetter = computed(() => {
  const s = (me.value?.display_name_effective || me.value?.username || "?").trim();
  return s.slice(0, 1).toUpperCase();
});

const coverStyle = computed(() => {
  const url = me.value?.cover_url;
  if (!url) return {};
  return { backgroundImage: `linear-gradient(rgba(15,23,42,0.15),rgba(15,23,42,0.15)), url(${JSON.stringify(url)})` };
});

const modalCoverStyle = computed(() => {
  const url = form.value.cover_url || me.value?.cover_url;
  if (!url) return {};
  return { backgroundImage: `url(${JSON.stringify(url)})` };
});

const githubHref = computed(() => {
  const g = (me.value?.github || "").trim();
  if (!g) return "#";
  if (g.startsWith("http")) return g;
  return "https://github.com/" + g.replace(/^\/+/, "");
});

const filteredPosts = computed(() => {
  const q = activeBlogQ.value.trim().toLowerCase();
  if (!q) return publicPosts.value;
  return publicPosts.value.filter((p) => (p.title || "").toLowerCase().includes(q) || (p.excerpt || "").toLowerCase().includes(q));
});

const nextNameChange = computed(() => {
  const t = me.value?.next_display_name_change_at;
  if (!t) return "";
  try {
    return new Date(t).toLocaleString("zh-CN");
  } catch {
    return "";
  }
});

watch(editOpen, (open) => {
  if (open && me.value) {
    form.value = {
      display_name: me.value.display_name || "",
      bio: me.value.bio || "",
      website: me.value.website || "",
      phone: me.value.phone || "",
      github: me.value.github || "",
      age: me.value.age || 0,
      avatar_url: me.value.avatar_url || "",
      cover_url: me.value.cover_url || "",
    };
    newEmail.value = "";
    emailMsg.value = "";
  }
});

async function load() {
  const m = await apiJson("/me");
  if (!m.ok) return;
  me.value = m.data;
  if (me.value?.id) {
    const pub = await apiJson("/users/" + me.value.id + "/profile");
    if (pub.ok) publicPosts.value = pub.data.posts || [];
  }
  const mine = await apiJson("/my/posts");
  if (mine.ok) myPosts.value = mine.data.posts || [];
  const tr = await fetch("/api/posts?limit=8&sort=likes&order=desc");
  const tj = await tr.json().catch(() => ({}));
  trending.value = tj.posts || [];
}

function applyBlogQ() {
  activeBlogQ.value = blogQ.value;
}

function openEditCover() {
  coverInputRef.value?.click();
}
function openEditAvatar() {
  avatarInputRef.value?.click();
}

async function onCoverFile(e) {
  const f = e.target.files?.[0];
  e.target.value = "";
  if (!f) return;
  const up = await uploadFile(f, "cover");
  if (!up.ok || !up.data?.url) {
    alert(up.data?.error || "上传失败");
    return;
  }
  const r = await apiJson("/profile", {
    method: "PUT",
    body: JSON.stringify({ cover_url: up.data.url }),
  });
  if (r.ok) {
    me.value = r.data;
    form.value.cover_url = r.data.cover_url;
  } else alert(r.data?.error || "保存失败");
}

async function onAvatarFile(e) {
  const f = e.target.files?.[0];
  e.target.value = "";
  if (!f) return;
  const up = await uploadFile(f, "avatar");
  if (!up.ok || !up.data?.url) {
    alert(up.data?.error || "上传失败");
    return;
  }
  const r = await apiJson("/profile", {
    method: "PUT",
    body: JSON.stringify({ avatar_url: up.data.url }),
  });
  if (r.ok) {
    me.value = r.data;
    form.value.avatar_url = r.data.avatar_url;
  } else alert(r.data?.error || "保存失败");
}

async function saveDisplayName() {
  const r = await apiJson("/profile/display-name", {
    method: "PATCH",
    body: JSON.stringify({ display_name: form.value.display_name.trim() }),
  });
  if (r.ok) me.value = r.data;
  else alert(r.data?.error || "保存失败");
}

async function saveProfile() {
  const body = {
    bio: form.value.bio,
    website: form.value.website,
    phone: form.value.phone,
    github: form.value.github,
    age: Number(form.value.age) || 0,
    avatar_url: form.value.avatar_url,
    cover_url: form.value.cover_url,
  };
  const r = await apiJson("/profile", { method: "PUT", body: JSON.stringify(body) });
  if (r.ok) {
    me.value = r.data;
    editOpen.value = false;
    load();
  } else alert(r.data?.error || "保存失败");
}

async function requestEmailChange() {
  emailMsg.value = "";
  const em = newEmail.value.trim();
  if (!em) {
    emailMsg.value = "请填写新邮箱";
    return;
  }
  const r = await apiJson("/profile/email/request", {
    method: "POST",
    body: JSON.stringify({ new_email: em }),
  });
  emailMsg.value = r.data?.message || r.data?.error || (r.ok ? "已发送" : "失败");
}

async function del(id) {
  if (!confirm("确定删除？")) return;
  const { ok } = await apiJson("/posts/" + id, { method: "DELETE" });
  if (ok) load();
}

onMounted(load);
</script>

<style scoped>
.profile-page {
  max-width: 1180px;
  margin: 0 auto;
}
.cover {
  min-height: 160px;
  border-radius: var(--radius-lg);
  background: linear-gradient(120deg, #e2e8f0, #f1f5f9);
  background-size: cover;
  background-position: center;
  position: relative;
  margin-bottom: 0.5rem;
}
.cover-inner {
  min-height: 160px;
  display: grid;
  place-items: center;
}
.cover-edit {
  border: 1px dashed rgba(15, 23, 42, 0.25);
  background: rgba(255, 255, 255, 0.5);
  padding: 0.5rem 1rem;
  border-radius: 10px;
  cursor: pointer;
  font: inherit;
  color: var(--muted);
}
.hidden {
  position: absolute;
  width: 0;
  height: 0;
  opacity: 0;
  pointer-events: none;
}
.profile-head {
  display: flex;
  flex-wrap: wrap;
  gap: 1rem;
  padding: 1rem 1.25rem 1.25rem;
  align-items: flex-start;
  margin-top: -48px;
  position: relative;
  z-index: 2;
}
.avatar-wrap {
  position: relative;
  flex-shrink: 0;
}
.avatar {
  width: 112px;
  height: 112px;
  border-radius: 50%;
  border: 4px solid rgba(255, 255, 255, 0.95);
  overflow: hidden;
  background: linear-gradient(145deg, rgba(99, 102, 241, 0.2), rgba(14, 165, 233, 0.15));
  display: grid;
  place-items: center;
}
.avatar img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.avatar-fallback {
  font-size: 2rem;
  font-weight: 800;
  color: var(--text);
}
.avatar-edit {
  position: absolute;
  right: 0;
  bottom: 0;
  width: 32px;
  height: 32px;
  border-radius: 50%;
  border: 2px solid #fff;
  background: rgba(15, 23, 42, 0.65);
  cursor: pointer;
}
.head-main {
  flex: 1;
  min-width: 200px;
  padding-top: 0.5rem;
}
.display-name {
  margin: 0 0 0.25rem;
  font-size: 1.65rem;
}
.meta-line,
.sub {
  margin: 0.15rem 0;
  color: var(--muted);
  font-size: 0.92rem;
}
.username {
  color: var(--muted);
}
.dot {
  margin: 0 0.25rem;
}
.head-actions {
  margin-left: auto;
  padding-top: 0.5rem;
}
.tabs {
  display: flex;
  gap: 0.5rem;
  border-bottom: 1px solid var(--border);
  margin: 1rem 0;
}
.tab {
  background: none;
  border: none;
  font: inherit;
  padding: 0.5rem 0.75rem;
  cursor: pointer;
  color: var(--muted);
  border-bottom: 2px solid transparent;
  margin-bottom: -1px;
}
.tab.on {
  color: var(--accent);
  border-bottom-color: var(--accent);
  font-weight: 600;
}
.grid-gh {
  display: grid;
  grid-template-columns: 1fr 320px;
  gap: 1.25rem;
  align-items: start;
}
@media (max-width: 900px) {
  .grid-gh {
    grid-template-columns: 1fr;
  }
}
.block {
  padding: 1rem 1.1rem;
}
.block-title {
  margin: 0 0 0.75rem;
  font-size: 1rem;
}
.search-mini {
  display: flex;
  gap: 0.5rem;
  margin-bottom: 1rem;
}
.search-mini input {
  flex: 1;
  min-width: 0;
  padding: 0.45rem 0.65rem;
  border: 1px solid var(--border);
  border-radius: 8px;
  font: inherit;
}
.repo-list {
  list-style: none;
  margin: 0;
  padding: 0;
}
.repo-item {
  padding: 0.85rem 0;
  border-top: 1px solid var(--border);
}
.repo-item:first-child {
  border-top: none;
  padding-top: 0;
}
.repo-title {
  font-weight: 600;
  color: var(--accent);
  text-decoration: none;
}
.repo-title:hover {
  text-decoration: underline;
}
.repo-desc {
  margin: 0.35rem 0 0.5rem;
  font-size: 0.88rem;
  color: var(--muted);
  line-height: 1.45;
  display: -webkit-box;
  -webkit-line-clamp: 3;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
.repo-footer {
  display: flex;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 0.35rem;
  font-size: 0.78rem;
  color: var(--muted);
}
.trend-list {
  list-style: none;
  margin: 0;
  padding: 0;
}
.trend-list li {
  display: flex;
  align-items: baseline;
  gap: 0.5rem;
  padding: 0.45rem 0;
  border-bottom: 1px solid var(--border);
  font-size: 0.9rem;
}
.idx {
  width: 1.25rem;
  color: var(--muted);
  font-variant-numeric: tabular-nums;
}
.trend-link {
  flex: 1;
  min-width: 0;
  color: var(--text);
  text-decoration: none;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.trend-link:hover {
  color: var(--accent);
}
.trend-meta {
  font-size: 0.78rem;
  color: var(--muted);
}
.empty {
  color: var(--muted);
  font-size: 0.9rem;
}
.drafts {
  padding: 1rem;
  margin-top: 1rem;
}
.draft-ul {
  list-style: none;
  margin: 0;
  padding: 0;
}
.draft-row {
  display: flex;
  justify-content: space-between;
  gap: 1rem;
  padding: 0.65rem 0;
  border-bottom: 1px solid var(--border);
  align-items: center;
}
.badge {
  margin-left: 0.45rem;
  font-size: 0.72rem;
  padding: 0.1rem 0.4rem;
  border-radius: 999px;
}
.badge.pub {
  background: rgba(34, 197, 94, 0.15);
  color: #15803d;
}
.badge.draft {
  background: rgba(234, 179, 8, 0.2);
  color: #a16207;
}
.actions {
  display: flex;
  gap: 0.35rem;
}

/* modal */
.modal-backdrop {
  position: fixed;
  inset: 0;
  background: rgba(15, 23, 42, 0.45);
  z-index: 300;
  display: grid;
  place-items: center;
  padding: 1rem;
}
.modal {
  width: min(520px, 100%);
  max-height: 92vh;
  overflow: auto;
  border-radius: var(--radius-lg);
  padding: 0;
}
.modal-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0.85rem 1rem;
  border-bottom: 1px solid var(--border);
}
.modal-head h2 {
  margin: 0;
  font-size: 1.1rem;
}
.modal-close {
  border: none;
  background: none;
  font-size: 1.5rem;
  line-height: 1;
  cursor: pointer;
  color: var(--muted);
}
.modal-cover {
  min-height: 120px;
  background: #e2e8f0 center/cover;
  display: grid;
  place-items: center;
  cursor: pointer;
}
.modal-body {
  padding: 1rem 1.1rem 1.25rem;
}
.field-row {
  margin-bottom: 1rem;
}
.field-row label {
  display: block;
  font-size: 0.85rem;
  color: var(--muted);
  margin-bottom: 0.35rem;
}
.field-row input,
.field-row textarea {
  width: 100%;
  padding: 0.5rem 0.65rem;
  border: 1px solid var(--border);
  border-radius: 8px;
  font: inherit;
}
.field-row textarea {
  resize: vertical;
}
.readonly {
  background: rgba(15, 23, 42, 0.04);
}
.field-row.inline {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  align-items: center;
}
.field-row.inline input {
  flex: 1;
  min-width: 160px;
}
.field-hint {
  font-size: 0.82rem;
  color: var(--muted);
  margin: 0.25rem 0 0;
}
.field-hint.warn {
  color: #a16207;
}
.input-with-hint {
  position: relative;
}
.input-with-hint .hint {
  position: absolute;
  right: 0.5rem;
  top: 50%;
  transform: translateY(-50%);
  font-size: 0.75rem;
  color: var(--muted);
}
.avatar-edit-lg {
  width: 88px;
  height: 88px;
  border-radius: 50%;
  background: #e2e8f0;
  position: relative;
  cursor: pointer;
  overflow: hidden;
  display: grid;
  place-items: center;
}
.avatar-edit-lg img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.avatar-edit-lg .ph {
  color: var(--muted);
  font-size: 0.85rem;
}
.avatar-edit-lg .pen {
  position: absolute;
  right: 4px;
  bottom: 4px;
  width: 26px;
  height: 26px;
  border-radius: 50%;
  background: rgba(15, 23, 42, 0.7);
  color: #fff;
  display: grid;
  place-items: center;
  font-size: 0.75rem;
}
.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 0.5rem;
  margin-top: 1rem;
}
</style>
