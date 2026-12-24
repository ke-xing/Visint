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
const s1 = ref("");
const s2 = ref("");

onMounted(async () => {
  const response1 = await fetch(
    `${apiBase}/public/md/situations/0.md`
  );
  const response2 = await fetch(
    `${apiBase}/public/md/situations/1.md`
  );

  const text1 = await response1.text();
  const text2 = await response2.text();

  s1.value = md.render(text1);
  s2.value = md.render(text2);
});

const [imgs1, imgs2, imgs3] = await Promise.all([1,2,3].map(n => $fetch(`${apiBase}/cultivate/situations/imgs${n}`)))
</script>

<template>
  <div class="flex">
    <div class="w-1/3 h-72 flex justify-start">
      <AppSider :data="data" class="w-full"></AppSider>
    </div>
    <div class="flex-col m-8 w-full">
      <div v-html="s1" class="break-all w-full markdown-body"></div>
      <div class="flex">
        <img v-for="img in imgs1" :src="img.url" class="m-8 h-full w-full" />
      </div>

      <div v-html="s2" class="break-all w-full markdown-body"></div>
      <div>
        <div class="grid grid-cols-2 gap-4 p-4">
          <div
            v-for="(image, index) in imgs2"
            :key="index"
            class="w-full h-full justify-center items-center"
          >
            <div class="text-center text-lg">
              <img
                :src="image.url"
                class="p-3 object-contain w-full h-full" />
              {{ image.des }}
            </div>
          </div>
        </div>
      </div>

      <div class="flex m-8">
        <div v-for="item in imgs3" :key="item.url" class="text-center text-lg">
          <img
            :src="item.url"
            class="p-3 object-contain w-full h-full" />
          {{ item.des }}
        </div>
      </div>
    </div>
  </div>
</template>
