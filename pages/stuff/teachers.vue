<script setup>
const api = useContentApi()
import {sections} from '~/utils/navigation'
const data = sections.stuff



import {onMounted } from 'vue';









const jsondata = await api.get('teachers')
const teachers=ref([])
let t_data = jsondata


onMounted(
    async ()=>{

        teachers.value=t_data.sort((a,b) => a.rank - b.rank)
    
    }
)
</script>

<template>
    <div class="section-layout flex">
        <div class="w-1/3 h-72 flex justify-start">
            <AppSider :data="data" class="w-full h-64 "></AppSider>
        </div>
        <div class="flex-col w-full p-4">
            <TeacherCard v-for="teacher in teachers" :info="teacher" :key="teacher.ID" class="w-full"></TeacherCard>
        </div>
    </div>
</template>
