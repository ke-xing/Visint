// Resolve historical database URLs against the configured deployment rather than fetching
// arbitrary document hosts. Capture runtime config during setup, not in an async callback.
export function useContentApi() {
  const base = useRuntimeConfig().public.apiBase.replace(/\/$/, '')
  function documentPath(value) {
    const path = String(value || '').replace(/^https?:\/\/icit\.bjtu\.edu\.cn\/backend\/public\/|^\/?backend\/public\/|^\/?public\//, '')
    if (!/^md\/[^?#\\]+\.md$/i.test(path) || path.split('/').includes('..')) throw Error('无效的文档地址')
    return `${base}/public/${path}`
  }
  return {
    get: endpoint => $fetch(`${base}/${endpoint}`, {retry:0,timeout:12000}),
    text: path => $fetch(documentPath(path), {responseType:'text',retry:0,timeout:12000})
  }
}
