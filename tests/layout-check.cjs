// Against the SSH-forwarded preview; reads only public content. No production writes.
const {chromium}=require(process.env.PLAYWRIGHT_MODULE || 'playwright-core')
;(async()=>{
  const browser=await chromium.launch({executablePath:process.env.CHROME_BIN})
  try {
    for(const width of [390,768,1440]){
      const page=await browser.newPage({viewport:{width,height:900}})
      for(const path of ['/','/stuff/teachers','/research/projects','/news','/research/situations']){
        await page.goto('http://localhost:18480'+path)
        await page.getByText('常用链接：').waitFor()
        if(path==='/stuff/teachers') await page.waitForFunction(()=>document.querySelectorAll('.markdown-body').length>0)
        const info=await page.evaluate(()=>({
          overflow:document.documentElement.scrollWidth-innerWidth,
          jsKiB:Math.round(performance.getEntriesByType('resource').filter(r=>new URL(r.name).pathname.endsWith('.js')).reduce((a,r)=>a+r.decodedBodySize,0)/1024)
        }))
        console.log(width,path,JSON.stringify(info))
        if(process.env.STRICT_LAYOUT && info.overflow>1) throw Error('horizontal overflow')
      }
      await page.close()
    }
  }finally{await browser.close()}
})().catch(e=>{console.error(e);process.exitCode=1})
