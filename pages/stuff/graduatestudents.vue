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

import markdownIt from "markdown-it";
import { onMounted } from "vue";
import axios from "axios";

const md = markdownIt({ html: true });
const response = await axios.get(
  "http://59.64.5.189:3001/public/md/graduatestudents.md"
);
const markdownContent = ref("");

onMounted(async () => {
  const text = response.data;
  markdownContent.value = md.render(text);
});
</script>

<template>
  <div class="flex">
    <div class="w-1/3 h-72 flex justify-start">
      <AppSider :data="data" class="w-full"></AppSider>
    </div>
    <div class="flex-col m-16 w-full">
      <div
        id="directions"
        v-html="markdownContent"
        class="break-all w-full markdown-body"
      ></div>
    </div>
  </div>
</template>
