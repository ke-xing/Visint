<script setup>
const api = useContentApi()
import {sections} from '~/utils/navigation'
const data = sections.stuff

import { onMounted } from "vue";

import StudentCard from "~/components/StudentCard.vue";


const under = ref([]);
const master = ref([]);
const phd = ref([]);

const jsondata = await api.get('students');

let t_data = jsondata;

onMounted(async () => {
  t_data.sort((a,b) => a.grade-b.grade).forEach((student) => {
    if (student.category === "phd") {
      phd.value.push(student);
    } else if (student.category === "master") {
      master.value.push(student);
    } else if (student.category === "undergraduate") {
      under.value.push(student);
    }
  });
});
</script>

<template>
  <div class="section-layout flex">
    <div class="w-1/3 h-72 flex justify-start">
      <AppSider :data="data" class="w-full h-64"></AppSider>
    </div>
    <div class="flex-col w-full p-4">
      <div class="text-4xl font-bold m-4 pt-8">博士研究生</div>
      <hr />
      <StudentCard
        v-for="stu in phd"
        :info="stu"
        :key="stu.ID"
        class="w-full"
      ></StudentCard>

      <div class="text-4xl font-bold m-4 pt-8">硕士研究生</div>
      <hr />
      <StudentCard
        v-for="stu in master"
        :info="stu"
        :key="stu.ID"
        class="w-full"
      ></StudentCard>

      <div class="text-4xl font-bold m-4 pt-8">本科生</div>
      <hr />
      <StudentCard
        v-for="stu in under"
        :info="stu"
        :key="stu.ID"
        class="w-full"
      ></StudentCard>
    </div>
  </div>
</template>
