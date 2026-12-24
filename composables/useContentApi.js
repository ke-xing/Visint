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
    async profiles(rows, renderer) {
      let next = 0
      await Promise.all(Array.from({length: Math.min(rows.length, 5)}, async () => {
        while (next < rows.length) {
          const row = rows[next++]
          try {row.profile = renderer.render(await $fetch(documentPath(row.md), {responseType:'text',retry:0,timeout:12000}))}
          catch {row.profile = renderer.render(row.name || '')}
        }
      }))
    },
    get: endpoint => $fetch(`${base}/${endpoint}`, {retry:0,timeout:12000}),
    text: path => $fetch(documentPath(path), {responseType:'text',retry:0,timeout:12000})
  }
}
