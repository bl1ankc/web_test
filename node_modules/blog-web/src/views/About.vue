<template>
  <article class="glass-panel about">
    <h1>关于</h1>
    <p>{{ intro }}</p>
    <p>联系：<a :href="'mailto:' + email">{{ email }}</a></p>
    <p>技术栈：Go + Gin、SQLite、Vue 3 + Vite；支持 Markdown、点赞与评论。</p>
    <p>文章列表请使用 <router-link to="/">首页</router-link> 浏览与排序。</p>

    <section id="links" class="about-section" tabindex="-1">
      <h2>友情链接</h2>
      <p class="muted">示例链接，可在后台或配置中扩展。</p>
      <a
        class="link-card lift-hover"
        href="https://blog.rainiar.top/"
        target="_blank"
        rel="noopener noreferrer"
      >
        <strong>寒夏摸鱼站</strong>
        <span>参考排版的个人博客</span>
      </a>
      <router-link class="link-card lift-hover" to="/">
        <strong>本站首页</strong>
        <span>返回首页</span>
      </router-link>
    </section>

    <section id="guestbook" class="about-section" tabindex="-1">
      <h2>留言</h2>
      <p>
        在
        <a href="/chat">留言板</a>
        与站长交流（需登录）。
      </p>
    </section>
  </article>
</template>

<script setup>
import { ref, onMounted, nextTick, watch } from "vue";
import { useRoute } from "vue-router";

const intro = ref("加载中…");
const email = ref("");
const route = useRoute();

function scrollToHash() {
  const h = route.hash?.replace("#", "");
  if (h) document.getElementById(h)?.scrollIntoView({ behavior: "smooth" });
}

onMounted(async () => {
  try {
    const r = await fetch("/api/site");
    const j = await r.json();
    intro.value = j.site_intro || "";
    email.value = j.contact_email || "";
  } catch (_) {
    intro.value = "个人博客与演示站点。";
  }
  await nextTick();
  scrollToHash();
});

watch(
  () => route.hash,
  () => nextTick().then(scrollToHash)
);
</script>

<style scoped>
.about {
  max-width: 640px;
  padding: 1.5rem 1.75rem;
  line-height: 1.65;
}
h1 {
  margin-top: 0;
}
h2 {
  font-size: 1.15rem;
  margin: 1.75rem 0 0.75rem;
}
.about-section:first-of-type h2 {
  margin-top: 1.25rem;
}
.muted {
  color: var(--muted);
  margin-bottom: 1rem;
}
.link-card {
  display: block;
  padding: 0.85rem 1rem;
  margin-bottom: 0.65rem;
  border-radius: var(--radius);
  border: 1px solid var(--border);
  background: rgba(255, 255, 255, 0.5);
  color: inherit;
  text-decoration: none;
}
.link-card strong {
  display: block;
  margin-bottom: 0.25rem;
}
.link-card span {
  font-size: 0.88rem;
  color: var(--muted);
}
</style>
