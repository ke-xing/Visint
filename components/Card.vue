<script setup>
defineProps(['info'])

</script>

<template>
    <UCard>
        <div class="profile-row flex items-center justify-center m-4">
            <div class="w-52 h-52 m-4">
                <NuxtLink :to="info.link">
                    <img loading="lazy" decoding="async" :src="info.img" :alt="info.name"
                        class="w-full h-full object-contain hover:opacity-75 transition duration-300" />
                </NuxtLink>
            </div>
            <div class="w-full m-4">
                <p v-html="info.profile" class="break-all w-full markdown-body"></p>
            </div>
        </div>
    </UCard>
</template>
