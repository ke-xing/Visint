<script setup>
import {sections} from '~/utils/navigation'
const data = sections.research;
const { data: records, error } = await useFetch(`${useRuntimeConfig().public.apiBase}/project`)
const rows = computed(() => [...(records.value || [])])
const columns = [{"key": "time", "label": "起止时间"}, {"key": "name", "label": "项目名称"}, {"key": "source", "label": "项目来源"}]
</script>
<template>
  <div class="section-layout flex"><aside class="w-1/3"><AppSider :data="data" /></aside>
    <section class="m-8 w-full"><p v-if="error">数据加载失败。</p>
      <UTable :rows="rows" :columns="columns" />
    </section>
  </div>
</template>
