<script setup>
const api = useContentApi()
import {sections} from '~/utils/navigation'
const data = sections.research;


import { onMounted } from "vue";

const jsondata = await api.get('awards');
const awards = ref([]);
let t_data = jsondata;

onMounted(async () => {

  awards.value = t_data.sort((a,b) => a.rank - b.rank);
});
</script>

<template>
  <div class="section-layout flex">
    <div class="w-1/3 h-72 flex justify-start">
      <AppSider :data="data" class="w-full"></AppSider>
    </div>
    <div class="flex-col w-full m-8">
      <Card
        v-for="award in awards"
        :info="award"
        :key="award.id"
        class="w-full"
      ></Card>
    </div>
  </div>
</template>
