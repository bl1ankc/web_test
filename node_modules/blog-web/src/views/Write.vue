<template>
  <div class="write">
    <div class="toolbar glass-panel">
      <input v-model="title" class="title-in" placeholder="文章标题" />
      <label class="chk"><input v-model="published" type="checkbox" /> 发布</label>
      <label class="btn btn-sm up" :class="{ 'is-loading': uploadBusy }">
        <input type="file" hidden accept="image/*,.pdf,.zip" @change="onFile" />
        上传附件
      </label>
      <button type="button" class="btn btn-sm btn-primary" :class="{ 'is-loading': saveBusy }" :disabled="saveBusy" @click="save">
        保存
      </button>
    </div>
    <p v-if="msg" class="msg">{{ msg }}</p>
    <div class="split">
      <div class="pane glass-panel">
        <header>Markdown</header>
        <textarea v-model="body" placeholder="正文…" @input="runPreview" />
      </div>
      <div class="pane glass-panel">
        <header>预览</header>
        <div class="preview md" v-html="previewHtml" />
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from "vue";
import { useRoute, useRouter } from "vue-router";
import { marked } from "marked";
import DOMPurify from "dompurify";
import { apiJson, getToken } from "@/api/client";

const route = useRoute();
const router = useRouter();
const title = ref("");
const body = ref("");
const published = ref(true);
const msg = ref("");
const saveBusy = ref(false);
const uploadBusy = ref(false);

const previewHtml = computed(() => {
  const raw = marked.parse(body.value || "", { async: false });
  return DOMPurify.sanitize(raw);
});

function runPreview() {}

async function onFile(e) {
  const f = e.target.files?.[0];
  if (!f) return;
  uploadBusy.value = true;
  try {
    const fd = new FormData();
    fd.append("file", f);
    const headers = {};
    const t = getToken();
    if (t) headers["Authorization"] = "Bearer " + t;
    const r = await fetch("/api/upload", { method: "POST", headers, body: fd, credentials: "include" });
    const j = await r.json().catch(() => ({}));
    if (!r.ok) {
      msg.value = j.error || "上传失败";
      return;
    }
    const url = j.url || "";
    body.value += "\n\n![](" + url + ")\n";
  } finally {
    uploadBusy.value = false;
    e.target.value = "";
  }
}

async function save() {
  msg.value = "";
  saveBusy.value = true;
  try {
    const id = route.query.id;
    const payload = { title: title.value, content: body.value, published: published.value };
    let res;
    if (id) {
      res = await apiJson("/posts/" + id, { method: "PUT", body: JSON.stringify(payload) });
    } else {
      res = await apiJson("/posts", { method: "POST", body: JSON.stringify(payload) });
    }
    if (!res.ok) {
      msg.value = res.data.error || "保存失败";
      return;
    }
    router.push("/p/" + res.data.id);
  } finally {
    saveBusy.value = false;
  }
}

onMounted(async () => {
  const id = route.query.id;
  if (!id) return;
  const { ok, data } = await apiJson("/posts/" + id);
  if (!ok) {
    msg.value = "无法加载文章";
    return;
  }
  title.value = data.title || "";
  body.value = data.content || "";
  published.value = !!data.published;
});
</script>

<style scoped>
.write {
  max-width: 1200px;
  margin: 0 auto;
}
.toolbar {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  align-items: center;
  padding: 0.75rem 1rem;
  margin-bottom: 0.75rem;
}
.title-in {
  flex: 1;
  min-width: 200px;
  padding: 0.45rem 0.65rem;
  border-radius: 10px;
  border: 1px solid var(--border);
  font: inherit;
}
.chk {
  display: flex;
  align-items: center;
  gap: 0.35rem;
  font-size: 0.9rem;
  color: var(--muted);
}
.split {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 1rem;
}
@media (max-width: 900px) {
  .split {
    grid-template-columns: 1fr;
  }
}
.pane header {
  padding: 0.5rem 0.75rem;
  font-weight: 600;
  border-bottom: 1px solid var(--border);
}
.pane textarea {
  width: 100%;
  min-height: 420px;
  padding: 0.75rem;
  border: none;
  resize: vertical;
  font-family: ui-monospace, monospace;
  font-size: 0.9rem;
  background: transparent;
}
.preview {
  min-height: 420px;
  padding: 0.75rem;
  overflow: auto;
  line-height: 1.6;
}
.msg {
  color: #b91c1c;
  margin-bottom: 0.5rem;
}
</style>
