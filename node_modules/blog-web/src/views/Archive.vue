<template>
  <div>
    <h1>文章归档</h1>
    <p class="muted">支持搜索与排序（默认按时间）</p>
    <form class="search-row glass-panel" @submit.prevent="apply">
      <input v-model="q" type="search" class="search-input" placeholder="搜索…" />
      <button type="submit" class="btn btn-sm btn-primary">搜索</button>
    </form>
    <SortBar v-model:sort="sort" v-model:order="order" @change="syncRoute" />
    <PostList :q="activeQ" :sort="sort" :order="order" :limit="200" empty-text="暂无公开文章" />
  </div>
</template>

<script setup>
import { ref, onMounted } from "vue";
import { useRoute, useRouter } from "vue-router";
import SortBar from "@/components/SortBar.vue";
import PostList from "@/components/PostList.vue";

const route = useRoute();
const router = useRouter();
const q = ref("");
const activeQ = ref("");
const sort = ref("time");
const order = ref("desc");

onMounted(() => {
  q.value = route.query.q || "";
  activeQ.value = q.value;
  if (route.query.sort) sort.value = route.query.sort;
  if (route.query.order) order.value = route.query.order;
});

function apply() {
  activeQ.value = q.value;
  syncRoute();
}
function syncRoute() {
  router.replace({ query: { q: activeQ.value || undefined, sort: sort.value, order: order.value } });
}
</script>

<style scoped>
h1 {
  margin: 0 0 0.35rem;
}
.muted {
  color: var(--muted);
  margin-bottom: 1rem;
}
.search-row {
  display: flex;
  gap: 0.5rem;
  padding: 0.75rem 1rem;
  margin-bottom: 1rem;
}
.search-input {
  flex: 1;
  min-width: 200px;
  padding: 0.5rem 0.75rem;
  border-radius: 10px;
  border: 1px solid var(--border);
  font: inherit;
}
</style>
