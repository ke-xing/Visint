// https://nuxt.com/docs/api/configuration/nuxt-config
export default defineNuxtConfig({
  app:{
      head: {
        title:'智能技术创新研究中心(ICIT)',
  },

  
  },
  compatibilityDate: '2024-04-03',
  devtools: { enabled: true },
  modules: [
    '@nuxt/ui',
    '@nuxt/image',
    '@nuxtjs/tailwindcss',

  ],
  ssr:false,
  runtimeConfig: { public: { apiBase: '/backend' } },
  css: [
    '~/assets/css/tailwind.css', // 如果你有自定义的 Tailwind CSS 文件
    'github-markdown-css'
  ],
})
