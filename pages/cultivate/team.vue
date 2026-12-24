<script setup>
const api = useContentApi()
import {sections} from '~/utils/navigation'
const data = sections.cultivate;



const jsondata = await api.get('team');


const imgs = jsondata
</script>

<template>
  <div class="section-layout flex">
    <div class="w-1/3 h-96 flex justify-start">
      <AppSider :data="data" class="w-full"></AppSider>
    </div>
    <div class="flex-col p-4 w-full justify-center items-center">
      <PublishedBody content-key="section/team" label="团队建设" />
      <div class="grid grid-cols-2 gap-4">
        <div
          v-for="img in imgs"
          :key="img.url"
          class="justify-center items-center aspect-w-16 aspect-h-9"
        >
          <div class="text-center p-2">
            <img loading="lazy" decoding="async"
              :src="img.url"
              :alt="img.des"
              class="p-2 object-cover w-full h-full" />{{ img.des }}
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
