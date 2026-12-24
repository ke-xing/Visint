<script setup>
const data=defineProps(['news']);

console.log(data.news)

// const n=ref()

// onMounted(async()=>{
//     n.value=data[0]
//     console.log(n.value)
// })
</script>
<template>
  <div class="flex justify-between h-60">
    <div
      class="flex items-center justify-center p-4 text-4xl"
      style="writing-mode: vertical-lr; width: 10%"
    >
      新闻动态
    </div>
    <div style="width: 25%" class="p-4 border-l border-blue flex-col">
      <NuxtLink>
        <img loading="lazy" decoding="async" />
      </NuxtLink>
      <NuxtLink>
        <div></div>
      </NuxtLink>
    </div>
    <div style="width: 25%" class="p-4 border-l border-blue flex-col">
      <NuxtLink>
        <img loading="lazy" decoding="async" />
      </NuxtLink>
      <NuxtLink>
        <div></div>
      </NuxtLink>
    </div>
    <div style="width: 40%" class="p-4 border-l border-blue flex-col">
      <!-- <NuxtLink
        :to="{ path: '/article', query: { id: n.id } }"
        class="hover:text-blue-600 duration-300"
        >{{ n.title }}</NuxtLink
      > -->
    </div>
  </div>
</template>
