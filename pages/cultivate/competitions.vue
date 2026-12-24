<script setup>
import {sections} from '~/utils/navigation'
const data = sections.cultivate

const { data: records, error } = await useFetch(`${useRuntimeConfig().public.apiBase}/composition`)
const rows = computed(() => [...(records.value || [])].sort((a,b) => b.time-a.time))
const columns = [{"key": "time", "label": "时间"}, {"key": "name", "label": "竞赛"}, {"key": "award", "label": "奖项"}, {"key": "teacher", "label": "指导教练"}]
</script>
<template>
  <div class="section-layout flex"><aside class="w-1/3"><AppSider :data="data" /></aside>
    <section class="m-8 w-full"><p v-if="error">数据加载失败。</p>
      <UTable :rows="rows" :columns="columns" />
    </section>
  </div>
</template>
