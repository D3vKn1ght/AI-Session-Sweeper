const $=id=>document.getElementById(id), api=()=>browserAPI
const token=location.hash.slice(1)||sessionStorage.token
if(location.hash){sessionStorage.token=token;history.replaceState(null,'','/')}
async function post(Action,body){
 const res=await fetch('/api',{method:'POST',headers:{Authorization:'Bearer '+token,'Content-Type':'application/json'},body:JSON.stringify({Action,...body})})
 if(!res.ok)throw Error(await res.text())
 return res.json()
}
const browserAPI={
 Scan:Extra=>post('Scan',{Extra}),
 Preview:(Revision,Index)=>post('Preview',{Revision,Index}),
 Apply:(Revision,Indices,Name)=>post('Apply',{Revision,Indices,Name}),
 Restore:Name=>post('Restore',{Name}),
 External:(Revision,Index,ID)=>post('External',{Revision,Index,ID})
}
const en=localStorage.language==='en', t=(vi,eng)=>en?eng:vi
let data,mode='sessions',tool='',busy=false,visible=[],picked=new Set()
const palette=['#22987b','#8271cf','#e99849','#53adcc','#d7798d','#9cbb53','#5877cc']
const labels={sessions:t('Phiên','Sessions'),more:t('Nguồn khác','Other sources'),vault:t('Bản sao lưu','Backups')}
const text=(id,v)=>$(id).textContent=v
for(const [k,v] of Object.entries({...labels,scan:t('↻  Quét lại','↻  Rescan'),lang:en?'VI':'EN',disk:t('DUNG LƯỢNG TỆP','FILE STORAGE'),files:t('TỆP','FILES'),cli:'CLI',toolsLabel:t('CÔNG CỤ','TOOLS'),provider:t('Công cụ','Tool'),session:t('Phiên','Session'),last:t('Lần ghi cuối','Modified'),bytes:t('Dung lượng','Size'),backup:t('Sao lưu','Backup'),purge:t('Xóa ngay','Delete now'),remove:t('Sao lưu và xóa','Back up & delete'),cancel:t('Đóng','Close')}))text(k,v)
$('search').placeholder=t('Tìm ID, tên hoặc đường dẫn','Search IDs, names or paths')
$('theme').title=t('Đổi giao diện','Switch theme')
function theme(){document.body.classList.toggle('dark',localStorage.theme==='dark')}
theme()
$('theme').onclick=()=>{localStorage.theme=document.body.classList.contains('dark')?'light':'dark';theme()}
$('lang').onclick=()=>{localStorage.language=en?'vi':'en';location.reload()}
function options(id,list){list.forEach(([v,s])=>$(id).add(new Option(s,v)))}
options('age',[[0,t('Mọi thời điểm','Any date')],...[7,30,90].map(v=>[v,'> '+v+t(' ngày',' days')])])
options('size',[[0,t('Mọi kích thước','Any size')],...[1,10,100].map(v=>[v,'≥ '+v+' MiB'])])
options('sort',[[0,t('Mới nhất','Newest')],[1,t('Cũ nhất','Oldest')],[2,t('Lớn nhất','Largest')]])
const fmt=b=>b>=1048576?(b/1048576).toFixed(2)+' MiB':b>=1024?(b/1024).toFixed(1)+' KiB':b+' B'
const sum=rows=>rows.reduce((n,r)=>n+r.Size,0)
const elem=(tag,s='')=>{const el=document.createElement(tag);el.textContent=s;return el}
const run=async fn=>{
 if(busy)return
 busy=true
 $('inventory').inert=$('archive').inert=$('scan').disabled=$('sessions').disabled=$('vault').disabled=$('more').disabled=true
 text('notice',t('Đang xử lý…','Working…'))
 let msg=''
 try{msg=await fn()||''}catch(e){msg=String(e)}
 try{
 data=await api().Scan(mode==='more')
 data.Rows.forEach((r,i)=>r.index=i)
 picked.clear();render()
 text('notice',[msg,mode==='more'?t('Nguồn bổ sung gồm bản ghi, nhật ký và bộ nhớ đệm. Hãy kiểm tra đường dẫn trước khi chọn.','Extra sources include transcripts, logs and cache. Review paths before selecting.'):'',...data.Warnings].filter(Boolean).join(' · '))
 }catch(e){text('notice',msg+' '+e);picked.clear();$('rows').replaceChildren();$('names').replaceChildren();$('purge').disabled=$('remove').disabled=$('backup').disabled=true}
 busy=false
 $('inventory').inert=$('archive').inert=$('scan').disabled=$('sessions').disabled=$('vault').disabled=$('more').disabled=false
}
const refresh=()=>run(()=>{})
$('scan').onclick=refresh
for(const id in labels)$(id).onclick=()=>{mode=id;tool='';$('search').value='';$('age').value=$('size').value='0';refresh()}
function modal(title,detail,label,fn,danger=false){
 $('yes').classList.toggle('danger',danger)
 text('heading',title);text('detail',detail);$('yes').hidden=!fn;text('yes',label||'')
 $('cancel').onclick=()=>$('modal').close()
 $('yes').onclick=()=>{$('modal').close();run(fn)}
 $('modal').showModal()
 $('cancel').focus()
}
function render(){
 const arch=mode==='vault'
 text('title',labels[mode]);text('ver',data.Version)
 $('archive').hidden=!arch;$('inventory').hidden=arch
 for(const id in labels)$(id).classList.toggle('active',id===mode)
 $('tools').replaceChildren();$('toolsLabel').hidden=arch
 if(arch){
 text('location',data.Vault);$('names').replaceChildren()
 if(!data.Backups.length)text('names',t('Chưa có bản sao lưu','No backups'))
 for(const name of data.Backups.slice().reverse()){
 const line=elem('div',name),btn=elem('button',t('Khôi phục','Restore'))
 line.className='entry'
 btn.onclick=()=>modal(btn.textContent,name+'\n'+t('Giữ nguyên tệp hiện có.','Existing files are preserved.'),btn.textContent,async()=>{await api().Restore(name);return t('Đã khôi phục','Restored')})
 line.append(btn);$('names').append(line)}
 return
 }
 const rows=data.Rows,groups=[...new Set(rows.map(r=>r.Tool))]
 if(!groups.includes(tool))tool=''
 const total=sum(rows)
 text('total',fmt(total));text('count',rows.filter(r=>!r.External).length);text('external',rows.filter(r=>r.External).length)
 $('chart').replaceChildren()
 for(const [idx,key] of ['',...groups].entries()){
 const list=rows.filter(r=>!key||r.Tool===key)
 const b=elem('button',key||t('Tất cả','All')),tag=elem('span',list.length)
 b.prepend(tag);b.classList.toggle('active',tool===key)
 b.onclick=()=>{tool=key;render()}
 $('tools').append(b)
 if(key){
 const bar=elem('div'),dot=elem('i')
 bar.style.background=dot.style.background=palette[(idx-1)%palette.length]
 bar.style.width=(sum(list)/(total||1)*100)+'%';b.title=bar.title=key+' · '+fmt(sum(list));b.prepend(dot)
 if(sum(list))$('chart').append(bar)
 }}
 update()
}
function update(){
 if(!data)return
 const query=$('search').value.toLowerCase(),days=+$('age').value,min=+$('size').value
 visible=data.Rows.filter(r=>(!tool||r.Tool===tool)&&(!days||r.Modified&&Date.now()-r.Modified>days*86400000)&&r.Size>=min*1048576&&[r.Path,r.Title,r.ID,r.Tool].join(' ').toLowerCase().includes(query))
 visible.sort([(a,b)=>b.Modified-a.Modified,(a,b)=>a.Modified-b.Modified,(a,b)=>b.Size-a.Size][$('sort').value])
 picked.clear()
 $('rows').replaceChildren()
 text('empty',visible.length?'':t('Không tìm thấy phiên','No matching sessions'))
 for(const r of visible){
 const tr=elem('tr'),box=elem('input'),first=elem('td'),title=elem('td',r.Title||r.ID)
 box.type='checkbox';box.disabled=r.External;box.setAttribute('aria-label',r.ID)
 box.onclick=e=>{e.stopPropagation();if(box.checked)picked.add(r.index);else picked.delete(r.index);status()}
 first.append(box)
 title.append(elem('div',r.Path));title.title=r.Path
 const date=r.Modified?new Date(r.Modified).toLocaleDateString(en?'en-GB':'vi-VN'):'CLI'
 tr.append(first,elem('td',r.Tool),title,elem('td',r.Recent?'● '+date:date),elem('td',r.External?'—':fmt(r.Size)))
 tr.tabIndex=0;tr.onclick=()=>preview(r);tr.onkeydown=e=>{if(e.key==='Enter')preview(r)}
 $('rows').append(tr)
 }
 status()
}
async function preview(r){
 const rev=data.Revision
 if(r.External){
 const warn=t('Xóa vĩnh viễn qua CLI, không sao lưu. OpenCode xóa cả phiên con.','Permanent CLI deletion without backup. OpenCode includes children.')
 modal(r.Tool,r.ID+'\n'+r.Path+'\n'+warn,t('Xóa vĩnh viễn','Permanently delete'),()=>api().External(rev,r.index,r.ID));return}
 try{const body=await api().Preview(rev,r.index);modal(r.Tool+' · '+t('Xem trước 32 KiB','32 KiB preview'),r.Path+'\n\n'+body)}catch(e){modal(r.Tool,r.Path+'\n'+e)}
}
function status(){
 const rows=[...picked].map(i=>data.Rows[i]),n=visible.filter(r=>!r.External).length,recent=rows.some(r=>r.Recent)
 $('all').disabled=!n;$('all').checked=n>0&&picked.size===n;$('all').indeterminate=picked.size>0&&picked.size<n
 text('selected',picked.size+'/'+n+' · '+fmt(sum(rows))+(recent?t(' · Bảo vệ 10 phút',' · 10 min protection'):''))
 $('backup').disabled=!picked.size;$('purge').disabled=$('remove').disabled=!picked.size||recent
}
$('all').onchange=()=>{
 const checked=$('all').checked;picked.clear()
 visible.forEach((r,i)=>{if(!r.External){$('rows').children[i].querySelector('input').checked=checked;if(checked)picked.add(r.index)}});status()
}
for(const id of ['search','sort','age','size'])$(id).oninput=update
$('purge').onclick=()=>{
 const indices=[...picked],rev=data.Revision,rows=indices.map(i=>data.Rows[i])
 const warning=t('Không tạo bản sao lưu. Thao tác này không thể hoàn tác.','No backup will be created. This cannot be undone.')
 const title=t('Xóa vĩnh viễn '+rows.length+' tệp?','Permanently delete '+rows.length+' file(s)?')
 modal(title,warning+'\n'+fmt(sum(rows))+'\n\n'+rows.map(r=>r.Path).join('\n'),t('Xóa vĩnh viễn','Permanently delete'),async()=>{
 await api().Apply(rev,indices,'purge')
 return t('Đã xóa '+rows.length+' tệp, không sao lưu.','Deleted '+rows.length+' file(s) without backup.')
 },true)
}
for(const id of ['backup','remove'])$(id).onclick=()=>{
 const selected=[...picked],rev=data.Revision,del=id==='remove'
 const msg=t('ZIP không mã hóa tại ','Unencrypted ZIP in ')+data.Vault+'\n'+(del?t('Xóa tệp gốc sau khi kiểm tra ZIP. Hãy đóng ứng dụng trước.','Originals will be removed after ZIP verification. Close your apps first.'):'')
 modal($(id).textContent,msg+'\n\n'+selected.map(i=>data.Rows[i].Path).join('\n'),$(id).textContent,()=>api().Apply(rev,selected,del?'delete':'backup'))
}
refresh()
