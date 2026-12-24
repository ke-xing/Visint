// Rewritten against the recovered Go handlers. Serve on the backend's HTTPS origin.
const $ = selector => document.querySelector(selector)
// Only preview deployments insert this meta tag. No privileged session is issued.
const browsing = !!document.querySelector('meta[name="visint-preview"][content="readonly"]')
const types = {
  teacher: ['教师', 'teachers', 'name link rank', 'content img md'],
  student: ['学生', 'students', 'name category grade', 'content img md'],
  gradua: ['毕业生', 'gradua', 'name category grade work major', ''],
  news: ['新闻', 'news', 'title abstract', 'time'],
  award: ['科技奖励', 'awards', 'name rank', 'content img md'],
  project: ['科研项目', 'project', 'name time source', ''],
  composition: ['学科竞赛', 'composition', 'name time teacher award', ''],
  teachaward: ['教学奖励', 'teachawards', 'name time grade level man rank', '']
}
const labels = {name:'名称',link:'个人主页',rank:'排序',category:'类别',grade:'年级 / 奖项',content:'正文',img:'图片地址',md:'文档路径',work:'毕业去向',major:'专业',title:'标题',abstract:'摘要',folder:'新闻图片目录',time:'时间',source:'项目来源',teacher:'指导教师',award:'奖项',level:'级别',man:'完成人'}
const msg = value => { $('#message').textContent = value }
let policy
const assets = $('#assets').elements
function assetControls() {
  const op = assets.op.value, image = ['upload','avatar'].includes(op), upload = image || op === 'docx'
  assets.file.parentElement.hidden = !upload
  assets.file.multiple = op === 'upload'
  assets.file.accept = (image ? policy.images : policy.documents).join(',')
  assets.filename.parentElement.hidden = op !== 'delete'
  $('#textTools').hidden = op !== 'markdown'
  $('#textCount').textContent=`${assets.content.value.length} 字符`
  $('#policyHint').textContent = upload ? `支持 ${assets.file.accept}，每个文件最多 ${(image ? policy.imageBytes : policy.documentBytes)/1048576} MiB。${op === 'upload' ? '可多选，按顺序上传；同名将替换。' : ''}` :
    op === 'markdown' ? `导入后可修改，保存上限 ${policy.textBytes/1048576} MiB（UTF-8）。CSV/TSV 按文本导入。` : ''
}
assets.op.onchange = () => {assets.file.value=''; assetControls()}
async function importText() {
  const file = $('#importText').files[0]
  if (!file) return
  if (file.size>policy.textBytes*2) throw Error('源文件过大，请分段导入')
  const bytes = new Uint8Array(await file.arrayBuffer()), encoding = $('#encoding').value
  const candidates = encoding!=='auto' ? [encoding] : bytes[0]===255 && bytes[1]===254 ? ['utf-16le'] : bytes[0]===254 && bytes[1]===255 ? ['utf-16be'] : ['utf-8','gb18030']
  let text
  for (const enc of candidates) {try {text=new TextDecoder(enc,{fatal:true}).decode(bytes); break} catch {}}
  if (text === undefined || text.includes('\0')) throw Error('无法识别文本编码，请手动选择，或另存为 UTF-8')
  text = text.replace(/\r\n?/g,'\n')
  if (new Blob([text]).size>policy.textBytes) throw Error('转换为 UTF-8 后超出正文上限')
  if (assets.content.value && !confirm('替换编辑框中的内容？服务器正文尚不会改变。')) return
  assets.content.value = text; assets.content.dispatchEvent(new Event('input'));msg('文本已导入。请检查内容，然后保存。')
}
// Known routes from the deployment inventory. Markdown and image sections share one editor.
const pages = {
  overview:['工作台','overview'],
  home:['首页图片','list','img/index'],profile:['中心简介','markdown','md/profile/profile.md'],
  news:['新闻','news'],about:['加入我们','markdown','md/joinus.md'],
  'stuff/teacher':['师资力量','teacher'],'stuff/student':['学生培养','student'],'stuff/gradua':['桃李天下','gradua'],
  'research/project':['科研项目','project'],'research/support':['科研支撑','list','img/situations/imgs1'],
  'research/direction':['研究方向','markdown','md/directions.md'],'research/results/award':['科技奖励','award'],
  'research/results/output':['科研成果','markdown','md/results/output.md'],
  'research/results/paper':['科研论文','markdown','md/results/papers.md'],'research/results/patent':['专利软著','markdown','md/results/patents.md'],
  'cultivate/team':['团队建设','markdown','md/team.md'],'cultivate/award':['教学奖励','teachaward'],
  'cultivate/course':['课程建设','markdown','md/course.md'],'cultivate/teach':['教学改革','markdown','md/revolution.md'],
  'cultivate/competition':['学科竞赛','composition'],'resource/code':['代码集','placeholder'],'resource/data':['数据集','placeholder']
}
const groups={overview:'工作空间',home:'中心概况',profile:'中心概况',about:'中心概况',news:'中心概况',stuff:'研究人员',research:'科学研究',cultivate:'人才培养',resource:'资源共享'}
const sectionOf=path=>groups[path.split('/')[0]]
let dirty=false, activePage='', allRows=[], pageNumber=1
const pageSize=12
function discard(){return !dirty || confirm('有尚未保存的修改，确定放弃吗？')}
function go(path){
  if(!discard()){$('#page').value=activePage;return}
  history.pushState({},'',`/myhome/${path}`);openPage().catch(err=>msg(err.message))
}
for(const group of new Set(Object.values(groups))){
  const h=document.createElement('h3');h.textContent=group;$('#nav').append(h)
  for(const [path,[label]] of Object.entries(pages).filter(([p])=>sectionOf(p)===group)){
    $('#page').add(new Option(label,path))
    const a=document.createElement('a');a.href='/myhome/'+path;a.dataset.path=path;a.textContent=label
    a.onclick=e=>{if(e.ctrlKey||e.metaKey||e.shiftKey)return;e.preventDefault();go(path)};$('#nav').append(a)
  }
}
async function overview(){
  $('#overview').hidden=false;$('#metrics').replaceChildren();$('#recent').replaceChildren()
  await Promise.all([['news','news'],['stuff/teacher','teachers'],['stuff/student','students'],['research/project','project']].map(async([path,endpoint])=>{
    const card=document.createElement('button'),count=document.createElement('strong'),label=document.createElement('span')
    count.textContent='…';label.textContent=pages[path][0];card.append(count,label);card.onclick=()=>go(path);$('#metrics').append(card)
    try {
      const rows=(await (await api(endpoint)).json()) || [];if(!card.isConnected)return
      count.textContent=rows.length
      if(path==='news')for(const row of [...rows].sort((a,b)=>Date.parse(b.time)-Date.parse(a.time)).slice(0,5)){
        const li=document.createElement('li'),link=document.createElement('a'),date=document.createElement('time')
        link.href='/article?id='+encodeURIComponent(row.id);link.target='_blank';link.rel='noopener';link.textContent=row.title
        date.textContent=(row.time||'').slice(0,10);li.append(link,date);$('#recent').append(li)
      }
    }catch{count.textContent='暂不可用'}
  }))
  if(activePage==='overview')msg('')
}
function publicAsset(value) {
  if(typeof value!=='string' || !value) return null
  try {
    const url=new URL(value.replace(/^(?:\.\/)?(?:public\/)?(img|md)\//,'/backend/public/$1/'),location.origin)
    if(url.origin!==location.origin && url.origin!=='https://icit.bjtu.edu.cn') return null
    return url.pathname.startsWith('/backend/public/') ? url.pathname : null
  }catch{return null}
}
function showImages(parent, items) {
  for(const item of items || []) {
    const url=publicAsset(item?.url || item); if(!url) continue
    const link=document.createElement('a');link.href=url;link.target='_blank';link.rel='noopener'
    const img=document.createElement('img');img.src=url;img.alt=item.des || '查看原图';img.loading='lazy'
    img.style.cssText='width:10rem;height:7rem;object-fit:contain;vertical-align:middle;margin:.4rem'
    link.append(img);parent.append(link)
  }
}
function recordPreview(row,kind) {
  const detail=document.createElement('details'),summary=document.createElement('summary')
  summary.textContent=`#${row.ID ?? row.id} ${row.name ?? row.title}`;detail.append(summary)
  detail.addEventListener('toggle',()=>{
    if(!detail.open || detail.children.length>1)return
    const fields=document.createElement('dl');detail.append(fields)
    for(const [key,value] of Object.entries(row)){
      if(!['string','number'].includes(typeof value) || value==='')continue
      const term=document.createElement('dt'),desc=document.createElement('dd')
      term.textContent=({...labels,ID:'编号',id:'编号',views:'阅读次数',profile:'简介',CreatedAt:'创建时间',UpdatedAt:'更新时间'})[key] || key
      desc.textContent=String(value);fields.append(term,desc)
    }
    showImages(detail,[row.img,...(row.imgs || [])])
    const doc=publicAsset(row.md)
    if(doc){
      const link=document.createElement('a');link.href=doc;link.textContent='打开原始文档';link.target='_blank';link.rel='noopener';detail.append(link)
      if(/\.md$/i.test(doc)){
        const text=document.createElement('pre');detail.append(text)
        fetch(doc).then(r=>{if(!r.ok)throw Error();return r.text()}).then(v=>text.textContent=v).catch(()=>text.textContent='未能读取正文')
      }else if(kind==='news' && /\.(docx|pdf)$/i.test(doc)){
        const read=document.createElement('a');read.href=`/article?id=${encodeURIComponent(row.id ?? row.ID)}`;read.target='_blank';read.rel='noopener';read.textContent='　在线阅读';detail.append(read)
      }
    }
  })
  return detail
}
async function openPage() {
  let path = location.pathname.replace(/^\/myhome\/?/,'')
  if (!Object.hasOwn(pages,path)) path = 'overview'
  activePage=path;dirty=false;msg('正在加载…')
  $('#page').value = path
  $('#pageTitle').textContent=pages[path][0];$('#groupName').textContent=sectionOf(path)
  for(const a of $('#nav').querySelectorAll('a')){if(a.dataset.path===path)a.setAttribute('aria-current','page');else a.removeAttribute('aria-current')}
  const [,kind,target] = pages[path], records = Object.hasOwn(types,kind)
  $('#overview').hidden=true;$('#pager').hidden=true;$('#searchWrap').hidden=!records;$('#search').value='';pageNumber=1
  $('#pageHelp').textContent=kind==='overview'?'查看网站内容数量，或选择左侧栏目开始工作。':records?'按名称或关键词查找记录，展开即可查看完整资料。':'在这里查看栏目正文和相关素材。'
  $('#resourceTitle').textContent=browsing?'栏目内容':'资源管理'
  for (const el of [$('#type').parentNode,$('#refresh'),$('#create'),$('#list')]) el.hidden = !records
  $('#editor').hidden = true
  $('#assets').parentNode.hidden = kind === 'placeholder' || kind==='overview' || browsing
  $('#assetResult').textContent = ''; $('#assets').reset()
  if(!browsing) assetControls()
  if(browsing) $('#create').hidden = true
  if(kind==='overview')return overview()
  if (records) { $('#type').value = kind; await load(); return }
  if (kind === 'placeholder') { msg('官网此栏目为“待补充”，后端未提供数据接口。'); return }
  if(browsing) {
    const source=kind==='markdown' ? 'public/'+target : path==='home' ? 'index' : 'cultivate/situations/imgs1'
    const response=await api(source)
    const value=kind==='markdown' ? await response.text() : await response.json()
    if($('#page').value!==path) return
    const result=$('#assetResult');result.parentElement.hidden=false;$('#assets').hidden=true
    result.style.whiteSpace='pre-wrap';result.style.overflowWrap='anywhere'
    result.textContent=typeof value==='string'?value:''
    if(value && typeof value!=='string')showImages(result,value.img_urls || value)
    const extras={profile:['profile'],'cultivate/team':['team'],'research/support':['public/md/situations/0.md','public/md/situations/1.md','cultivate/situations/imgs2','cultivate/situations/imgs3'],'research/direction':['image']}
    for(const source of extras[path] || []){
      if($('#page').value!==path)return
      if(source==='image'){showImages(result,['/backend/public/img/directions/0.png']);continue}
      const reply=await api(source), extra=source.endsWith('.md')?await reply.text():await reply.json()
      if($('#page').value!==path)return
      if(typeof extra==='string')result.append('\n',extra,'\n');else showImages(result,extra?.img_urls || extra || [])
    }
    msg(pages[path][0]);return
  }
  const form = $('#assets').elements; form.op.value = kind; form.target.value = target
  assetControls()
  if (kind === 'markdown') {
    const response = await api('public/'+target)
    const text=await response.text()
    if ($('#page').value === path){form.content.value=text;assetControls()}
  }
  msg(pages[path][0])
}
function locked() { $('main').hidden = true; $('#login').hidden = false }
async function api(path, options = {}) {
  if(browsing && ((options.method || 'GET')!=='GET' || path.startsWith('admin/'))) throw Error('只读预览不执行管理操作')
  const r = await fetch(`/backend/${path}`, { cache:'no-store', credentials:'same-origin', ...options,
    headers:{...options.headers,'X-Visint-Request':'admin'} })
  if (r.status === 401 && !browsing) locked()
  if (!r.ok) throw Error(`${r.status}：${(await r.text()).slice(0,350)}`)
  return r
}
const json = data => ({method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(data)})
const guarded = fn => async e => { e?.preventDefault(); try { await fn(e) } catch (err) { msg(err.message) } }
$('#importText').onchange = $('#encoding').onchange = guarded(importText)
$('#login').onsubmit = guarded(async e => {
  await api('admin/login',json(Object.fromEntries(new FormData(e.target))))
  policy = await (await api('admin/upload-policy')).json()
  e.target.reset(); $('#login').hidden = true; $('main').hidden = false; await openPage()
})
let editingId = null
for (const [value,[label]] of Object.entries(types)) $('#type').add(new Option(label,value))
function edit(row) {
  if(!discard())return
  dirty=false
  const kind = $('#type').value
  editingId = row?.id ?? row?.ID ?? null
  $('#heading').textContent = `${browsing?'试填（不保存） ':''}${editingId ? '编辑 #' + editingId : '新增'} · ${types[kind][0]}`
  $('#record button.primary').textContent=browsing?'结束试填（不保存）':'保存记录'
  const fields = $('#fields'); fields.replaceChildren()
  for (const key of (types[kind][2]+' '+(editingId ? '' : types[kind][3])).trim().split(/\s+/)) {
    const label = document.createElement('label')
    const input = document.createElement(key==='category'?'select':['abstract','content'].includes(key) ? 'textarea' : 'input')
    if(key==='category')for(const [value,name] of (kind==='student'?[['phd','博士'],['master','硕士'],['undergraduate','本科']]:[['博士','博士'],['硕士','硕士']]))input.add(new Option(name,value))
    if (key === 'rank' || (kind === 'student' && key === 'grade')) input.type = 'number'
    input.name = key; input.value = row?.[key] ?? (key==='category'?input.options[0].value:'')
    if(kind==='news'&&key==='time'){
      input.type='datetime-local';const d=new Date(row?.time||Date.now());input.value=new Date(+d-d.getTimezoneOffset()*60000).toISOString().slice(0,16)
    }
    input.required=['name','title','category'].includes(key)||(kind==='news'&&['time','abstract'].includes(key))
    label.append(labels[key]+(input.required?' *':''),input); fields.append(label)
  }
  $('#editor').hidden = false
  fields.querySelector('input,textarea,select')?.focus()
}
async function load() {
  const requested=activePage
  const kind = $('#type').value
  $('#editor').hidden = true; $('#list').replaceChildren()
  const rows = await (await api(types[kind][1])).json()
  if (kind !== $('#type').value || requested!==activePage) return
  allRows=rows||[];renderList()
}
function renderList(){
  const kind=$('#type').value,term=$('#search').value.trim().toLowerCase()
  const rows=allRows.filter(r=>!term||Object.values(r).some(v=>typeof v!=='object'&&String(v).toLowerCase().includes(term)))
  const pagesCount=Math.max(1,Math.ceil(rows.length/pageSize));pageNumber=Math.min(pageNumber,pagesCount)
  $('#list').replaceChildren();$('#pager').hidden=!rows.length
  $('#range').textContent=`${pageNumber} / ${pagesCount} 页 · 共 ${rows.length} 条`
  $('#prev').disabled=pageNumber===1;$('#next').disabled=pageNumber===pagesCount
  for (const row of rows.slice((pageNumber-1)*pageSize,pageNumber*pageSize)) {
    const id = row.ID ?? row.id
    const li = document.createElement('li')
    li.append(recordPreview(row,kind))
    if(browsing) {
      const trial=document.createElement('button');trial.textContent='试填编辑表单'
      trial.onclick=()=>edit(row);li.append(trial);$('#list').append(li);continue
    }
    for (const [label,fn] of [['编辑',()=>edit(row)],['删除', async ()=>{
      if (!confirm(`删除 #${id} ${row.name ?? row.title}？`)) return
      await api(`admin/del${kind}?${new URLSearchParams({id})}`,{method:'DELETE'}); await load()
    }]]) {
      const button = document.createElement('button'); button.textContent = label
      button.onclick = guarded(fn); li.append(button)
    }
    if(kind === 'news') {
      const button=document.createElement('button');button.textContent='上传或替换文档'
      button.onclick=()=>{assets.op.value='docx';assets.target.value=id;assetControls();assets.file.click()}
      li.append(button)
    }
    if (['teacher','student','award'].includes(kind) && row.md) {
      const button=document.createElement('button');button.textContent='编辑正文'
      button.onclick=guarded(async()=>{
        const path=String(row.md).replace(/^https?:\/\/icit\.bjtu\.edu\.cn\/backend\/public\/|^\/?backend\/public\/|^\/?public\//,'')
        if (!/^md\/[^?#\\]+\.md$/i.test(path) || path.split('/').includes('..')) throw Error('此记录没有可编辑的 Markdown 文档')
        const value=await (await api('public/'+path)).text()
        if (assets.content.value && !confirm('在编辑框中打开此正文？未保存的编辑将被替换。')) return
        assets.op.value='markdown';assets.target.value=path;assets.content.value=value;assetControls();assets.content.focus()
      })
      li.append(button)
    }
    $('#list').append(li)
  }
  msg(rows.length?'':term?'没有匹配的记录，请更换关键词。':'此栏目尚无记录。')
}
$('#search').oninput=()=>{pageNumber=1;renderList()}
$('#prev').onclick=()=>{pageNumber--;renderList()};$('#next').onclick=()=>{pageNumber++;renderList()}
$('#page').onchange = () => go($('#page').value)
window.onpopstate = guarded(async () => {
  if ($('main').hidden)return
  if(!discard()){history.pushState({},'',`/myhome/${activePage}`);return}
  await openPage()
})
$('#type').onchange = guarded(async () => {
  const path = Object.keys(pages).find(key => pages[key][1] === $('#type').value)
  if(!discard()){$('#type').value=pages[activePage][1];return}
  history.pushState({},'',`/myhome/${path}`); await openPage()
})
$('#refresh').onclick = guarded(async()=>{if(discard()){dirty=false;await load()}})
$('#create').onclick = () => edit(null)
$('#cancel').onclick=()=>{if(discard()){dirty=false;$('#editor').hidden=true;$('#create').focus()}}
$('#record').oninput=()=>{dirty=true}
assets.content.oninput=()=>{dirty=true;$('#textCount').textContent=`${assets.content.value.length} 字符`}
for(const button of document.querySelectorAll('[data-format]'))button.onclick=()=>{
  const t=assets.content, s=t.selectionStart, e=t.selectionEnd, selected=t.value.slice(s,e)
  const op=button.dataset.format
  const text=op==='bold'?`**${selected||'重点内容'}**`:
    (s>0&&t.value[s-1]!=='\n'?'\n':'')+(op==='heading'?'## '+(selected||'小标题'):(selected||'列表项').split('\n').map(line=>'- '+line).join('\n'))
  t.setRangeText(text,s,e,'end');t.focus();t.dispatchEvent(new Event('input'))
}
window.addEventListener('beforeunload',e=>{if(dirty){e.preventDefault();e.returnValue=''}})
document.addEventListener('keydown',e=>{
  if((e.ctrlKey||e.metaKey)&&e.key==='Enter'&&e.target.closest('#record,#textTools')){
    e.preventDefault();e.target.closest('form').requestSubmit()
  }
})
$('#record').onsubmit = guarded(async e => {
  if(browsing){dirty=false;$('#editor').hidden=true;msg('试填已结束，没有保存或更改任何记录。');return}
  const kind = $('#type').value, data = Object.fromEntries(new FormData(e.target))
  for (const el of e.target.querySelectorAll('input[type=number]')) data[el.name] = Number(el.value)
  if (editingId) data.id = editingId
  if(kind==='news'&&data.time)data.time=new Date(data.time).toISOString()
  const button=e.target.querySelector('button');if(button.disabled)return;button.disabled=true
  try{
    await api(editingId ? `admin/edit${kind}` : `add${kind === 'gradua' ? 'graduas' : kind}`,json(data))
    dirty=false;await load();msg('记录已保存')
  }finally{button.disabled=false}
})
$('#assets').onsubmit = guarded(async e => {
  const f = new FormData(e.target), op = f.get('op'), target = f.get('target').trim()
  const paths = {list:'index/getimg',upload:'index/upimg',delete:'index/delimg',mkdir:'mkdir',avatar:'index/changeavatar',docx:'docx',markdown:'profile/edit'}
  let path = 'admin/'+paths[op], options = {}
  if (op !== 'list' && !confirm(`确认对 ${target} 执行此操作？`)) return
  if (['upload','avatar','docx'].includes(op)) {
    const files = [...assets.file.files]; if (!files.length) throw Error('请选择文件')
    const limit = op === 'docx' ? policy.documentBytes : policy.imageBytes
    const results = []; const button = e.target.querySelector(':scope > button');if(button.disabled)return;button.disabled = true
    try {
      for (const [i,file] of files.entries()) {
        msg(`上传 ${i+1}/${files.length}：${file.name}`)
        try {
          if (!file.size || file.size>limit) throw Error(`文件为空或超过 ${limit/1048576} MiB`)
          const body = new FormData();body.set('file',file);body.set(({upload:'folder',avatar:'img',docx:'id'})[op],target)
          const response = await api(path,{method:'POST',body});results.push(`${file.name}：${await response.text()}`)
        } catch(err) {results.push(`${file.name}：失败，${err.message}`)}
        $('#assetResult').textContent = results.join('\n')
        if ($('main').hidden) break
      }
    } finally {button.disabled = false}
    msg('处理结束，详见逐项结果。');return
  } else if (op === 'markdown') {
    if (new Blob([f.get('content')]).size>policy.textBytes) throw Error('正文超出上限')
    path += '?'+new URLSearchParams({md:target}); options = {method:'POST',body:f.get('content')}
  } else {
    const q = new URLSearchParams({folder:target}); if (op === 'delete') q.set('name',f.get('filename'))
    path += '?'+q
    if (op === 'delete') options.method = 'DELETE'
    if (op === 'mkdir') options.method = 'POST'
  }
  $('#assetResult').textContent = await (await api(path,options)).text(); if(op==='markdown')dirty=false;msg('操作已完成')
})
if(browsing){
  $('#login').hidden=true;$('#previewNotice').hidden=false;$('main').hidden=false
  openPage().catch(err=>msg(err.message))
}
