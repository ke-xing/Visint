<script setup>
const apiBase = useRuntimeConfig().public.apiBase
import axios from "axios";
import { onMounted } from "vue";
const res = await axios.get(`${apiBase}/news`);

const news = ref([]);
let n = [];
onMounted(async () => {
  n = res.data;
  n.sort((a,b) => Date.parse(b.time) - Date.parse(a.time));
  news.value = n;
});
</script>

<template>
  <UContainer class="flex-col">
    <UCard v-for="item in news" class="m-4">
      <div class="flex items-center justify-center">
        <div>
          <NuxtLink :to="{ path: '/article', query: { id: item.id } }">
            <img
              v-if="item.imgs?.length" :src="item.imgs[0]"
              class="w-100 h-100 p-8 object-contain hover:opacity-75 transition duration-300" />
          </NuxtLink>
        </div>
        <div class="flex-col w-2/3">
          <div class="w-full m-4 text-2xl font-bold">
            <NuxtLink
              :to="{ path: '/article', query: { id: item.id } }"
              class="hover:text-blue-600 duration-300"
              >{{ item.title }}</NuxtLink
            >
          </div>
          <p class="m-4">发布时间：{{ item.time }}</p>
          <div class="w-full m-4">
            <NuxtLink
              :to="{ path: '/article', query: { id: item.id } }"
              class="hover:text-blue-600 duration-300"
              >{{ item.abstract }}</NuxtLink
            >
          </div>
        </div>
      </div>
    </UCard>
  </UContainer>
</template>
