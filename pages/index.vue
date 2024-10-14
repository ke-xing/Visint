<script setup>
const items = ref([]);

const carouselRef = ref();

import axios from "axios";

const jsondata = await axios.get("http://59.64.5.189:3001/index");
const res = await axios.get("http://59.64.5.189:3001/news");

const news1 = ref([]);
const news2 = ref([]);
const news3 = ref([]);
let news = [];

onMounted(() => {
  items.value = jsondata.data.img_urls;

  setInterval(() => {
    if (!carouselRef.value) return;

    if (carouselRef.value.page === carouselRef.value.pages) {
      return carouselRef.value.select(0);
    }

    carouselRef.value.next();
  }, 3000);
  news = res.data;
  news.reverse();
  news1.value = news.slice(0, 1);
  news2.value = news.slice(1, 2);
  news3.value = news.slice(2, 8);
});
</script>

<template>
  <div>
    <div class="w-full h-2/3">
      <UCarousel
        ref="carouselRef"
        v-slot="{ item }"
        :items="items"
        :ui="{ item: 'basis-full' }"
        indicators
      >
        <NuxtImg
          :src="item"
          class="w-full h-full object-cover"
          draggable="true"
        ></NuxtImg>
      </UCarousel>
    </div>

    <div class="flex justify-between h-full w-full">
      <div
        class="flex items-center justify-center p-4 text-4xl"
        style="writing-mode: vertical-lr; width: 10%"
      >
        新闻动态
      </div>
      <div style="width: 25%" class="p-4 border-l border-blue">
        <div
          v-for="n in news1"
          class="flex justify-center items-center flex-col "
        >
          <NuxtLink
            :to="{ path: '/article', query: { id: n.id } }"
            class="hover:text-blue-600 duration-300 w-full text-lg p-1"
            >{{ n.title }}</NuxtLink
          >
          <NuxtLink :to="{ path: '/article', query: { id: n.id } }">
            <NuxtImg
              :src="n.imgs[0]"
              class="w-60 h-48 object-contain hover:opacity-75 transition duration-300"
            ></NuxtImg>
          </NuxtLink>
        </div>
      </div>
      <div style="width: 25%" class="p-4 border-l border-blue">
        <div
          v-for="n in news2"
          class="flex justify-center items-center flex-col "
        >
          <NuxtLink
            :to="{ path: '/article', query: { id: n.id } }"
            class="hover:text-blue-600 duration-300 w-full p-1 text-lg "
            >{{ n.title }}</NuxtLink
          >
          <NuxtLink :to="{ path: '/article', query: { id: n.id } }">
            <NuxtImg
              :src="n.imgs[0]"
              class="w-52 h-52 object-cover hover:opacity-75 transition duration-300 m-2"
            ></NuxtImg>
          </NuxtLink>
        </div>
      </div>
      <div
        style="width: 40%"
        class="w-full p-4 border-l border-blue flex-col text-justify text-lg"
      >
        <div class="flex flex-col space-y-2">
          <NuxtLink
            v-for="n in news3"
            :key="n.id"
            :to="{ path: '/article', query: { id: n.id } }"
            class="hover:text-blue-600 duration-300 w-full writing-mode-vertical-rl ellipsis"
          >
            <strong>·</strong> {{ n.title }}
          </NuxtLink>
        </div>
      </div>
    </div>
  </div>
</template>

<style>
.ellipsis {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
