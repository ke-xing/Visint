<script setup>
const apiBase = useRuntimeConfig().public.apiBase
import {sections} from '~/utils/navigation'
const data = sections.research;

</script>

<template>
  <div class="section-layout flex">
    <div class="w-1/3 h-72 flex justify-start">
      <AppSider :data="data" class="w-full"></AppSider>
    </div>
    <div class="flex-col m-8 w-full">
      <PublishedBody content-key="section/directions" label="研究方向" />
      <img loading="lazy" decoding="async" :src="`${apiBase}/public/img/directions/0.png`" />
    </div>
  </div>
</template>
