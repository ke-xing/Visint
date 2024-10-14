// plugins/docx-preview.client.js
import { defineNuxtPlugin } from '#app';
import VueOfficeDocx from '@vue-office/docx';

export default defineNuxtPlugin((nuxtApp) => {
  if (process.client) {
    nuxtApp.vueApp.component('VueOfficeDocx', VueOfficeDocx);
  }
});