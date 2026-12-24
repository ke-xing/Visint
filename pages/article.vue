<script setup>
const route=useRoute(),api=useRuntimeConfig().public.apiBase
const {data:article,error}=await useFetch(`${api}/getnewsbyid`,{query:{news_id:computed(()=>route.query.id)}})
const date=computed(()=>String(article.value?.time || '').slice(0,10))
useHead({title:computed(()=>article.value?.title ? `${article.value.title} · ICIT` : '新闻动态 · ICIT')})
</script>
<template>
  <article class="story">
    <nav aria-label="面包屑"><NuxtLink to="/">首页</NuxtLink> / <NuxtLink to="/news">新闻动态</NuxtLink></nav>
    <p v-if="error" role="alert">未能加载这篇新闻。</p>
    <template v-else-if="article">
      <header><span>中心动态</span><h1>{{article.title}}</h1>
        <p><time :datetime="article.time">{{date}}</time>　·　阅读 {{article.views}}</p>
      </header>
      <PublishedBody :key="article.id" :content-key="`news/${article.id}`" />
    </template>
  </article>
</template>
