<script setup>
const data = {
  links: [
    {
      label: "师资力量",
      to: "/stuff/teachers",
    },
    {
      label: "学生培养",
      to: "/stuff/understudents",
    },
    {
      label: "桃李天下",
      to: "/stuff/graduatestudents",
    },
  ],
  name: "研究人员",
};
const { data: records, error } = await useFetch(`${useRuntimeConfig().public.apiBase}/gradua`)
const rows = computed(() => [...(records.value || [])].sort((a,b) => b.grade-a.grade))
const columns = [{"key": "grade", "label": "年级"}, {"key": "name", "label": "姓名"}, {"key": "major", "label": "专业"}, {"key": "work", "label": "毕业去向"}]
</script>
<template>
  <div class="section-layout flex"><aside class="w-1/3"><AppSider :data="data" /></aside>
    <section class="m-8 w-full"><p v-if="error">数据加载失败。</p>
      <template v-for="group in ['博士', '硕士']" :key="group"><h2 class="text-3xl my-4">历届毕业{{ group }}</h2><UTable :rows="rows.filter(row => row.category === group)" :columns="columns" /></template>
    </section>
  </div>
</template>
