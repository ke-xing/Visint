<script setup>
import {sections} from '~/utils/navigation'
const data = sections.resources
</script>

<template>
    <div class="section-layout flex">
        <div class="w-1/3 h-64 flex justify-start">
            <AppSider :data="data" class="w-full"></AppSider>
        </div>
        <div class="flex-col p-4 w-full">
            待补充
        </div>
    </div>
</template>
