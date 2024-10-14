<script setup>
import { useRoute } from "vue-router";
import { onMounted } from "vue";
import axios from "axios";
import markdownIt from "markdown-it";

const route = useRoute();
const news_id = route.query.id;

const tmd = ref();
const imgs = ref([]);

const md = markdownIt();

const res = await axios.get("http://59.64.5.189:3001/getnewsbyid", {
  params: { news_id: news_id },
});

onMounted(async () => {
  const r = res.data;

  const response = await axios.get(r.md);
  const text = response.data;
  const markdownContent = md.render(text);
  tmd.value = markdownContent;
  imgs.value = r.imgs;
});
</script>

<template>
  <div class="min-h-screen flex justify-center items-center">
    <UContainer class="m-4">
      <div class="flex flex-col  justify-center items-center m-4">
        <article
          v-html="tmd"
          class="break-all w-full markdown-body"
          style="font-size: larger"
        ></article>
        <div class="flex-col justify-center items-center">
          <NuxtImg v-for="img in imgs" :src="img" class="m-16"></NuxtImg>
        </div>
      </div>
    </UContainer>
  </div>
</template>
