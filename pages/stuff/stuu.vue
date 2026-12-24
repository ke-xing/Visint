<script setup>
const api = useContentApi()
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

const under = ref([]);
const master = ref([]);
const phd = ref([]);



const jsondata = await api.get('students');

let t_data = jsondata;

onMounted(async () => {
  t_data.forEach((student) => {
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
      <AppSider :data="data" class="w-full"></AppSider>
    </div>
    <div class="flex-col p-4 w-full">
      <div class="text-4xl font-bold m-4 pt-8">博士研究生</div><hr>
      <div class="grid grid-cols-3 gap-4 p-16">
        <div
          v-for="(image, index) in phd"
          :key="index"
          class=" w-52 h-72 justify-center items-center"
        >
          <div class="text-center text-lg">
            <img loading="lazy" decoding="async"
              :src="image.img || image.img_url"
              class=" p-3 object-cover w-52 h-72" />
            {{ image.name }}
          </div>
        </div>
      </div>
      <div class="text-4xl font-bold m-4 pt-8">硕士研究生</div><hr>
      <div class="grid grid-cols-3 gap-4 p-16">
        <div
          v-for="(image, index) in master"
          :key="index"
          class=" w-52 h-72 justify-center items-center"
        >
          <div class="text-center text-lg">
            <img loading="lazy" decoding="async"
              :src="image.img || image.img_url"
              class="p-3 object-cover w-52 h-72" />
            {{ image.name }}
          </div>
        </div>
      </div>
      <div class="text-4xl font-bold m-4 pt-8">本科生</div><hr>
      <div class="grid grid-cols-3 gap-4 p-16">
        <div
          v-for="(image, index) in under"
          :key="index"
          class=" w-52 h-72 justify-center items-center"
        >
          <div class="text-center text-lg">
            <img loading="lazy" decoding="async"
              :src="image.img || image.img_url"
              class="p-3 object-cover w-52 h-72" />
            {{ image.name }}
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
