<template>
  <div class="wrap glass-panel">
    <h1>邮箱验证</h1>
    <p v-if="loading" class="muted">处理中…</p>
    <p v-else-if="ok" class="ok">邮箱已更新成功，正在跳转个人主页…</p>
    <p v-else class="err">{{ message }}</p>
    <router-link v-if="!loading && !ok" to="/profile" class="btn btn-sm btn-primary">返回个人主页</router-link>
  </div>
</template>

<script setup>
import { ref, onMounted } from "vue";
import { useRoute, useRouter } from "vue-router";
import { apiJson } from "@/api/client";

const route = useRoute();
const router = useRouter();
const loading = ref(true);
const ok = ref(false);
const message = ref("");

onMounted(async () => {
  const token = route.query.token;
  if (!token || typeof token !== "string") {
    loading.value = false;
    message.value = "链接无效";
    return;
  }
  const r = await apiJson("/profile/email/verify?token=" + encodeURIComponent(token));
  loading.value = false;
  if (r.ok && r.data?.ok) {
    ok.value = true;
    setTimeout(() => router.replace("/profile"), 1200);
  } else {
    message.value = r.data?.error || "验证失败";
  }
});
</script>

<style scoped>
.wrap {
  max-width: 480px;
  margin: 2rem auto;
  padding: 1.5rem;
}
.muted {
  color: var(--muted);
}
.ok {
  color: #15803d;
}
.err {
  color: #b91c1c;
}
</style>
