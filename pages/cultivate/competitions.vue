<script setup>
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
</script>

<template>
    <div class="flex">
        <div class="w-1/3 h-96 flex justify-start">
            <AppSider :data="data" class="w-full"></AppSider>
        </div>
        <div class="flex-col p-4 w-full">
            待补充
        </div>
    </div>
</template>
