<script setup>
const apiBase = useRuntimeConfig().public.apiBase
import markdownIt from "markdown-it";
import { ref, onMounted } from "vue";

const md = markdownIt();
const markdownContent = ref("");
import axios from "axios";

const jsondata = await axios.get(`${apiBase}/profile`);
const items = ref([]);

// 通过 fetch 获取静态文件中的 Markdown 内容
onMounted(async () => {
  items.value = jsondata.data.img_urls;
  const response = await fetch(
    `${apiBase}/public/md/profile/profile.md`
  );
  const text = await response.text();
  markdownContent.value = md.render(text);
});
</script>

<template>
  <UContainer class="p-4">
    <UCard>
      <template #header>
        <div class="text-4xl font-bold">中心简介</div>
      </template>

      <article
        v-html="markdownContent"
        class="break-all w-full markdown-body"
  
      ></article>

      <template #footer>
        <div class="flex-col justify-center items-center">
          <img v-for="item in items" :src="item" class="m-4 w-full" />
        </div>
      </template>
    </UCard>
  </UContainer>
</template>
