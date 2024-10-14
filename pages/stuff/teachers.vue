<script setup>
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



import markdownIt from 'markdown-it';
import {onMounted } from 'vue';
import axios from 'axios'







const md = markdownIt({ html: true })

const jsondata = await axios.get("http://59.64.5.189:3001/teachers")
const teachers=ref([])
let t_data = jsondata.data


onMounted(
    async ()=>{
    
        for (const element of t_data) {
            const response = await fetch(element.md);
            const text = await response.text();
            element.profile = md.render(text);
        }

        teachers.value=t_data
    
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
