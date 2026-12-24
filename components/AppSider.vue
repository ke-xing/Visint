<script setup lang="ts">
defineProps(["data"]);
</script>

<template>
  <div class="section-nav flex flex-col h-full w-full border-bjtu_blue">
    <nav class="compact-sections" :aria-label="data.name">
      <template v-for="link in data.links" :key="link.to">
        <NuxtLink :to="link.to">{{ link.label }}</NuxtLink>
        <NuxtLink v-for="entry in (link.items || []).filter(e => e.item?.to && e.item.to !== link.to)" :key="entry.item.to" :to="entry.item.to">{{ entry.item.label }}</NuxtLink>
      </template>
    </nav>
    <div class="flex bg-bjtu_blue text-3xl text-white w-full h-32 items-center ">
      &nbsp;&nbsp;&nbsp;&nbsp;&nbsp;{{ data.name }}
    </div>
    <UVerticalNavigation :links="data.links" class="h-full" :ui="{ active: 'before:bg-blue-100' }">
      <template #default="{ link }">
        <span
          class="w-full h-full text-2xl group-hover:text-primary relative"
          
        >
          <div v-if="!link.items" class="flex items-center justify-start">
            &nbsp;&nbsp;
            <svg width="10" height="40">
              <rect width="10" height="40" style="fill: #4874cb" /></svg
            >&nbsp;
            {{ link.label }}
            <UIcon name="i-flowbite:angle-right-outline" class="w-5 h-5" />
          </div>

          <div v-else>
            <UDropdown
              :items="link.items"
              mode="hover"
              :popper="{ placement: 'right', offsetDistance: 0 }"
            >
              <div class="flex items-center justify-start">
                &nbsp;&nbsp;
                <svg width="10" height="40">
                  <rect width="10" height="40" style="fill: #4874cb" /></svg
                >&nbsp;
                {{ link.label }}
                <UIcon name="i-flowbite:angle-right-outline" class="w-5 h-5" />
              </div>
              <template #item="{ item }">
                <NuxtLink :to="item.to">
                  <div class="flex items-center justify-start">
                    &nbsp;&nbsp;
                    <svg width="5" height="20">
                      <rect width="5" height="20" style="fill: #4874cb" /></svg
                    >&nbsp;
                    {{ item.label }}
                    <UIcon
                      name="i-flowbite:angle-right-outline"
                      class="w-3 h-3"
                    />
                  </div>
                </NuxtLink>
              </template>
            </UDropdown>
          </div>
        </span>
      </template>
    </UVerticalNavigation>
  </div>
</template>
