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
  return /^md\/[^?#\\]+\.(docx|pdf)$/i.test(path) && !path.split('/').includes('..')
    ? `${config.public.apiBase}/public/${path}` : ''
})
</script>
<template>
  <UContainer class="my-8">
    <p v-if="error" role="alert">新闻加载失败。</p>
    <template v-else-if="article">
      <h1 class="text-2xl">{{ article.title }}</h1>
      <p class="my-4">发布时间：{{ article.time }}，访问量：{{ article.views }}</p>
      <template v-if="/\.pdf$/i.test(documentUrl)">
        <a :href="documentUrl" target="_blank" rel="noopener">在新窗口打开 PDF</a>
        <object :data="documentUrl" type="application/pdf" style="width:100%;height:75vh"><a :href="documentUrl">下载 PDF</a></object>
      </template>
      <NewsDocument v-else :key="documentUrl" :src="documentUrl" />
    </template>
  </UContainer>
</template>
