<script setup>
const data = {
  links: [
    {
      label: "课程建设",
      to: "/cultivate/course",
    },
    {
      label: "教学改革",
      to: "/cultivate/teach",
    },
    {
      label: "学科竞赛",
      to: "/cultivate/competitions",
    },
    {
      label: "教学奖励",
      to: "/cultivate/awards",
    },
    {
      label: "团队建设",
      to: "/cultivate/team",
    },
  ],
  name: "人才培养",
};
import axios from "axios";
const awards2 = ref([]);

const awards3 = ref([]);

const items = [
  {
    label: "教师",
  },
  {
    label: "学生",
  },
];

const page = ref(0);

function onChange(index) {
  page.value = index;
}

import markdownIt from "markdown-it";
import { onMounted } from "vue";

const md = markdownIt({ html: true });
const jsondata = await axios.get("http://59.64.5.189:3001/awards");

let t_data = jsondata.data;

onMounted(async () => {
  for (const element of t_data) {
    if (element.category != "award1") {
      const response = await fetch(element.md);
      const text = await response.text();
      element.profile = md.render(text);
    }
  }

  t_data.forEach((award) => {
    if (award.category === "award2") {
      awards2.value.push(award);
    } else if (award.category === "award3") {
      awards2.value.push(award);
    }
  });
});
</script>

<template>
  <div class="flex">
    <div class="w-1/3 h-96 flex justify-start">
      <AppSider :data="data" class="w-full"></AppSider>
    </div>
    <div class="flex-col p-4 w-full">

      <div class="flex-col w-full m-4">
        <Card
          v-for="award in awards2"
          :info="award"
          :key="award.id"
          class="w-full"
        >
        </Card>
      </div>
     
    </div>
  </div>
</template>
