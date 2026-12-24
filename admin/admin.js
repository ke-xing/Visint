// Rewritten against the recovered Go handlers. Serve on the backend's HTTPS origin.
const $ = selector => document.querySelector(selector)
// Only preview deployments insert this meta tag. No privileged session is issued.
let browsing = !!document.querySelector('meta[name="visint-preview"][content="readonly"]')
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
  assets.content.value = text; msg('文本已导入。请检查内容，然后保存。')
}
// Known routes from the deployment inventory. Markdown and image sections share one editor.
const pages = {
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
for (const [path,[label]] of Object.entries(pages)) $('#page').add(new Option(label,path))
async function openPage() {
  let path = location.pathname.replace(/^\/myhome\/?/,'')
  if (!Object.hasOwn(pages,path)) path = 'home'
  $('#page').value = path
  const [,kind,target] = pages[path], records = Object.hasOwn(types,kind)
  for (const el of [$('#type').parentNode,$('#refresh'),$('#create'),$('#list')]) el.hidden = !records
  $('#editor').hidden = true
  $('#assets').parentNode.hidden = kind === 'placeholder' || browsing
  $('#assetResult').textContent = ''; $('#assets').reset()
  if(!browsing) assetControls()
  if(browsing) $('#create').hidden = true
  if (records) { $('#type').value = kind; await load(); return }
  if (kind === 'placeholder') { msg('官网此栏目为“待补充”，后端未提供数据接口。'); return }
  if(browsing) {
    const source=kind==='markdown' ? 'public/'+target : path==='home' ? 'index' : 'cultivate/situations/imgs1'
    const response=await api(source)
    const value=kind==='markdown' ? await response.text() : await response.json()
    if($('#page').value!==path) return
    const result=$('#assetResult');result.parentElement.hidden=false;$('#assets').hidden=true
    result.style.whiteSpace='pre-wrap';result.style.overflowWrap='anywhere'
    result.textContent=typeof value==='string'?value:(value.img_urls || value).map(v=>v.url || v).join('\n')
    msg(pages[path][0]);return
  }
  const form = $('#assets').elements; form.op.value = kind; form.target.value = target
  assetControls()
  if (kind === 'markdown') {
    const response = await api('public/'+target)
    if ($('#page').value === path) form.content.value = await response.text()
  }
  msg(pages[path][0])
}
function locked() { $('main').hidden = true; $('#login').hidden = false }
async function api(path, options = {}) {
  if(browsing && ((options.method || 'GET')!=='GET' || path.startsWith('admin/'))) throw Error('只读预览不执行管理操作')
  const r = await fetch(`/backend/${path}`, { cache:'no-store', credentials:'same-origin', ...options,
    headers:{...options.headers,'X-Visint-Request':'admin'} })
  if (r.status === 401) locked()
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
  const kind = $('#type').value
  editingId = row?.id ?? row?.ID ?? null
  $('#heading').textContent = `${editingId ? '编辑 #' + editingId : '新增'} · ${types[kind][0]}`
  const fields = $('#fields'); fields.replaceChildren()
  for (const key of (types[kind][2]+' '+(editingId ? '' : types[kind][3])).trim().split(/\s+/)) {
    const label = document.createElement('label')
    const input = document.createElement(['abstract','content'].includes(key) ? 'textarea' : 'input')
    if (key === 'rank' || (kind === 'student' && key === 'grade')) input.type = 'number'
    input.name = key; input.value = row?.[key] ?? (kind === 'news' && key === 'time' ? new Date().toISOString() : '')
    label.append(labels[key]+' ',input); fields.append(label)
  }
  $('#editor').hidden = false
}
async function load() {
  const kind = $('#type').value
  $('#editor').hidden = true; $('#list').replaceChildren()
  const rows = await (await api(types[kind][1])).json()
  if (kind !== $('#type').value) return
  for (const row of rows ?? []) {
    const id = row.ID ?? row.id
    const li = document.createElement('li')
    li.append(`#${id} ${row.name ?? row.title} `)
    if(browsing) {$('#list').append(li);continue}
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
  msg(`共 ${rows?.length ?? 0} 条记录`)
}
$('#page').onchange = guarded(async () => {history.pushState({},'',`/myhome/${$('#page').value}`); await openPage()})
window.onpopstate = guarded(async () => {if (!$('main').hidden) await openPage()})
$('#type').onchange = guarded(async () => {
  const path = Object.keys(pages).find(key => pages[key][1] === $('#type').value)
  history.pushState({},'',`/myhome/${path}`); await openPage()
})
$('#refresh').onclick = guarded(load)
$('#create').onclick = () => edit(null)
$('#record').onsubmit = guarded(async e => {
  const kind = $('#type').value, data = Object.fromEntries(new FormData(e.target))
  for (const el of e.target.querySelectorAll('input[type=number]')) data[el.name] = Number(el.value)
  if (editingId) data.id = editingId
  await api(editingId ? `admin/edit${kind}` : `add${kind === 'gradua' ? 'graduas' : kind}`,json(data))
  await load(); msg('记录已保存')
})
$('#assets').onsubmit = guarded(async e => {
  const f = new FormData(e.target), op = f.get('op'), target = f.get('target').trim()
  const paths = {list:'index/getimg',upload:'index/upimg',delete:'index/delimg',mkdir:'mkdir',avatar:'index/changeavatar',docx:'docx',markdown:'profile/edit'}
  let path = 'admin/'+paths[op], options = {}
  if (op !== 'list' && !confirm(`确认对 ${target} 执行此操作？`)) return
  if (['upload','avatar','docx'].includes(op)) {
    const files = [...assets.file.files]; if (!files.length) throw Error('请选择文件')
    const limit = op === 'docx' ? policy.documentBytes : policy.imageBytes
    const results = []; const button = e.target.querySelector('button');button.disabled = true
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
  $('#assetResult').textContent = await (await api(path,options)).text(); msg('操作已完成')
})
$('#requestLogin').onclick=()=>{
  browsing=false;$('#previewNotice').hidden=true;$('#assets').hidden=false;locked();msg('请登录后编辑')
}
if(browsing){
  $('#login').hidden=true;$('#previewNotice').hidden=false;$('main').hidden=false
  openPage().catch(err=>msg(err.message))
}
