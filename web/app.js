'use strict';
const $=s=>document.querySelector(s),main=$('#main');
const esc=s=>String(s??'').replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
const DAYS=['Δευτέρα','Τρίτη','Τετάρτη','Πέμπτη','Παρασκευή','Σάββατο','Κυριακή'];
const MON=['Ιανουαρίου','Φεβρουαρίου','Μαρτίου','Απριλίου','Μαΐου','Ιουνίου','Ιουλίου','Αυγούστου','Σεπτεμβρίου','Οκτωβρίου','Νοεμβρίου','Δεκεμβρίου'];
const PLAY='<svg width="14" height="14" viewBox="0 0 18 18" aria-hidden="true"><path d="M4 2 L16 9 L4 16 Z" fill="#1B5E66"/></svg>';
const solo=new URLSearchParams(location.search).get('page')==='music';
let page=solo?'music':'today',day=null,sel='paidia',D=null,S=null,C=null,saveT=0,copyOff={},uploading=0;
const uid=()=>'u'+Date.now().toString(36)+Math.random().toString(36).slice(2,6);
const gd=iso=>{const [y,m,d]=iso.split('-').map(Number);return d+' '+MON[m-1]};
const wd=iso=>{const [y,m,d]=iso.split('-').map(Number);return DAYS[(new Date(y,m-1,d).getDay()+6)%7]};
const mmss=s=>{s=Math.max(0,Math.round(s));return Math.floor(s/60)+':'+String(s%60).padStart(2,'0')};
let toastT;function toast(m,err){const t=$('#toast');t.textContent=m;t.className='on'+(err?' err':'');clearTimeout(toastT);toastT=setTimeout(()=>t.className='',err?6000:2200)}
async function api(p,body,raw){const o=body===undefined?{}:{method:'POST',headers:D?{'X-Rev':String(D.rev)}:{},body:raw?body:JSON.stringify(body)};
 let r;try{r=await fetch(p,o)}catch(e){throw new Error('Η εφαρμογή δεν απαντά. Ανοίξτε την ξανά.')}
 const j=await r.json().catch(()=>({}));if(!r.ok){const e=new Error(j.error||'Κάτι δεν πήγε καλά.');e.code=r.status;throw e};return j}
async function cmd(d,arg,val){try{await api('/api/cmd',{do:d,arg:arg||'',val:val||0});await poll()}catch(e){toast(e.message,1)}}
async function load(){D=await api('/api/config');C=D.config}
function save(now){clearTimeout(saveT);saveT=setTimeout(async()=>{saveT=0;try{await api('/api/config',C);toast('Αποθηκεύτηκε');await load();if(page!=='today')render()}catch(e){toast(e.message,1);if(e.code===409){await load();render()}}},now?0:350)}
const tr=p=>D.library.find(t=>t.path===p)||D.melodies.find(t=>t.path===p);
function musicName(m){if(m==='season')return 'Μουσική εποχής';if(m==='all')return 'Όλα τα αρχεία μου';
 if(m.startsWith('list:'))return (C.lists.find(l=>l.id===m.slice(5))||{name:'Λίστα που σβήστηκε'}).name;
 const t=tr(m.replace(/^track:/,''));return t?t.title:'Αρχείο που λείπει'}

// ---------- Σήμερα ----------
function vToday(){const s=S;if(!s)return '';let h='';
 if(s.audio)h+=`<div class="warn"><span>${esc(s.audio)}</span></div>`;
 if(s.note)h+=`<div class="warn"><span>${esc(s.note)}</span></div>`;
 if(!D.autostart)h+=`<div class="warn"><span>Για να χτυπά μόνο του κάθε πρωί, πρέπει να ξεκινά μαζί με τα Windows.</span><button class="b i" data-a="auto1">Να ξεκινά με τα Windows</button></div>`;
 h+=`<div class="row between"><h1>${wd(s.date)} ${gd(s.date)}</h1><button class="b" data-a="power">${s.enabled?'Σε λειτουργία. Απενεργοποίηση':'Κλειστό. Ενεργοποίηση'}</button></div>`;
 if(s.playing){const pc=s.total?Math.min(100,100*(1-s.left/s.total)):0;
  h+=`<section class="hero" aria-label="Τώρα παίζει"><div class="l"><div class="k">${esc(s.name)}${s.manual?'':', '+s.from+' έως '+s.to}</div><div class="t">${esc(s.title||'…')}</div><div class="s">${esc([s.artist,s.ending?'Μελωδία λήξης':s.list].filter(Boolean).join(' · '))}</div><div class="bar"><i style="width:${pc}%"></i></div></div>
  <div class="stack"><div class="s">Απομένουν</div><div class="big">${mmss(s.left)}</div><div class="row"><button class="b g" data-a="pause">${s.paused?'Συνέχεια':'Παύση'}</button><button class="b" data-a="skip">Επόμενο</button><button class="b" data-a="stop">Τέλος</button></div></div></section>`}
 else{const n=s.next;h+=`<section class="hero"><div class="l"><div class="k">${esc(!s.enabled?'Το κουδούνι είναι κλειστό':s.off?'Σήμερα δεν χτυπά: '+s.off:'Επόμενο κουδούνι')}</div>`+
  (n?`<div class="t">${esc(n.name)}</div><div class="s">${n.date===s.date?'Σήμερα':wd(n.date)+' '+gd(n.date)} στις ${n.time}</div>`:`<div class="t">Δεν υπάρχει προγραμματισμένο κουδούνι</div>`)+`</div>`+
  (n&&n.date===s.date&&n.in<36000?`<div class="stack"><div class="s">Σε</div><div class="big">${n.in>=3600?Math.floor(n.in/3600)+' ώρ. '+Math.floor(n.in%3600/60)+'′':mmss(n.in)}</div></div>`:'')+`</section>`}
 h+=`<div class="cols"><section class="card" style="flex:3 1 420px"><div class="row between" style="margin-bottom:10px"><h2>Τα κουδούνια της ημέρας</h2><button class="b i" data-a="edit">Αλλαγή</button></div>`+
  (s.bells.length?s.bells.map(b=>`<div class="bell"><b>${b.start}</b><div><strong>${esc(b.name)}</strong> <span class="mut">${b.dur>=120?'έως '+b.endt:b.dur>=60?'1 λεπτό':b.dur+'″'} · ${esc(musicName(b.music))}</span></div><span class="${b.state==='now'?'now':'mut'}">${b.state==='now'?(s.paused?'Σε παύση':'Παίζει'):b.state==='done'?'Πέρασε':''}</span></div>`).join(''):'<p class="mut">Δεν υπάρχουν κουδούνια αυτή την ημέρα.</p>')+
  `</section><section class="card stack" style="flex:2 1 260px"><h2>Με ένα κλικ</h2><button class="b p" data-a="ring">Χτύπα κουδούνι τώρα</button>
  <button class="b" data-a="ext" ${s.playing&&!s.ending?'':'disabled'}>Παράταση 5 λεπτά</button>
  <div class="row"><button class="b" data-a="brk" style="flex:1">Έκτακτο διάλειμμα</button><input type="number" id="brk" min="1" max="240" value="${esc($('#brk')?.value||10)}" style="width:70px" aria-label="Λεπτά"><span>λεπτά</span></div>
  <button class="b" data-a="rain" aria-pressed="${s.rain}">${s.rain?'Επαναφορά έντασης':'Βροχή: χαμηλή μουσική σήμερα'}</button>
  <button class="b" data-a="mute" aria-pressed="${s.muted}">${s.muted?'Τέλος σίγασης':'Σίγαση για σήμερα'}</button>
  <label for="vol"><strong>Γενική ένταση</strong> <span class="num" id="volv">${s.vol}</span></label><input type="range" id="vol" min="0" max="100" value="${s.vol}"></section></div>`;
 return h}

// ---------- Πρόγραμμα ----------
function opts(v,end){const o=(k,t)=>`<option value="${esc(k)}" ${k===v?'selected':''}>${esc(t)}</option>`;
 let h=end?o('','Καμία'):o('season','Μουσική εποχής')+o('all','Όλα τα αρχεία μου')+'<optgroup label="Λίστες">'+C.lists.map(l=>o('list:'+l.id,l.name)).join('')+'</optgroup>';
 h+='<optgroup label="Έτοιμες μελωδίες">'+D.melodies.map(m=>o(m.path,m.title)).join('')+'</optgroup>';
 if(D.library.length)h+='<optgroup label="Ένα αρχείο μου">'+D.library.filter(t=>!t.err).map(t=>o('track:'+t.path,t.title)).join('')+'</optgroup>';
 const known=v===''||v==='season'||v==='all'||(v.startsWith('list:')?C.lists.some(l=>'list:'+l.id===v):!!tr(v.replace(/^track:/,'')));
 if(!known)h+=o(v,'Λείπει: '+v.replace(/^\w+:/,''));return h}
const toMin=t=>{const [a,b]=t.split(':').map(Number);return a*60+b};
const fromSec=s=>{const m=Math.floor(s/60)%1440;return String(Math.floor(m/60)).padStart(2,'0')+':'+String(m%60).padStart(2,'0')};
const endOf=b=>fromSec(toMin(b.start)*60+b.dur);
function parseT(v){v=v.trim().replace(/[.,;\s]/g,':');let m=v.match(/^(\d{1,2}):(\d{1,2})$/)||v.match(/^(\d{1,2})(\d{2})$/)||v.match(/^(\d{1,2})()$/);if(!m)return null;const h=+m[1],i=+(m[2]||0);return h<24&&i<60?String(h).padStart(2,'0')+':'+String(i).padStart(2,'0'):null}
function vWeek(){if(day===null)day=S&&S.day<5?S.day:0;const B=C.days[day];
 const over=B.slice(0,-1).filter((b,i)=>toMin(b.start)*60+b.dur>toMin(B[i+1].start)*60).map(b=>b.name);
 return `<h1>Πρόγραμμα εβδομάδας</h1><div class="row days">${DAYS.map((d,i)=>`<button class="b ${i===day?'on':''}" data-day="${i}" aria-pressed="${i===day}">${d}</button>`).join('')}</div>
 <section class="card" style="overflow-x:auto"><div style="min-width:920px"><div class="grid gh"><div>Από</div><div>Διάρκεια</div><div>Έως</div><div>Τι είναι</div><div>Τι παίζει</div><div>Στη λήξη</div><div>Ένταση</div><div></div></div>
 ${B.map((b,i)=>`<div class="grid gr" data-i="${i}"><input type="text" inputmode="numeric" data-f="start" value="${b.start}" aria-label="Από">
 <div class="dur"><input type="number" min="0" max="240" data-f="m" value="${Math.floor(b.dur/60)}" aria-label="Λεπτά">′<input type="number" min="0" max="59" data-f="s" value="${b.dur%60}" aria-label="Δευτερόλεπτα">″</div>
 <input type="text" inputmode="numeric" data-f="endt" value="${endOf(b)}" aria-label="Έως"><input type="text" data-f="name" value="${esc(b.name)}" aria-label="Τι είναι">
 <select data-f="music" aria-label="Τι παίζει">${opts(b.music)}</select><select data-f="end" aria-label="Στη λήξη">${opts(b.end,1)}</select>
 <input type="number" min="0" max="100" step="5" data-f="vol" value="${b.vol}" aria-label="Ένταση"><button class="x" data-a="delbell" title="Διαγραφή" aria-label="Διαγραφή ${esc(b.name)}">×</button></div>`).join('')||'<p class="mut">Κανένα κουδούνι αυτή την ημέρα.</p>'}
 </div><div class="row" style="margin-top:14px"><button class="b dash" data-a="addbreak">Προσθήκη διαλείμματος</button><button class="b dash" data-a="addbell">Προσθήκη κουδουνιού</button></div>
 ${over.length?`<p class="now">Προσοχή: το «${esc(over.join('», «'))}» σταματά νωρίτερα, γιατί αρχίζει το επόμενο.</p>`:''}</section>
 <section class="card row" style="background:var(--tint);gap:12px 22px"><strong>Αντιγραφή: ${DAYS[day]} σε</strong>${DAYS.map((d,i)=>i===day?'':`<label class="c"><input type="checkbox" data-copy="${i}" ${(i<5)!==!!copyOff[i]?'checked':''}>${d}</label>`).join('')}<button class="b p" data-a="copy">Αντιγραφή</button></section>`}

// ---------- Μουσική ----------
const avail=l=>{const a=[];for(const p of [...l.tracks,...(D.hits[l.id]||[])])if(p&&!a.includes(p)&&tr(p)&&!tr(p).err)a.push(p);return a};
const md=x=>{const [m,d]=x.split('-').map(Number);return d+' '+MON[m-1]};
function when(l){if(l.mode==='date')return md(l.from)+' έως '+md(l.to);if(l.mode==='easter')return l.id==='apokries'?'Τριώδιο, αλλάζει κάθε χρόνο':'Ανάλογα με το Πάσχα';return l.mix?'Όλο τον χρόνο':'Όταν τη διαλέξετε'}
function trkRow(t,btn){return `<div class="trk"><button class="play" data-prev="${esc((t.path.startsWith('melody:')?'':'track:')+t.path)}" title="Δοκιμή" aria-label="Δοκιμή ${esc(t.title)}" ${t.err?'disabled':''}>${PLAY}</button><div><strong>${esc(t.title)}</strong> <span class="mut">${esc(t.artist||'')}</span>${t.err?' <span class="now">'+esc(t.err)+'</span>':''}</div><span class="mut num sm">${t.secs?mmss(t.secs):t.done===false&&!t.path.startsWith('melody:')?'…':''}</span>${btn}</div>`}
function dsel(k,v){const [m,d]=v.split('-').map(Number);return `<input type="number" min="1" max="31" data-d="${k}" value="${d}" style="width:64px" aria-label="Ημέρα"><select data-m="${k}" aria-label="Μήνας">${MON.map((x,i)=>`<option value="${i+1}" ${i+1===m?'selected':''}>${x}</option>`).join('')}</select>`}
let pick=false;
function picker(L){const mel=D.melodies.map(m=>m.path),all=[...D.library.filter(t=>!t.err).map(t=>t.path),...mel],a=avail(L);
 if(!pick)return `<button class="b" data-a="openpick" style="align-self:flex-start">Επιλογή από όσα έχω ήδη</button>`;
 return `<div class="pick"><div class="row between"><h3>Επιλέξτε τι θα έχει η λίστα</h3><button class="b i" data-a="openpick">Κλείσιμο</button></div>${all.map(p=>`<label class="c"><input type="checkbox" data-pick="${esc(p)}" ${a.includes(p)?'checked':''}><span style="flex:1">${esc(tr(p).title)} <span class="mut" style="font-weight:400">${esc(tr(p).artist||'')}</span></span><span class="mut sm" style="font-weight:400">${p.startsWith('melody:')?'έτοιμη μελωδία':'δικό μου'}</span></label>`).join('')}</div>`}
function drop(L,p){L.tracks=L.tracks.filter(x=>x!==p);const h=D.hits[L.id]||[];for(let i=h.length-1;i>=0;i--)if(h[i]===p){h.splice(i,1);L.wishes.splice(i,1)}}
function vMusic(){const L=C.lists.find(l=>l.id===sel);if(!L)sel='*';let r;
 const dz=`<div class="row"><button class="b g" data-a="pick">Προσθήκη από τον υπολογιστή</button><button class="b" data-a="folder">Άνοιγμα φακέλου μουσικής</button></div><div class="drop">${uploading?'Αντιγραφή αρχείων…':'Σύρετε εδώ αρχεία MP3, WAV ή OGG'}</div>`;
 if(sel==='*')r=`<h2>Όλα τα αρχεία μου</h2>${dz}<div>${D.library.map(t=>trkRow(t,`<select data-addto="${esc(t.path)}" aria-label="Προσθήκη σε λίστα" style="width:150px"><option value="">Σε λίστα…</option>${C.lists.map(l=>`<option value="${l.id}">${esc(l.name)}</option>`).join('')}</select><button class="x" data-delfile="${esc(t.path)}" title="Διαγραφή αρχείου" aria-label="Διαγραφή ${esc(t.title)}">×</button>`)).join('')||'<p class="mut">Δεν έχετε προσθέσει ακόμη μουσική. Μέχρι τότε παίζουν οι έτοιμες μελωδίες.</p>'}</div>`;
 else{const hits=D.hits[L.id]||[],hs=new Set(hits.filter(Boolean)),found=hits.filter(Boolean).length;
  r=`<div class="row between"><input type="text" data-l="name" value="${esc(L.name)}" aria-label="Όνομα λίστας" style="font:600 22px Literata,serif;height:46px;flex:1 1 100%"><button class="b i" data-a="duplist">Αντίγραφο λίστας</button><button class="b i danger" data-a="dellist">Διαγραφή</button></div>${L.note?`<div class="mut">${esc(L.note)}</div>`:''}
  <div class="row"><strong>Πότε παίζει</strong><select data-l="mode"><option value="" ${L.mode===''?'selected':''}>Όλο τον χρόνο</option><option value="date" ${L.mode==='date'?'selected':''}>Σε ημερομηνίες</option>${L.mode==='easter'?'<option value="easter" selected>Με βάση το Πάσχα</option>':''}</select>${L.mode==='date'?dsel('from',L.from)+'<span>έως</span>'+dsel('to',L.to):''}
  ${L.mode==='easter'?`<input type="number" data-l="efrom" value="${L.efrom||0}" style="width:76px" aria-label="Από ημέρα"><span>έως</span><input type="number" data-l="eto" value="${L.eto||0}" style="width:76px" aria-label="Έως ημέρα"><span class="mut">ημέρες από το Πάσχα</span>`:''}</div>
  ${L.mode===''?`<label class="c"><input type="checkbox" data-l="mix" ${L.mix?'checked':''}>Να ακούγεται και στη «Μουσική εποχής»</label>`:`<label class="c"><input type="checkbox" data-l="only" ${L.only?'checked':''}>Αυτές τις ημέρες να παίζει μόνο αυτή</label>`}
  <label class="c"><input type="checkbox" data-l="seq" ${L.seq?'checked':''}>Με τη σειρά, όχι τυχαία</label>
  ${dz}${picker(L)}<div class="row between"><h3>Παίζουν (${avail(L).length}), σύνολο ${mmss(avail(L).reduce((t,p)=>t+(tr(p).secs||0),0))}</h3>${avail(L).length?`<button class="b i" data-prev="list:${esc(L.id)}">Δοκιμή λίστας</button>`:''}</div><div>${avail(L).map((p,i,a)=>trkRow(tr(p),`${L.tracks.includes(p)?'':'<span class="ok sm">Βρέθηκε</span>'}<button class="x" data-mv="-1" data-p="${esc(p)}" title="Πιο πάνω" aria-label="Πιο πάνω: ${esc(tr(p).title)}" ${i?'':'disabled'}>↑</button><button class="x" data-mv="1" data-p="${esc(p)}" title="Πιο κάτω" aria-label="Πιο κάτω: ${esc(tr(p).title)}" ${i<a.length-1?'':'disabled'}>↓</button><button class="x" data-rm="${esc(p)}" title="Αφαίρεση από τη λίστα" aria-label="Αφαίρεση ${esc(tr(p).title)}">×</button>`)).join('')||'<p class="mut">Προσθέστε αρχεία, για να παίξει αυτή η λίστα.</p>'}</div>
  <h3>Προτεινόμενα τραγούδια (έχετε ${found} από ${L.wishes.length})</h3><p class="mut sm" style="margin:0">Τα τραγούδια δεν περιλαμβάνονται στην εφαρμογή. Όταν προσθέσετε το αρχείο ενός τίτλου, μπαίνει μόνο του στη λίστα.</p>
  <div>${L.wishes.map((w,i)=>hits[i]?'':`<div class="trk"><span class="miss"></span><div><strong>${esc(w.t)}</strong> <span class="mut">${esc(w.a)}</span></div><a class="sm" target="_blank" rel="noopener" href="https://www.youtube.com/results?search_query=${encodeURIComponent(w.t+' '+w.a)}">Ακούστε το</a><button class="x" data-rmw="${i}" title="Αφαίρεση" aria-label="Αφαίρεση ${esc(w.t)}">×</button></div>`).join('')}</div>
  <form class="row" id="wf"><input type="text" id="wt" placeholder="Τίτλος" aria-label="Τίτλος" style="flex:2"><input type="text" id="wa" placeholder="Καλλιτέχνης" aria-label="Καλλιτέχνης" style="flex:2"><button class="b">Προσθήκη τίτλου</button></form>`}
 return `<div class="row between"><h1>Μουσική και λίστες</h1><div class="row">${solo?'':'<button class="b" data-a="popout">Σε δικό του παράθυρο</button>'}<button class="b p" data-a="newlist">Νέα λίστα</button></div></div><div class="mut" style="margin-top:-12px">Στη «Μουσική εποχής» παίζει τώρα: <strong>${esc(D.season)}</strong></div>
 <div class="cols"><section class="card lists"><button class="${sel==='*'?'on':''}" data-list="*"><strong>Όλα τα αρχεία μου</strong><span class="cnt">${D.library.length}</span></button>${C.lists.map(l=>`<button class="${l.id===sel?'on':''}" data-list="${esc(l.id)}"><span><strong>${esc(l.name)}</strong><span class="mut sm">${when(l)}</span></span><span class="cnt">${(n=>n===1?'1 κομμάτι':n+' κομμάτια')(avail(l).length)}</span></button>`).join('')}</section><section class="card stack" style="flex:2 1 440px">${r}</section></div>`}

// ---------- Αργίες ----------
function vOff(){return `<h1>Αργίες και εξαιρέσεις</h1><div class="cols"><section class="card" style="flex:1 1 380px"><h2 style="margin-bottom:8px">Αργίες του σχολικού έτους</h2><p class="mut" style="margin:0 0 6px">Όσες είναι επιλεγμένες δεν έχουν κουδούνι. Οι κινητές γιορτές υπολογίζονται μόνες τους.</p>${D.holidays.map(h=>`<label class="c" style="border-top:1px solid var(--line);padding:6px 0"><input type="checkbox" data-hol="${h.id}" ${C.holidays[h.id]?'checked':''}><span style="flex:1">${esc(h.name)}</span><span class="mut sm" style="font-weight:400">${gd(h.from)}${h.to!==h.from?' έως '+gd(h.to):''}</span></label>`).join('')}</section>
 <section class="card stack" style="flex:1 1 380px"><h2>Δικές σας ημέρες χωρίς κουδούνι</h2><p class="mut" style="margin:0">Τοπική αργία, εκδρομή, απεργία, εκλογές.</p>${C.offs.map((o,i)=>`<div class="trk"><span></span><div><strong>${esc(o.name||'Χωρίς κουδούνι')}</strong> <span class="mut">${gd(o.from)} ${o.from.slice(0,4)}${o.to!==o.from?' έως '+gd(o.to)+' '+o.to.slice(0,4):''}</span></div><button class="x" data-rmo="${i}" aria-label="Διαγραφή">×</button></div>`).join('')}
 <form class="stack" id="of"><input type="text" id="on" placeholder="Τι είναι" aria-label="Τι είναι"><div class="row"><label>Από <input type="date" id="oa" required></label><label>Έως <input type="date" id="ob"></label></div><button class="b p" style="align-self:flex-start">Προσθήκη</button></form></section></div>`}

// ---------- Ρυθμίσεις ----------
function vSet(){return `<h1>Ρυθμίσεις</h1><div class="cols"><section class="card stack" style="flex:1 1 380px"><h2>Λειτουργία</h2><label class="c"><input type="checkbox" id="auto" ${D.autostart?'checked':''}>Να ξεκινά μαζί με τα Windows</label><p class="mut" style="margin:0">Το κουδούνι χτυπά και με κλειστό παράθυρο, όσο υπάρχει το εικονίδιό του δίπλα στο ρολόι. Ο υπολογιστής πρέπει να είναι ανοιχτός και συνδεδεμένος.</p>
 <h2 style="margin-top:10px">Ήχος</h2><div class="row"><button class="b" data-prev="melody:odi">Δοκιμή ήχου</button><button class="b" data-a="stop">Σταμάτημα</button><button class="b" data-a="restart">Επανεκκίνηση ήχου</button></div><p class="mut" style="margin:0">Με το καλώδιο στον ενισχυτή, βάλτε την ένταση των Windows στο 100% και ρυθμίστε μία φορά τον ενισχυτή. Μετά αλλάζετε την ένταση μόνο από εδώ.</p><label class="c"><input type="checkbox" id="once" ${C.once?'checked':''}>Κάθε λίστα να παίζει μία φορά στο διάλειμμα, χωρίς επανάληψη</label></section>
 <section class="card stack" style="flex:1 1 380px"><h2>Αρχεία</h2><p class="mut" style="margin:0;overflow-wrap:anywhere">${esc(D.folder)}</p><div class="row"><button class="b" data-a="folder">Άνοιγμα φακέλου</button><button class="b" data-a="rescan">Νέα ανάγνωση</button><button class="b" data-a="restore">Επαναφορά έτοιμων λιστών</button></div>
 <h2 style="margin-top:10px">Αντίγραφο και μεταφορά σε άλλον υπολογιστή</h2><p class="mut" style="margin:0">Ένα αρχείο ZIP με όλα: πρόγραμμα, λίστες, αργίες και μουσική.</p><ol class="steps"><li>Εδώ πατήστε «Νέο αντίγραφο». Ανοίγει ο φάκελος με το ZIP.</li><li>Αντιγράψτε το ZIP σε USB.</li><li>Στον άλλον υπολογιστή εγκαταστήστε το Μουσικό Κουδούνι και πατήστε «Επαναφορά από αντίγραφο».</li></ol><div class="row"><button class="b" data-a="backup">Νέο αντίγραφο</button><button class="b" data-a="rest">Επαναφορά από αντίγραφο</button></div>
 <h2 style="margin-top:10px">Σχετικά</h2><p style="margin:0">Μουσικό Κουδούνι ${esc(D.version)}<br>Ιδέα και σχεδιασμός: Σταμάτης Κοκολόγος, εκπαιδευτικός ΠΕ70, 22ο Δημοτικό Σχολείο Λαμίας</p><p class="mut" style="margin:0">Ελεύθερο λογισμικό, άδεια GPL-3.0.</p><button class="b danger" data-a="quit" style="align-self:flex-start">Έξοδος (δεν θα χτυπά)</button></section></div>`}

function render(){const V={today:vToday,week:vWeek,music:vMusic,off:vOff,set:vSet};const a=document.activeElement;let key=null;
 if(a&&main.contains(a)){const g=a.closest('[data-i]');key=a.id?'#'+a.id:a.dataset.f&&g?`[data-i="${g.dataset.i}"] [data-f="${a.dataset.f}"]`:a.dataset.a?`[data-a="${a.dataset.a}"]`:a.dataset.l?`[data-l="${a.dataset.l}"]`:null}
 main.innerHTML=V[page]();if(key){const e=main.querySelector(key);if(e)e.focus({preventScroll:true})}
 document.querySelectorAll('nav [data-page]').forEach(b=>{b.classList.toggle('on',b.dataset.page===page);b.toggleAttribute('aria-current',b.dataset.page===page)})}
let lastHtml='';
async function poll(){let s;try{s=await api('/api/state')}catch(e){$('#power').textContent='Δεν απαντά';$('#clock').textContent='';return}
 const old=S;S=s;$('#clock').textContent=s.now.slice(0,5);$('#power').textContent=!s.enabled?'Κλειστό':s.off?'Σήμερα δεν χτυπά':s.playing?'Παίζει':'Σε λειτουργία';
 if(old&&(old.librev!==s.librev||D.rev!==s.rev)&&!saveT&&!uploading){await load();if(page!=='today'&&!(document.activeElement&&main.contains(document.activeElement)&&/INPUT|SELECT/.test(document.activeElement.tagName)))render()}
 if(page==='today'&&!(document.activeElement&&['vol','brk'].includes(document.activeElement.id)&&document.activeElement.matches(':active,:focus')&&document.activeElement.id==='brk')&&!dragVol){const h=vToday();if(h!==lastHtml){lastHtml=h;render()}}}
let dragVol=false;

async function upload(list){const fs=[...list].filter(f=>/\.(mp3|wav|ogg)$/i.test(f.name)),bad=list.length-fs.length;if(!fs.length){toast('Δέχεται αρχεία MP3, WAV και OGG.',1);return}
 const to=C.lists.find(l=>l.id===sel);uploading=1;if(page==='music')render();let n=0;
 for(const f of fs)try{const r=await api('/api/upload?name='+encodeURIComponent(f.name),f,1);if(to&&!to.tracks.includes(r.path))to.tracks.push(r.path);n++}catch(e){toast(e.message,1)}
 uploading=0;if(to)try{await api('/api/config',C)}catch(e){toast(e.message,1)}
 await cmd('rescan');await load();render();if(n)toast(`${n===1?'Προστέθηκε 1 αρχείο':'Προστέθηκαν '+n+' αρχεία'}${bad?`. ${bad} δεν υποστηρίζονται`:''}`,bad>0)}

const A={power:()=>cmd('enable','',S.enabled?0:1),pause:()=>cmd(S.paused?'resume':'pause'),skip:()=>cmd('skip'),stop:()=>cmd('stop'),ring:()=>cmd('ring'),ext:()=>cmd('extend','',5),brk:()=>cmd('break','',+$('#brk').value),rain:()=>cmd('rain'),mute:()=>cmd('mute'),
 edit(){day=S.day;page='week';render()},async auto1(){await cmd('autostart','',1);await load();lastHtml='';await poll()},folder:()=>cmd('folder'),rescan:()=>cmd('rescan').then(()=>toast('Διαβάζεται ο φάκελος')),
 async restore(){try{const r=await api('/api/lists/restore',{});await load();render();toast(r.added?`Προστέθηκαν ${r.added} λίστες`:'Οι έτοιμες λίστες υπάρχουν ήδη')}catch(e){toast(e.message,1)}},
 restart(){cmd('restart');toast('Ξεκινά ξανά, περιμένετε λίγο')},quit(){if(confirm('Να κλείσει; Τα κουδούνια δεν θα χτυπούν μέχρι να το ανοίξετε ξανά.')){cmd('quit');main.innerHTML='<h1>Το Μουσικό Κουδούνι έκλεισε</h1><p>Μπορείτε να κλείσετε το παράθυρο.</p>';page='bye'}},
 pick:()=>$('#files').click(),
 async backup(){toast('Φτιάχνεται το αντίγραφο…');try{const r=await api('/api/backup',{});toast('Έτοιμο: '+r.path.split(/[\\/]/).pop())}catch(e){toast(e.message,1)}},
 rest(){if(confirm('Το πρόγραμμα και οι λίστες θα αντικατασταθούν από το αντίγραφο. Η μουσική σας μένει. Να συνεχίσω;'))$('#zip').click()},
 delbell(e){C.days[day].splice(+e.closest('[data-i]').dataset.i,1);render();save()},
 addbreak(){add('Διάλειμμα',600,'season','melody:kampanaki',70)},addbell(){add('Κουδούνι',20,'melody:kampanaki','',80)},
 copy(){let n=0;for(let i=0;i<7;i++){if(i===day||!((i<5)!==!!copyOff[i]))continue;C.days[i]=C.days[day].map(b=>({...b,id:uid()+i}));n++}if(!n){toast('Διαλέξτε ημέρα',1);return}render();save(1);setTimeout(()=>toast(`Αντιγράφηκε σε ${n} ${n===1?'ημέρα':'ημέρες'}`),500)},
 newlist(){const id=uid();C.lists.push({id,name:'Νέα λίστα',mode:'',only:false,mix:true,tracks:[],wishes:[]});sel=id;D.hits[id]=[];render();save();const e=main.querySelector('[data-l=name]');e.focus();e.select()},
 openpick(){pick=!pick;render()},popout(){window.open('/?page=music','koudouni_lists','width=1200,height=860')},
 duplist(){const l=C.lists.find(x=>x.id===sel),n=JSON.parse(JSON.stringify(l));n.id=uid();n.name=l.name+' (αντίγραφο)';C.lists.splice(C.lists.indexOf(l)+1,0,n);D.hits[n.id]=[...(D.hits[l.id]||[])];sel=n.id;render();save();const e=main.querySelector('[data-l=name]');e.focus();e.select()},
 dellist(){const l=C.lists.find(x=>x.id===sel);if(!confirm(`Να διαγραφεί η λίστα «${l.name}»; Τα αρχεία μουσικής μένουν.`))return;C.lists=C.lists.filter(x=>x!==l);sel='*';render();save()}};
function add(name,dur,music,end,vol){const B=C.days[day],l=B[B.length-1];let st=l?toMin(l.start)+Math.ceil(l.dur/60)+45:495;st=Math.min(st,1439);B.push({id:uid(),name,start:fromSec(st*60),dur,music,end,vol});render();save();const e=main.querySelector(`[data-i="${B.length-1}"] [data-f=start]`);if(e){e.focus();e.select()}}

document.addEventListener('click',e=>{const t=e.target.closest('button');if(!t)return;const d=t.dataset;
 if(d.page){page=d.page;lastHtml='';render();window.scrollTo(0,0)}else if(d.day!==undefined){day=+d.day;copyOff={};render()}else if(d.list){sel=d.list;pick=false;render()}
 else if(d.prev)cmd('preview',d.prev);
 else if(d.mv){const l=C.lists.find(x=>x.id===sel),a=avail(l),i=a.indexOf(d.p),j=i+ +d.mv;if(j<0||j>=a.length)return;[a[i],a[j]]=[a[j],a[i]];l.tracks=[...a,...l.tracks.filter(x=>!a.includes(x))];l.seq=true;render();save();main.querySelector(`[data-mv="${d.mv}"][data-p="${CSS.escape(d.p)}"]`)?.focus()}
 else if(d.rm){drop(C.lists.find(x=>x.id===sel),d.rm);render();save()}
 else if(d.rmw!==undefined){C.lists.find(x=>x.id===sel).wishes.splice(+d.rmw,1);D.hits[sel].splice(+d.rmw,1);render();save()}
 else if(d.rmo!==undefined){C.offs.splice(+d.rmo,1);render();save()}
 else if(d.delfile){if(confirm('Να διαγραφεί το αρχείο από τον φάκελο του κουδουνιού;\n'+d.delfile))api('/api/delete?track='+encodeURIComponent(d.delfile),{}).then(load).then(render).catch(x=>toast(x.message,1))}
 else if(d.a&&A[d.a])A[d.a](t)});
main.addEventListener('input',e=>{if(e.target.id==='vol'){dragVol=true;$('#volv').textContent=e.target.value}});
main.addEventListener('change',e=>{const t=e.target,d=t.dataset;
 if(t.id==='vol'){dragVol=false;cmd('vol','',+t.value);return}
 if(t.id==='auto'){cmd('autostart','',t.checked?1:0).then(load).then(render);return}
 if(t.id==='once'){C.once=t.checked;save();return}
 if(d.copy){copyOff[d.copy]=(+d.copy<5)!==t.checked;return}
 if(d.pick){const l=C.lists.find(x=>x.id===sel);if(t.checked)l.tracks.push(d.pick);else drop(l,d.pick);save();const y=main.querySelector('.pick').scrollTop;setTimeout(()=>{render();main.querySelector('.pick').scrollTop=y},0);return}
 if(d.hol){C.holidays[d.hol]=t.checked;save();return}
 if(d.addto){const l=C.lists.find(x=>x.id===t.value);if(l&&!l.tracks.includes(d.addto)){l.tracks.push(d.addto);save()}t.value='';return}
 if(d.f){const b=C.days[day][+t.closest('[data-i]').dataset.i],f=d.f;let v;
  if(f==='start'||f==='endt'){v=parseT(t.value);if(!v){t.classList.add('bad');toast('Γράψτε την ώρα όπως 09:40',1);return}
   if(f==='start')b.start=v;else{const s=(toMin(v)-toMin(b.start))*60;if(s<=0){t.classList.add('bad');toast('Η λήξη πρέπει να είναι μετά την έναρξη',1);return}b.dur=s}}
  else if(f==='m'||f==='s'){const g=t.closest('.dur'),q=(+g.querySelector('[data-f=m]').value||0)*60+(+g.querySelector('[data-f=s]').value||0);if(q<1||q>14400){t.classList.add('bad');toast('Η διάρκεια πρέπει να είναι έως 4 ώρες και όχι μηδέν',1);return}b.dur=q}
  else if(f==='vol')b.vol=Math.max(0,Math.min(100,Math.round(+t.value)||0));else b[f]=t.value;
  save();const next=e;setTimeout(()=>{if(page==='week'){C.days[day].sort((x,y)=>x.start<y.start?-1:x.start>y.start?1:0);render()}},0);return}
 const L=C.lists.find(x=>x.id===sel);
 if(d.l){if(t.type==='checkbox')L[d.l]=t.checked;else if(d.l==='efrom'||d.l==='eto')L[d.l]=Math.round(+t.value)||0;else L[d.l]=t.value;if(d.l==='mode'&&t.value==='date'){L.from=L.from||'01-01';L.to=L.to||'01-31'}save();setTimeout(render,0);return}
 if(d.d||d.m){const k=d.d||d.m,m=main.querySelector(`[data-m=${k}]`).value,x=main.querySelector(`[data-d=${k}]`),mx=new Date(2024,+m,0).getDate(),q=Math.max(1,Math.min(mx,Math.round(+x.value)||1));L[k]=String(m).padStart(2,'0')+'-'+String(q).padStart(2,'0');save();setTimeout(render,0)}});
main.addEventListener('submit',e=>{e.preventDefault();if(e.target.id==='wf'){const t=$('#wt').value.trim();if(!t)return;C.lists.find(x=>x.id===sel).wishes.push({t,a:$('#wa').value.trim()});D.hits[sel].push('');render();save()}
 if(e.target.id==='of'){const a=$('#oa').value,b=$('#ob').value||a;if(b<a){toast('Το «Έως» είναι πριν από το «Από»',1);return}C.offs.push({name:$('#on').value.trim(),from:a,to:b});C.offs.sort((x,y)=>x.from<y.from?-1:1);render();save()}});
$('#zip').addEventListener('change',async e=>{const f=e.target.files[0];e.target.value='';if(!f)return;toast('Γίνεται επαναφορά…');try{const r=await api('/api/restorezip',f,1);await load();render();toast('Έγινε επαναφορά'+(r.files?`, με ${r.files} αρχεία μουσικής`:''))}catch(x){toast(x.message,1)}});
$('#files').addEventListener('change',e=>{upload(e.target.files);setTimeout(()=>e.target.value='',1000)});
addEventListener('dragover',e=>{e.preventDefault();document.body.classList.add('drag')});addEventListener('dragleave',e=>{if(!e.relatedTarget)document.body.classList.remove('drag')});
addEventListener('drop',e=>{e.preventDefault();document.body.classList.remove('drag');if(e.dataTransfer.files.length){if(page!=='music'){page='music';sel='*'}upload(e.dataTransfer.files)}});
if(solo)document.body.classList.add('solo');
(async()=>{try{await load();await poll();render()}catch(e){main.innerHTML='<h1>Δεν άνοιξε</h1><p>'+esc(e.message)+'</p>'}setInterval(poll,1000)})();
