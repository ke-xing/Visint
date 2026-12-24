// Run against the isolated public preview. Use desktop browser CSS pixels, not panel pixels.
const {chromium} = require(process.env.PLAYWRIGHT_MODULE || 'playwright-core')
const assert = require('node:assert/strict')
;(async ()=>{
  const browser=await chromium.launch({executablePath:process.env.CHROME_BIN})
  try {
    const page=await browser.newPage()
    for(const path of ['/','/news','/research/projects','/resources/codes']){
      await page.goto('http://localhost:18480'+path,{waitUntil:'domcontentloaded'})
      await page.getByText('常用链接：').waitFor()
      for(const [width,height] of [[1366,768],[1920,1080],[2560,1440],[3440,1440],[3840,2160],[390,844]]){
        await page.setViewportSize({width,height})
        await page.evaluate(()=>new Promise(r=>requestAnimationFrame(()=>requestAnimationFrame(r))))
        const m=await page.evaluate(()=>{
          const root=document.documentElement
          const box=sel=>document.querySelector(sel).getBoundingClientRect()
          return {viewport:root.clientWidth,overflow:root.scrollWidth-root.clientWidth,
            widths:['.site-shell','header','main','main > :first-child','footer'].map(s=>box(s).width),
            bottom:box('footer').bottom,height:innerHeight}
        })
        assert(m.widths.every(w=>Math.abs(w-m.viewport)<=1),`${path} ${width}: ${JSON.stringify(m)}`)
        assert(m.overflow<=1 && m.bottom>=m.height-1,`${path} ${width}: ${JSON.stringify(m)}`)
        if(path==='/news'){
          await page.locator('.news-card').first().waitFor()
          const heights=await page.locator('.news-card').evaluateAll(cards=>cards.map(c=>c.getBoundingClientRect().height))
          assert(Math.max(...heights)-Math.min(...heights)<=1,`unequal news cards at ${width}: ${heights}`)
          assert(await page.locator('.news-card').evaluateAll(cards=>cards.every((c,i)=>!i||c.getBoundingClientRect().top>=cards[i-1].getBoundingClientRect().bottom)),`news cards are not a single column at ${width}`)
        }
      }
      console.log(`PASS ${path}: full-width shell and content, no horizontal overflow, footer reaches viewport bottom`)
    }
  }finally {await browser.close()}
})().catch(e=>{console.error(e);process.exitCode=1})
