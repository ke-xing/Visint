<script setup>
const apiBase = useRuntimeConfig().public.apiBase
const data = {
  links: [
    {
      label: "师资力量",
      to: "/stuff/teachers",
    },
    {
      label: "学生培养",
      to: "/stuff/understudents",
    },
    {
      label: "桃李天下",
      to: "/stuff/graduatestudents",
    },
  ],
  name: "研究人员",
};

import markdownIt from "markdown-it";
import { onMounted } from "vue";
import axios from "axios";
import StudentCard from "~/components/StudentCard.vue";

const md = markdownIt({ html: true });

const under = ref([]);
const master = ref([]);
const phd = ref([]);

const jsondata = await axios.get(`${apiBase}/students`);

let t_data = jsondata.data;

onMounted(async () => {
  for (const element of t_data) {
    const response = await axios.get(element.md);
    const text = response.data;
    element.profile = md.render(text);
  }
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
  <div class="flex">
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
