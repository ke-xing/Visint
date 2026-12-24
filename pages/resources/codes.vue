<script setup>
const data = {
    links: [
        {

            label: '数据集',
            to: '/resources/database',

        },
        {

            label: '代码集',
            to: '/resources/codes',

        },
    ],
    name: '资源共享'
}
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
