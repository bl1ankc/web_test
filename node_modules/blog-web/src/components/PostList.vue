<template>
  <div>
    <div v-if="loading" class="empty-state is-loading">加载中…</div>
    <div v-else-if="!posts.length" class="empty-state">{{ emptyText }}</div>
    <div v-else class="card-grid">
      <router-link
        v-for="p in posts"
        :key="p.id"
        :to="'/p/' + p.id"
        class="post-card glass-panel lift-hover"
        role="article"
      >
        <div class="post-card-thumb" aria-hidden="true" />
        <div class="post-card-body">
          <h3 class="post-card-title">{{ p.title }}</h3>
          <p class="post-card-meta">
            {{ p.user?.username || "作者" }} · {{ formatDate(p.created_at) }}
            <span class="stats"> · {{ p.view_count || 0 }} 阅 · {{ p.like_count || 0 }} 赞</span>
          </p>
        </div>
      </router-link>
    </div>
  </div>
</template>

<script setup>
import { ref, watch, onMounted } from "vue";

const props = defineProps({
  q: { type: String, default: "" },
  sort: { type: String, default: "time" },
  order: { type: String, default: "desc" },
  limit: { type: Number, default: 12 },
  emptyText: { type: String, default: "暂无文章" },
});

const posts = ref([]);
const loading = ref(true);

function formatDate(s) {
  if (!s) return "";
  return new Date(s).toLocaleDateString("zh-CN");
}

async function load() {
  loading.value = true;
  try {
    let url = `/posts?limit=${props.limit}&sort=${encodeURIComponent(props.sort)}&order=${encodeURIComponent(props.order)}`;
    if (props.q && props.q.trim()) url += "&q=" + encodeURIComponent(props.q.trim());
    const r = await fetch("/api" + url);
    const j = await r.json();
    posts.value = j.posts || [];
  } catch (_) {
    posts.value = [];
  } finally {
    loading.value = false;
  }
}

watch(
  () => [props.q, props.sort, props.order],
  () => load(),
  { deep: true }
);

onMounted(load);
</script>

<style scoped>
.card-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
  gap: 1rem;
}
.post-card {
  display: flex;
  flex-direction: column;
  height: 100%;
  text-decoration: none;
  color: inherit;
  overflow: hidden;
  padding: 0;
}
.post-card:hover {
  text-decoration: none;
}
.post-card-thumb {
  height: 120px;
  background: linear-gradient(145deg, rgba(99, 102, 241, 0.15), rgba(14, 165, 233, 0.12));
  border-bottom: 1px solid var(--border);
}
.post-card-body {
  padding: 1rem 1.1rem 1.15rem;
  flex: 1;
  display: flex;
  flex-direction: column;
}
.post-card-title {
  margin: 0 0 0.4rem;
  font-size: 1rem;
  font-weight: 600;
  line-height: 1.35;
  color: var(--text);
}
.post-card-meta {
  margin-top: auto;
  font-size: 0.8rem;
  color: var(--muted);
}
.stats {
  opacity: 0.85;
}
</style>
