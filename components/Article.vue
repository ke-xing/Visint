<script setup>
const api = useContentApi()
import { contentRenderer } from '~/utils/content'
import { ref, onMounted } from "vue";

const md = contentRenderer();
const markdownContent = ref("");


const jsondata = await api.get('profile');
const items = ref([]);

// 通过 fetch 获取静态文件中的 Markdown 内容
onMounted(async () => {
  items.value = jsondata.img_urls;
  const response = await api.text('md/profile/profile.md');
  const text = response;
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
          <img loading="lazy" decoding="async" v-for="item in items" :src="item" class="m-4 w-full" />
        </div>
      </template>
    </UCard>
  </UContainer>
</template>
