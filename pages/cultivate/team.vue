<script setup>
const api = useContentApi()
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



const jsondata = await api.get('team');
const imgs = ref([]);

import { contentRenderer } from '~/utils/content'
import { onMounted } from "vue";

const md = contentRenderer(true);
const team = ref("");

onMounted(async () => {
  imgs.value = jsondata;
  const response1 = await api.text('md/team.md');

  const text1 = response1;

  team.value = md.render(text1);
});
</script>

<template>
  <div class="section-layout flex">
    <div class="w-1/3 h-96 flex justify-start">
      <AppSider :data="data" class="w-full"></AppSider>
    </div>
    <div class="flex-col p-4 w-full justify-center items-center">
      <div
        id="team"
        v-html="team"
        class="p-4 break-all w-full markdown-body"
        style="font-size: larger;"
      ></div>
      <div class="grid grid-cols-2 gap-4">
        <div
          v-for="img in imgs"
          :key="img.url"
          class="justify-center items-center aspect-w-16 aspect-h-9"
        >
          <div class="text-center p-2">
            <img loading="lazy" decoding="async"
              :src="img.url"
              :alt="img.des"
              class="p-2 object-cover w-full h-full" />{{ img.des }}
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
