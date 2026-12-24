<script setup>
const api = useContentApi()
const data = {
  links: [
    {
      label: "研究方向",
      to: "/research/directions",
      items: [
        {
          item: {
            label: "计算机视觉",
            to: "",
          },
        },
        {
          item: {
            label: "数据挖掘",
            to: "",
          },
        },
        {
          item: {
            label: "智慧交通",
            to: "",
          },
        },
      ],
    },
    {
      label: "科研成果",
      to: "/research/results/output",
      items: [
        {
          item: {
            label: "科研成果",
            to: "/research/results/output",
          },
        },
        {
          item: {
            label: "科研论文",
            to: "/research/results/paper",
          },
        },
        {
          item: {
            label: "专利/软著",
            to: "/research/results/patent",
          },
        },
        {
          item: {
            label: "科技奖励",
            to: "/research/results/award",
          },
        },
      ],
    },
    {
      label: "科研项目",
      to: "/research/projects",
    },
    {
      label: "科研支撑",
      to: "/research/situations",
    },
  ],
  name: "科学研究",
};


import { contentRenderer } from '~/utils/content'
import { onMounted } from "vue";

const md = contentRenderer(true);
const jsondata = await api.get('awards');
const awards = ref([]);
let t_data = jsondata;

onMounted(async () => {
  for (const element of t_data) {

      const response = await api.text(element.md);
      const text = response;
      element.profile = md.render(text);
  }

  awards.value = t_data.sort((a,b) => a.rank - b.rank);
});
</script>

<template>
  <div class="flex">
    <div class="w-1/3 h-72 flex justify-start">
      <AppSider :data="data" class="w-full"></AppSider>
    </div>
    <div class="flex-col w-full m-8">
      <Card
        v-for="award in awards"
        :info="award"
        :key="award.id"
        class="w-full"
      ></Card>
    </div>
  </div>
</template>
