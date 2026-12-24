<script setup>
const items=(await useContentApi().get("profile")).img_urls
</script>

<template>
  <UContainer class="p-4">
    <UCard>
      <template #header>
        <div class="text-4xl font-bold">中心简介</div>
      </template>

      <PublishedBody content-key="section/profile" />

      <template #footer>
        <div class="flex-col justify-center items-center">
          <img loading="lazy" decoding="async" v-for="item in items" :src="item" class="m-4 w-full" />
        </div>
      </template>
    </UCard>
  </UContainer>
</template>
