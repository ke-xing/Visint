<script setup>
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

import markdownIt from "markdown-it";
import { onMounted } from "vue";
import "github-markdown-css";

const md = markdownIt({ html: true });

const patents = ref("");

onMounted(async () => {
  const response2 = await fetch(
    `${apiBase}/public/md/results/patents.md`
  );

  const text2 = await response2.text();

  patents.value = md.render(text2);
});
</script>

<template>
  <div class="flex">
    <div class="w-1/3 h-72 flex justify-start">
      <AppSider :data="data" class="w-full"></AppSider>
    </div>
    <div class="flex-col m-8 w-full">
      <div
        id="patent"
        v-html="patents"
        class="break-all w-full markdown-body"
      ></div>
    </div>
  </div>
</template>
