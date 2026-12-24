<script setup>
const props=defineProps({ contentKey:{type:String,required:true}, label:String })
const api=useRuntimeConfig().public.apiBase
const {data,error,status,refresh}=await useFetch(`${api}/content`,{query:{key:computed(()=>props.contentKey)}})
</script>
<template>
  <section class="publication" :aria-label="label || '正文'">
    <h2 v-if="label" class="publication-title">{{ label }}</h2>
    <p v-if="error" role="alert">正文暂时无法加载。<button type="button" @click="refresh()">重试</button></p>
    <!-- Only HTML processed by the server publication allowlist enters this boundary. -->
    <div v-else-if="data?.html" class="native-prose" v-html="data.html"></div>
    <p v-else-if="status !== 'pending'" class="publication-empty">暂无已发布正文。</p>
  </section>
</template>
