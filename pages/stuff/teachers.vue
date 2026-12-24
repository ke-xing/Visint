<script setup>
const api = useContentApi()
const data = {
    links: [
        {
            label: '师资力量',
            to: '/stuff/teachers',
        },
        {
            label: '学生培养',
            to: '/stuff/understudents',
        },
        {
            label: '桃李天下',
            to: '/stuff/graduatestudents',
        },
    ],
    name: '研究人员',
}



import { contentRenderer } from '~/utils/content'
import {onMounted } from 'vue';








const md = contentRenderer(true)

const jsondata = await api.get('teachers')
const teachers=ref([])
let t_data = jsondata


onMounted(
    async ()=>{
    
        for (const element of t_data) {
            const response = await api.text(element.md);
            const text = response;
            element.profile = md.render(text);
        }

        teachers.value=t_data.sort((a,b) => a.rank - b.rank)
    
    }
)
</script>

<template>
    <div class="flex">
        <div class="w-1/3 h-72 flex justify-start">
            <AppSider :data="data" class="w-full h-64 "></AppSider>
        </div>
        <div class="flex-col w-full p-4">
            <TeacherCard v-for="teacher in teachers" :info="teacher" :key="teacher.ID" class="w-full"></TeacherCard>
        </div>
    </div>
</template>
