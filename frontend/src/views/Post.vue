<template>
  <div v-if="loading" class="empty-state is-loading">加载中…</div>
  <div v-else-if="err" class="empty-state">{{ err }}</div>
  <article v-else class="article-read glass-panel">
    <header class="article-head">
      <h1 class="title">{{ post.title }}</h1>
      <div class="meta">
        <span v-if="!post.published" class="badge">草稿</span>
        <span>{{ stats.chars }}字</span>
        <span class="dot">·</span>
        <span>约 {{ stats.min }} 分钟阅读</span>
        <span class="dot">·</span>
        <span>{{ formatDate(post.created_at) }}</span>
        <span class="dot">·</span>
        <span>{{ post.user?.username || "作者" }}</span>
        <span class="dot">·</span>
        <span>{{ post.view_count || 0 }} 阅</span>
        <span class="dot">·</span>
        <span>{{ post.like_count || 0 }} 赞</span>
        <span class="dot">·</span>
        <span>{{ post.comment_count || 0 }} 评</span>
      </div>
      <p v-if="owner" class="owner-actions">
        <router-link class="btn btn-sm btn-primary" :to="'/write?id=' + post.id">编辑</router-link>
      </p>
    </header>
    <div class="body md" v-html="htmlContent" />

    <section class="engage glass-panel">
      <div class="like-row">
        <button
          type="button"
          class="btn like-btn"
          :class="{ active: liked }"
          :disabled="likePending"
          @click="toggleLike"
        >
          {{ liked ? "已赞" : "点赞" }}
        </button>
        <span class="hint" v-if="!token">登录后可点赞与评论</span>
      </div>

      <h3 class="cmt-title">评论</h3>
      <ul class="cmt-list">
        <li v-for="c in comments" :key="c.id" class="cmt-item">
          <strong>{{ c.user?.username || "用户" }}</strong>
          <time>{{ formatDateTime(c.created_at) }}</time>
          <p>{{ c.content }}</p>
        </li>
      </ul>
      <form v-if="token" class="cmt-form" @submit.prevent="submitComment">
        <textarea v-model="commentText" rows="3" placeholder="写下你的看法…" maxlength="8000" />
        <button type="submit" class="btn btn-sm btn-primary" :class="{ 'is-loading': cmtPending }" :disabled="cmtPending">
          发送
        </button>
      </form>
    </section>

    <footer class="foot">
      <p><strong>文章链接：</strong><a :href="permalink">{{ permalink }}</a></p>
      <p v-if="post.updated_at"><strong>最近修改：</strong>{{ formatDateTime(post.updated_at) }}</p>
    </footer>
  </article>
</template>

<script setup>
import { ref, computed, watch, onMounted } from "vue";
import { useRoute } from "vue-router";
import { marked } from "marked";
import DOMPurify from "dompurify";
import { api, apiJson, getToken } from "@/api/client";

const route = useRoute();
const loading = ref(true);
const err = ref("");
const post = ref({});
const liked = ref(false);
const comments = ref([]);
const commentText = ref("");
const likePending = ref(false);
const cmtPending = ref(false);
const token = computed(() => getToken());

const htmlContent = computed(() => {
  const raw = marked.parse(post.value.content || "", { async: false });
  return DOMPurify.sanitize(raw);
});

const stats = computed(() => {
  const t = post.value.content || "";
  const chars = t.length;
  return { chars, min: Math.max(1, Math.ceil(chars / 500)) };
});

const owner = ref(false);
const permalink = computed(() => (typeof window !== "undefined" ? window.location.href.split("?")[0] : ""));

async function load() {
  loading.value = true;
  err.value = "";
  const id = route.params.id;
  try {
    await fetch("/api/posts/" + id + "/view", { method: "POST", credentials: "include" });
    const { ok, data } = await apiJson("/posts/" + id);
    if (!ok) {
      err.value = data.error || "加载失败";
      return;
    }
    post.value = data;
    liked.value = !!data.liked_by_me;
    const me = await apiJson("/me");
    owner.value = !!(me.ok && me.data?.id === data.user_id);
    const cr = await fetch("/api/posts/" + id + "/comments");
    const cj = await cr.json();
    comments.value = cj.comments || [];
  } catch (e) {
    err.value = "网络错误";
  } finally {
    loading.value = false;
  }
}

watch(() => route.params.id, load);

onMounted(load);

function formatDate(s) {
  if (!s) return "";
  return new Date(s).toLocaleDateString("zh-CN", { year: "numeric", month: "long", day: "numeric" });
}
function formatDateTime(s) {
  if (!s) return "";
  return new Date(s).toLocaleString("zh-CN");
}

async function toggleLike() {
  if (!getToken()) {
    window.location.href = "/login?next=" + encodeURIComponent(route.fullPath);
    return;
  }
  likePending.value = true;
  try {
    const { ok, data } = await apiJson("/posts/" + route.params.id + "/like", { method: "POST" });
    if (ok) {
      liked.value = data.liked;
      post.value.like_count = data.like_count;
    }
  } finally {
    likePending.value = false;
  }
}

async function submitComment() {
  const t = commentText.value.trim();
  if (!t) return;
  cmtPending.value = true;
  try {
    const { ok, data } = await apiJson("/posts/" + route.params.id + "/comments", {
      method: "POST",
      body: JSON.stringify({ content: t }),
    });
    if (ok) {
      comments.value.push(data);
      post.value.comment_count = (post.value.comment_count || 0) + 1;
      commentText.value = "";
    }
  } finally {
    cmtPending.value = false;
  }
}
</script>

<style scoped>
.article-read {
  max-width: 760px;
  margin: 0 auto;
  padding: 1.5rem 1.5rem 2rem;
}
.article-head {
  margin-bottom: 1.25rem;
  padding-bottom: 1rem;
  border-bottom: 1px solid var(--border);
}
.title {
  margin: 0 0 0.75rem;
  font-size: clamp(1.5rem, 4vw, 2rem);
  font-weight: 800;
  letter-spacing: -0.02em;
}
.meta {
  display: flex;
  flex-wrap: wrap;
  gap: 0.35rem 0.5rem;
  font-size: 0.88rem;
  color: var(--muted);
  align-items: center;
}
.dot {
  opacity: 0.4;
}
.badge {
  padding: 0.1rem 0.45rem;
  font-size: 0.7rem;
  font-weight: 700;
  border-radius: 6px;
  background: var(--accent-soft);
  color: var(--accent);
}
.body.md {
  line-height: 1.75;
  font-size: 1.02rem;
}
.body :deep(pre) {
  padding: 0.85rem;
  overflow: auto;
  border-radius: 10px;
  background: rgba(15, 23, 42, 0.04);
  border: 1px solid var(--border);
}
.body :deep(blockquote) {
  margin: 1em 0;
  padding-left: 1rem;
  border-left: 3px solid var(--accent);
  color: var(--muted);
}

.engage {
  margin-top: 2rem;
  padding: 1rem 1.25rem;
}
.like-row {
  display: flex;
  align-items: center;
  gap: 1rem;
  margin-bottom: 1rem;
}
.like-btn.active {
  background: var(--accent-soft);
  border-color: rgba(37, 99, 235, 0.4);
}
.hint {
  font-size: 0.85rem;
  color: var(--muted);
}
.cmt-title {
  margin: 0 0 0.75rem;
  font-size: 1rem;
}
.cmt-list {
  list-style: none;
  margin: 0 0 1rem;
  padding: 0;
}
.cmt-item {
  padding: 0.65rem 0;
  border-bottom: 1px solid var(--border);
  font-size: 0.92rem;
}
.cmt-item time {
  margin-left: 0.5rem;
  font-size: 0.8rem;
  color: var(--muted);
}
.cmt-item p {
  margin: 0.35rem 0 0;
  white-space: pre-wrap;
}
.cmt-form textarea {
  width: 100%;
  margin-bottom: 0.5rem;
  padding: 0.5rem 0.65rem;
  border-radius: 10px;
  border: 1px solid var(--border);
  font: inherit;
  resize: vertical;
}
.foot {
  margin-top: 2rem;
  padding-top: 1rem;
  font-size: 0.88rem;
  color: var(--muted);
  word-break: break-all;
}
</style>
