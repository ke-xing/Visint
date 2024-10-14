<script setup>


const links = [{
    label: '首 页',
    to:'/',
    }, {
    label: '中心简介',
    to: '/profile'
    }, {
    label: '研究人员',
    to: '/stuff/teachers',
    items:[
        {item:{
            label:'师资力量',
            to: '/stuff/teachers',
         
        }},
        {item:{
            label: '学生培养',
            to: '/stuff/understudents',
          
        }},
        {item:{
            label: '桃李天下',
            to: '/stuff/graduatestudents',
        }},
    ]
    }, {
    label: '科学研究',
    to: '/research/directions',
    items: [
        {item:{
            label: '研究方向',
            to: '/research/directions',
        }},
        {item:{
            label: '科研成果',
            to: '/research/results/output',
        }},
        {item:{
            label: '科研项目',
            to: '/research/projects',
        }},
        {item:{
            label: '科研支撑',
            to: '/research/situations',
        }},
    ]
    }, {
        label: '人才培养',
    to: '/cultivate/course',
    items: [
        {item:{
            label: '课程建设',
            to: '/cultivate/course',
        }},
        {item:{
            label: '教学改革',
            to: '/cultivate/teach',
        }},
        {item:{
            label: '学科竞赛',
            to: '/cultivate/competitions',
        }},
        {item:{
            label: '教学奖励',
            to: '/cultivate/awards',
        }},
        {item:{
            label: '团队建设',
            to: '/cultivate/team',
        }},
    ]
    }, {
        label: '资源共享',
    to: '/resources/database',
    items: [
        {
            item:{
            label: '数据库',
            to: '/resources/database',
        }
        },
        {
            item:{
            label: '代码',
            to:'/resources/codes',
        }
    },
    ]
    }, {
        label: '新闻动态',
        to:'/news'
    }, {
        label: '加入我们',
        to:'/about'
    }]

// import axios from 'axios'

// const img1=ref()
// const img2=ref()

// const jsondata =await axios.get("http://59.64.5.189:3001/appheader")

// onMounted(async ()=>{
//     img1.value =  jsondata.data.img_urls[0]
//     img2.value= jsondata.data.img_urls[2]
// })



</script>

<template>
    <div class="flex space-x-5 items-center">
        <NuxtLink to="/" class="m-3 max-w-full h-auto object-contain">
            <NuxtImg src="http://59.64.5.189:3001/public/img/header/bjtu.png" alt="logo"></NuxtImg>
        </NuxtLink>
    </div>


    <UHorizontalNavigation :links="links"
        class="flex justify-between w-full border-b bg-bjtu_blue h-full border-gray-200 dark:border-gray-800">
        <template #default="{ link }">
            <span class=" flex-1 w-64 flex items-center justify-center text-center text-2xl group-hover:text-bjtu_blue relative
            text-white">
                <div v-if="!link.items">
                    {{ link.label }}
                </div>
                <div v-else>
                    <UDropdown :items="link.items" mode="hover" :popper="{ placement: 'bottom', offsetDistance: 0 }">
                        {{ link.label }}
                        <template #item="{item}">
                            <div>
                                <NuxtLink :to="link.to">
                                    {{ item.label }}
                                </NuxtLink>
                            </div>
                        </template>
                    </UDropdown>
                </div>

            </span>

        </template>
    </UHorizontalNavigation>
</template>
