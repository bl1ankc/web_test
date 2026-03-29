<template>
  <div class="glass-panel links">
    <h1>友情链接</h1>
    <p class="muted">示例链接，可在后台或配置中扩展。</p>
    <a class="link-card lift-hover" href="https://blog.rainiar.top/" target="_blank" rel="noopener noreferrer">
      <strong>寒夏摸鱼站</strong>
      <span>参考排版的个人博客</span>
    </a>
    <router-link class="link-card lift-hover" to="/">
      <strong>本站首页</strong>
      <span>返回首页</span>
    </router-link>
  </div>
</template>

<style scoped>
.links {
  max-width: 560px;
  padding: 1.5rem;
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
