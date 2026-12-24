<script setup>
defineProps({ src: String })
const failed = ref(false)
</script>
<template>
  <ClientOnly>
    <VueOfficeDocx v-if="src && !failed" :key="src" :src="src" @error="failed = true" />
    <p v-else-if="src">无法预览文档。<a :href="src">下载原文件</a></p>
    <p v-else>暂无可预览文档。</p>
  </ClientOnly>
</template>
