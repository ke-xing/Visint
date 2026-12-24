<script setup>
const route = useRoute()
const config = useRuntimeConfig()
const { data: article, error } = await useFetch(`${config.public.apiBase}/getnewsbyid`, {
  query: { news_id: computed(() => route.query.id) }
})
const documentUrl = computed(() => {
  const value = article.value?.md
  if (!value) return ''
  const path = value.replace(/^https?:\/\/icit\.bjtu\.edu\.cn\/backend\/public\/|^\/?backend\/public\/|^\/?public\//, '')
  return /^md\/[^?#]+\.docx$/i.test(path) && !path.split('/').includes('..')
    ? `${config.public.apiBase}/public/${path}` : ''
})
</script>
<template>
  <UContainer class="my-8">
    <p v-if="error" role="alert">新闻加载失败。</p>
    <template v-else-if="article">
      <h1 class="text-2xl">{{ article.title }}</h1>
      <p class="my-4">发布时间：{{ article.time }}，访问量：{{ article.views }}</p>
      <NewsDocument :key="documentUrl" :src="documentUrl" />
    </template>
  </UContainer>
</template>
