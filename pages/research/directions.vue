<script setup>
const api = useContentApi()
const apiBase = useRuntimeConfig().public.apiBase
const data = {
  links: [
    {
      label: "研究方向",
      to: "/research/directions",
      items: [
        {
          item: {
            label: "计算机视觉",
            to: "#1",
          },
        },
        {
          item: {
            label: "数据挖掘",
            to: "#2",
          },
        },
        {
          item: {
            label: "智慧交通",
            to: "#3",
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
import "github-markdown-css";

const md = contentRenderer(true);
const directions = ref("");

onMounted(async () => {
  const response1 = await api.text('md/directions.md');

  const text1 = response1;

  directions.value = md.render(text1);
});
</script>

<template>
  <div class="section-layout flex">
    <div class="w-1/3 h-72 flex justify-start">
      <AppSider :data="data" class="w-full"></AppSider>
    </div>
    <div class="flex-col m-8 w-full">
      <div
        id="directions"
        v-html="directions"
        class="break-all w-full markdown-body"
      ></div>
      <img loading="lazy" decoding="async" :src="`${apiBase}/public/img/directions/0.png`" />
    </div>
  </div>
</template>
