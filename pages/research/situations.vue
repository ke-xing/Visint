<script setup>
const api = useContentApi()
import {sections} from '~/utils/navigation'
const data = sections.research;

const [imgs1, imgs2, imgs3] = await Promise.all([1,2,3].map(n => api.get(`cultivate/situations/imgs${n}`)))
</script>

<template>
  <div class="section-layout flex">
    <div class="w-1/3 h-72 flex justify-start">
      <AppSider :data="data" class="w-full"></AppSider>
    </div>
    <div class="flex-col m-8 w-full">
      <PublishedBody content-key="section/support-1" label="科研支撑" />
      <div class="gallery-row">
        <img loading="lazy" decoding="async" v-for="img in imgs1" :src="img.url" class="m-8 h-full w-full" />
      </div>

      <PublishedBody content-key="section/support-2" />
      <div>
        <div class="grid grid-cols-2 gap-4 p-4">
          <div
            v-for="(image, index) in imgs2"
            :key="index"
            class="w-full h-full justify-center items-center"
          >
            <div class="text-center text-lg">
              <img loading="lazy" decoding="async"
                :src="image.url"
                class="p-3 object-contain w-full h-full" />
              {{ image.des }}
            </div>
          </div>
        </div>
      </div>

      <div class="flex m-8">
        <div v-for="item in imgs3" :key="item.url" class="text-center text-lg">
          <img loading="lazy" decoding="async"
            :src="item.url"
            class="p-3 object-contain w-full h-full" />
          {{ item.des }}
        </div>
      </div>
    </div>
  </div>
</template>
