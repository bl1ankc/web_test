<template>
  <div class="glass-panel form-wrap">
    <h1>注册</h1>
    <form @submit.prevent="submit">
      <label>用户名<input v-model="username" required minlength="2" autocomplete="username" /></label>
      <label>邮箱<input v-model="email" type="email" required autocomplete="email" /></label>
      <label>密码<input v-model="password" type="password" required minlength="8" autocomplete="new-password" /></label>
      <p v-if="msg" class="msg" :class="{ err: err }">{{ msg }}</p>
      <button type="submit" class="btn btn-primary" style="width: 100%" :class="{ 'is-loading': pending }" :disabled="pending">
        注册
      </button>
      <p class="foot"><router-link to="/login">已有账号</router-link></p>
    </form>
  </div>
</template>

<script setup>
import { ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { setToken } from "@/api/client";

const route = useRoute();
const router = useRouter();
const username = ref("");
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
    const r = await fetch("/api/register", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      credentials: "include",
      body: JSON.stringify({
        username: username.value.trim(),
        email: email.value.trim(),
        password: password.value,
      }),
    });
    const j = await r.json().catch(() => ({}));
    if (!r.ok) {
      msg.value = j.error || "注册失败";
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
.msg.err {
  color: #b91c1c;
}
.foot {
  text-align: center;
  margin-top: 1rem;
}
</style>
