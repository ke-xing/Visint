<script setup>
defineProps(['info'])

</script>

<template>
    <UCard>
        <div class="profile-row flex items-center justify-center m-4">
            <div class="w-48 h-48 m-4">
                <NuxtLink :to="info.link">
                    <img loading="lazy" decoding="async" :src="info.img" :alt="info.name"
                        class="w-full h-full object-cover hover:opacity-75 transition duration-300" />
                </NuxtLink>
            </div>
            <div class="w-full m-4">
                <PublishedBody :content-key="`student/${info.ID ?? info.id}`" />
            </div>
        </div>
    </UCard>
</template>
