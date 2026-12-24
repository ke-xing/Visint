// Against a local built frontend, with all API traffic intercepted before it leaves Chrome.
// Set PLAYWRIGHT_MODULE and CHROME_BIN if playwright-core/Chromium are installed elsewhere.
const {chromium} = require(process.env.PLAYWRIGHT_MODULE || 'playwright-core')
const {readFileSync,readdirSync} = require('node:fs')
const {strict:assert} = require('node:assert')
const base = 'http://127.0.0.1:18473'
;(async () => {
  const browser = await chromium.launch({executablePath:process.env.CHROME_BIN, headless:true})
  try {
    const page = await browser.newPage(), errors = [], writes = []
    let projects = [{ID:5,name:'模拟项目',time:'2026',source:'测试'}]
    const news = [{id:1,title:'模拟新闻',time:'2026-01-01T00:00:00Z',imgs:[],abstract:'内容'}]
    page.on('pageerror',e => errors.push(e.message))
    await page.route('**/*', async r => {
      const url = new URL(r.request().url()), path = url.pathname
      if (url.origin !== base) return r.abort()
      if (path.startsWith('/myhome')) {
        const js = path.endsWith('/admin.js')
        return r.fulfill({contentType:js?'text/javascript':'text/html',body:readFileSync(js?'admin/admin.js':'admin/index.html')})
      }
      if (!path.startsWith('/backend/')) return r.continue()
      const key = path.slice(9)
      if (r.request().method() === 'POST') {
        writes.push(key)
        if (key === 'addproject') projects.push({ID:6,...r.request().postDataJSON()})
        return r.fulfill({json:{}})
      }
      if (key.startsWith('public/md/')) return r.fulfill({body:'模拟正文'})
      const data = {index:{img_urls:[]},profile:{img_urls:[]},news,project:projects,getnewsbyid:news[0]}
      return r.fulfill({json:data[key] ?? []})
    })
    const routes = readdirSync('pages',{recursive:true}).filter(n=>n.endsWith('.vue'))
    for (const file of routes) {
      const path = file === 'index.vue' ? '/' : '/'+file.slice(0,-4)
      await page.goto(base+path+(path === '/article'?'?id=1':''))
      await page.getByText('常用链接：').waitFor()
      if (path === '/research/projects') await page.getByText('模拟项目').waitFor()
      if (['/','/news','/article'].includes(path)) await page.getByText('模拟新闻').first().waitFor()
    }
    await page.goto(base+'/myhome/research/project')
    await page.locator('[name=username]').fill('fixture')
    await page.locator('[name=password]').fill('fixture')
    await page.getByRole('button',{name:'登录',exact:true}).click()
    await page.getByText('#5 模拟项目').waitFor()
    await page.getByRole('button',{name:'新增记录'}).click()
    await page.locator('#record [name=name]').fill('新项目')
    await page.getByRole('button',{name:'保存记录'}).click()
    await page.getByText('#6 新项目').waitFor()
    assert.deepEqual(writes,['admin/login','addproject'])
    assert.deepEqual(errors,[])
    console.log(`PASS ${routes.length} public routes; admin deep link, login, list and create with mock API`)
  } finally {await browser.close()}
})().catch(e=>{console.error(e);process.exitCode=1})
