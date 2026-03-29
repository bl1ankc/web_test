<template>
  <div class="glass-panel form-wrap">
    <h1>登录</h1>
    <form @submit.prevent="submit">
      <label>邮箱<input v-model="email" type="email" required autocomplete="email" /></label>
      <label>密码<input v-model="password" type="password" required autocomplete="current-password" /></label>
      <p v-if="msg" class="msg" :class="{ err: err }">{{ msg }}</p>
      <button type="submit" class="btn btn-primary" style="width: 100%" :class="{ 'is-loading': pending }" :disabled="pending">
        登录
      </button>
      <p class="foot"><router-link to="/register">注册账号</router-link></p>
    </form>
  </div>
</template>

<script setup>
import { ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { setToken } from "@/api/client";

const route = useRoute();
const router = useRouter();
const email = ref("");
const password = ref("");
const msg = ref("");
const err = ref(false);
const pending = ref(false);

async function submit() {
  msg.value = "";
  err.value = false;
  pending.value = true;
  try {
    const r = await fetch("/api/login", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      credentials: "include",
      body: JSON.stringify({ email: email.value.trim(), password: password.value }),
    });
    const j = await r.json().catch(() => ({}));
    if (!r.ok) {
      msg.value = j.error || "登录失败";
      err.value = true;
      return;
    }
    setToken(j.token);
    router.replace(route.query.next || "/");
  } catch (_) {
    msg.value = "网络错误";
    err.value = true;
  } finally {
    pending.value = false;
  }
}
</script>

<style scoped>
.form-wrap {
  max-width: 400px;
  margin: 2rem auto;
  padding: 1.75rem;
}
label {
  display: block;
  margin-bottom: 1rem;
}
input {
  width: 100%;
  margin-top: 0.35rem;
  padding: 0.5rem 0.65rem;
  border-radius: 10px;
  border: 1px solid var(--border);
  font: inherit;
}
.msg {
  font-size: 0.9rem;
}
.msg.err {
  color: #b91c1c;
}
.foot {
  text-align: center;
  margin-top: 1rem;
}
</style>
