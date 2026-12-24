export function useContentApi() {
  const base = useRuntimeConfig().public.apiBase.replace(/\/$/, '')
  return {get: endpoint => $fetch(`${base}/${endpoint}`, {retry:0,timeout:12000})}
}
