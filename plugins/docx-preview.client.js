// plugins/docx-preview.client.js
import { defineNuxtPlugin } from '#app';
import VueOfficeDocx from '@vue-office/docx/lib/v3/vue-office-docx.mjs';
import '@vue-office/docx/lib/v3/index.css';

export default defineNuxtPlugin((nuxtApp) => {
  if (process.client) {
    nuxtApp.vueApp.component('VueOfficeDocx', VueOfficeDocx);
  }
});
