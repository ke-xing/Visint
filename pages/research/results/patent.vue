<script setup>
import {sections} from '~/utils/navigation'
const data = sections.research;

</script>

<template>
  <div class="section-layout flex">
    <div class="w-1/3 h-72 flex justify-start">
      <AppSider :data="data" class="w-full"></AppSider>
    </div>
    <div class="flex-col m-8 w-full">
      <PublishedBody content-key="section/patent" label="专利 / 软著" />
    </div>
  </div>
</template>
