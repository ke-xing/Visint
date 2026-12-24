<script setup>
const data = {
  links: [
    {
      label: "课程建设",
      to: "/cultivate/course",
    },
    {
      label: "教学改革",
      to: "/cultivate/teach",
    },
    {
      label: "学科竞赛",
      to: "/cultivate/competitions",
    },
    {
      label: "教学奖励",
      to: "/cultivate/awards",
    },
    {
      label: "团队建设",
      to: "/cultivate/team",
    },
  ],
  name: "人才培养",
};
const { data: records, error } = await useFetch(`${useRuntimeConfig().public.apiBase}/teachawards`)
const rows = computed(() => [...(records.value || [])].sort((a,b) => a.rank-b.rank))
const columns = [{"key": "time", "label": "时间"}, {"key": "grade", "label": "奖项"}, {"key": "level", "label": "级别"}, {"key": "name", "label": "成果名称"}, {"key": "man", "label": "主要完成人"}]
</script>
<template>
  <div class="section-layout flex"><aside class="w-1/3"><AppSider :data="data" /></aside>
    <section class="m-8 w-full"><p v-if="error">数据加载失败。</p>
      <UTable :rows="rows" :columns="columns" />
    </section>
  </div>
</template>
