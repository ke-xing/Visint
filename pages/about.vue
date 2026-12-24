<script setup>
const apiBase = useRuntimeConfig().public.apiBase
import markdownIt from "markdown-it";
import { ref, onMounted } from "vue";

const md = markdownIt();
const markdownContent = ref("");

// 通过 fetch 获取静态文件中的 Markdown 内容
onMounted(async () => {
  const response = await fetch(`${apiBase}/public/md/joinus.md`);
  const text = await response.text();
  markdownContent.value = md.render(text);
});
</script>

<template>
  <UContainer class="p-4">
    <UCard>
      <article
        v-html="markdownContent"
        class="break-all w-full markdown-body"

      ></article>


    </UCard>
  </UContainer>
</template>
