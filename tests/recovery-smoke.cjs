// Against a local built frontend, with all API traffic intercepted before it leaves Chrome.
// Set PLAYWRIGHT_MODULE and CHROME_BIN if playwright-core/Chromium are installed elsewhere.
const {chromium} = require(process.env.PLAYWRIGHT_MODULE || 'playwright-core')
const {readFileSync,readdirSync,mkdirSync} = require('node:fs')
const {strict:assert} = require('node:assert')
const base = 'http://127.0.0.1:18473'
;(async () => {
  const browser = await chromium.launch({executablePath:process.env.CHROME_BIN, headless:true})
  try {
    const page = await browser.newPage(), errors = [], writes = []
    async function snapshot(name) {
      if (!process.env.SNAPSHOT_DIR) return
      mkdirSync(process.env.SNAPSHOT_DIR,{recursive:true})
      await page.waitForLoadState('networkidle')
      await page.evaluate(() => document.fonts.ready)
      await page.screenshot({path:`${process.env.SNAPSHOT_DIR}/${name}.png`,fullPage:true,animations:'disabled',caret:'hide'})
    }
    let projects = [{ID:5,name:'模拟项目',time:'2026',source:'测试'}]
    const news = [{id:1,title:'模拟新闻',time:'2026-01-01T00:00:00Z',imgs:[],abstract:'内容'}]
    page.on('pageerror',e => errors.push(e.message))
    await page.route('**/*', async r => {
      const url = new URL(r.request().url()), path = url.pathname
      if (url.origin !== base) return r.abort()
      if (path.startsWith('/myhome')) {
        if(path.endsWith('.css')) return r.fulfill({contentType:'text/css',body:readFileSync('admin/admin.css')})
        const js = path.endsWith('/admin.js')
        return r.fulfill({contentType:js?'text/javascript':'text/html',body:readFileSync(js?'admin/admin.js':'admin/index.html')})
      }
      if (!path.startsWith('/backend/')) return r.continue()
      const key = path.slice(9)
      if(key==='content')return r.fulfill({json:{key:url.searchParams.get('key'),html:'<p>已发布测试正文</p>',revision:1}})
      if(key==='admin/upload-policy') return r.fulfill({json:{images:['.png','.jpg','.webp','.gif'],documents:['.docx','.pdf'],imageBytes:64*1048576,documentBytes:128*1048576,textBytes:8*1048576}})
      if (r.request().method() === 'POST') {
        assert.equal(r.request().headers()['x-visint-request'],'admin')
        writes.push(key)
        if (key === 'admin/records/project') projects.push({ID:6,...r.request().postDataJSON()})
        return r.fulfill({json:{}})
      }
      if (key.startsWith('public/md/')) {errors.push('网页读取了源文档：'+key);return r.abort()}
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
      if (['/article','/profile','/about','/cultivate/course','/research/results/paper'].includes(path))await page.locator('.native-prose p').first().waitFor()
      await snapshot(file.replaceAll('/','--').replace('.vue',''))
    }
    await page.goto(base+'/myhome/research/project')
    await page.locator('[name=username]').fill('fixture')
    await page.locator('[name=password]').fill('fixture')
    await page.getByRole('button',{name:'登录',exact:true}).click()
    await page.getByText('#5 模拟项目').waitFor()
    await snapshot('admin-project')
    await page.getByRole('button',{name:'新增记录'}).click()
    await page.locator('#record [name=name]').fill('新项目')
    await page.getByRole('button',{name:'保存记录'}).click()
    await page.getByText('#6 新项目').waitFor()
    await page.locator('#search').fill('新项目')
    assert.equal(await page.locator('#list li').count(),1)
    await page.locator('#search').fill('')
    page.on('dialog', d=>d.accept())
    await page.locator('[name=op]').selectOption('markdown')
    await page.locator('[name=target]').fill('md/fixture.md')
    await page.locator('#importText').setInputFiles({name:'介绍.txt',mimeType:'text/plain',buffer:Buffer.from('\ufeff第一段\r\n第二段','utf16le')})
    await page.waitForFunction(()=>document.querySelector('[name=content]').value==='第一段\n第二段')
    await page.locator('[name=op]').selectOption('upload')
    await page.locator('[name=target]').fill('img/fixture')
    await page.locator('[name=file]').setInputFiles(['甲.png','乙.png'].map(name=>({name,mimeType:'image/png',buffer:Buffer.from('fixture')})))
    await page.getByRole('button',{name:'执行'}).click()
    await page.waitForFunction(()=>document.querySelector('#assetResult').textContent.includes('乙.png'))
    assert.deepEqual(writes,['admin/login','admin/records/project','admin/media/images','admin/media/images'])
    assert.deepEqual(errors,[])
    console.log(`PASS ${routes.length} public routes; admin deep link, login, list and create with mock API`)
  } finally {await browser.close()}
})().catch(e=>{console.error(e);process.exitCode=1})
