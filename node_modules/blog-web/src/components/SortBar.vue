<template>
  <div class="sort-bar glass-panel">
    <label class="sort-label">
      <span>排序</span>
      <select v-model="localSort" class="select-input" @change="emitChange">
        <option value="time">最新发布</option>
        <option value="reads">阅读量</option>
        <option value="likes">点赞数</option>
      </select>
    </label>
    <label class="sort-label">
      <span>顺序</span>
      <select v-model="localOrder" class="select-input" @change="emitChange">
        <option value="desc">降序</option>
        <option value="asc">升序</option>
      </select>
    </label>
  </div>
</template>

<script setup>
import { ref, watch } from "vue";

const props = defineProps({
  sort: { type: String, default: "time" },
  order: { type: String, default: "desc" },
});

const emit = defineEmits(["update:sort", "update:order", "change"]);

const localSort = ref(props.sort);
const localOrder = ref(props.order);

watch(
  () => props.sort,
  (v) => {
    localSort.value = v;
  }
);
watch(
  () => props.order,
  (v) => {
    localOrder.value = v;
  }
);

function emitChange() {
  emit("update:sort", localSort.value);
  emit("update:order", localOrder.value);
  emit("change", { sort: localSort.value, order: localOrder.value });
}
</script>

<style scoped>
.sort-bar {
  display: flex;
  flex-wrap: wrap;
  gap: 1rem;
  align-items: center;
  padding: 0.65rem 1rem;
  margin-bottom: 1rem;
}
.sort-label {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  font-size: 0.88rem;
  color: var(--muted);
}
</style>
