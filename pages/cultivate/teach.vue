<script setup>
const apiBase = useRuntimeConfig().public.apiBase
const data = {
    links: [
        {

            label: '课程建设',
            to: '/cultivate/course',

        },
        {

            label: '教学改革',
            to: '/cultivate/teach',

        },
        {

            label: '学科竞赛',
            to: '/cultivate/competitions',

        },
        {

            label: '教学奖励',
            to: '/cultivate/awards',

        },
        {

            label: '团队建设',
            to: '/cultivate/team',

        },
    ],
    name: '人才培养',
}

import markdownIt from 'markdown-it';
import { onMounted } from 'vue';


const md = markdownIt({ html: true })
const tech = ref('')


onMounted(
    async () => {
        const response1 = await fetch(`${apiBase}/public/md/revolution.md`)

        const text1 = await response1.text()

        tech.value = md.render(text1)

    }
)
</script>

<template>
    <div class="flex">
        <div class="w-1/3 h-96 flex justify-start">
            <AppSider :data="data" class="w-full"></AppSider>
        </div>
        <div class="flex-col p-4 w-full">
            <div id="tech" v-html="tech" class="p-4 break-all w-full markdown-body"></div>
        </div>
    </div>
</template>
