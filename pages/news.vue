<script setup>
const api = useContentApi()

import { onMounted } from "vue";
const res = await api.get('news');

const news = ref([]);
let n = [];
onMounted(async () => {
  n = res;
  n.sort((a,b) => Date.parse(b.time) - Date.parse(a.time));
  news.value = n;
});
</script>

<template>
  <UContainer class="news-list">
    <UCard v-for="item in news" :key="item.id" class="news-card m-4">
      <NuxtLink class="news-entry group" :to="{ path: '/article', query: { id: item.id } }">
        <div class="news-cover bg-slate-100 dark:bg-slate-800">
          <img v-if="item.imgs?.length" :src="item.imgs[0]" loading="lazy" decoding="async" alt="" />
          <span v-else class="text-sm text-slate-500">新闻动态</span>
        </div>
        <div class="news-copy">
          <h2 class="news-title line-clamp-2 font-bold group-hover:text-blue-600" :title="item.title">{{ item.title }}</h2>
          <p class="news-date truncate text-sm">发布时间：<time :datetime="item.time">{{ item.time }}</time></p>
          <p class="news-summary line-clamp-2">{{ item.abstract }}</p>
        </div>
      </NuxtLink>
    </UCard>
  </UContainer>
</template>

<style scoped>
.news-entry {display:grid;grid-template-columns:clamp(10rem,20%,15rem) minmax(0,1fr);gap:1.25rem;align-items:center;height:10rem}
.news-cover {width:100%;height:100%;min-height:0;display:grid;place-items:center;overflow:hidden;border-radius:.375rem}
.news-cover img {width:100%;height:100%;min-height:0;object-fit:cover}
.news-copy {min-width:0;overflow-wrap:anywhere}
.news-title {font-size:clamp(1.125rem,1.4vw,1.5rem);line-height:1.35}
.news-date {margin:.4rem 0}
.news-summary {line-height:1.45}
@media(max-width:640px){
  .news-entry {grid-template-columns:minmax(0,30%) minmax(0,1fr);gap:.75rem;height:9rem}
  .news-cover {height:6rem}
  .news-title {font-size:1rem}
  .news-summary,.news-date {font-size:.8125rem}
}
</style>
