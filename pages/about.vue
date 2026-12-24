<script setup>
const api = useContentApi()
import { contentRenderer } from '~/utils/content'
import { ref, onMounted } from "vue";

const md = contentRenderer();
const markdownContent = ref("");

// 通过 fetch 获取静态文件中的 Markdown 内容
onMounted(async () => {
  const response = await api.text('md/joinus.md');
  const text = response;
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
