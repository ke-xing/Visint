<script setup>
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
import axios from "axios";

import markdownIt from "markdown-it";
import { onMounted } from "vue";

const md = markdownIt({ html: true });
const jsondata = await axios.get("http://59.64.5.189:3001/awards");
const awards = ref([]);
let t_data = jsondata.data;

onMounted(async () => {
  for (const element of t_data) {
    if (element.category === "award1") {
      const response = await fetch(element.md);
      const text = await response.text();
      element.profile = md.render(text);
    }
  }

  t_data.forEach((award) => {
    if (award.category === "award1") {
      awards.value.push(award);
    }
  });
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
