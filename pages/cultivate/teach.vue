<script setup>
import {sections} from '~/utils/navigation'
const data = sections.cultivate

</script>

<template>
    <div class="section-layout flex">
        <div class="w-1/3 h-96 flex justify-start">
            <AppSider :data="data" class="w-full"></AppSider>
        </div>
        <div class="flex-col p-4 w-full">
            <PublishedBody content-key="section/teach" label="教学改革" />
        </div>
    </div>
</template>
