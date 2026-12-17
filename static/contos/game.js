'use strict';
const drawings=[
 '<circle cx="80" cy="32" r="9"/><path d="M80 43v31m-18-18 18-9 18 9M80 74 67 94m13-20 13 20M35 103q20-12 45-4t45 0M46 111q35-8 68 0"/>',
 '<path d="M63 77V30l45-10v45M63 42l45-10"/><ellipse cx="52" cy="79" rx="11" ry="8"/><ellipse cx="97" cy="68" rx="11" ry="8"/><path class="art-red" d="m34 24 91 78m-12-3 12 3-3-13"/>',
 '<circle cx="80" cy="64" r="31"/><circle cx="80" cy="64" r="21"/><path d="M30 27v71m-7-71v20q7 12 14 0V27m92 0q-12 21 0 36v35M48 108q30-7 61 0"/>',
 '<path d="M43 108V23h75v85M53 108V33h55v75M63 45h33M70 60h20"/><circle cx="96" cy="78" r="3"/><path class="art-red" d="M27 111h107M56 16h49"/>',
 '<path d="M14 94q28-35 63 0 32-47 69-3M16 109q53-26 129-1"/><circle cx="111" cy="35" r="14"/><path d="m35 20 2 7m8-12 2 6"/>',
 '<rect x="32" y="20" width="96" height="83" rx="5"/><path d="M48 20v83m64-83v83M32 38h16m-16 19h16m-16 19h16m-16 19h16m64-57h16m-16 19h16m-16 19h16m-16 19h16"/><path class="art-red" d="m68 45 29 17-29 17Z"/>',
 '<path d="m51 25 8 78h42l8-78ZM56 61q16 8 27 0 12-7 23 0M63 110h34"/><path class="art-red" d="M80 15q-13 16 0 16t0-16Z"/>',
 '<rect x="32" y="20" width="96" height="88" rx="2"/><rect x="41" y="29" width="78" height="70"/><circle cx="65" cy="49" r="8"/><circle cx="97" cy="53" r="7"/><path d="M50 88V73q15-23 30 0v15m3 0V74q14-16 27 0v14"/>',
 '<path d="M24 102h25V83h24V64h24V45h24V26h19M24 111h116"/><path class="art-red" d="M33 57V27m-8 8 8-8 8 8"/>',
 '<path d="M42 103V32h76v71M80 32v71M42 68h76M30 110h100"/><path class="art-red" d="m23 18 2-5 2 5 5 2-5 2-2 5-2-5-5-2Zm109 24 2-5 2 5 5 2-5 2-2 5-2-5-5-2Z"/>',
 '<path d="M40 53h80v53H40Zm-7-18h94v18H33Zm47 0v71"/><path class="art-red" d="M80 35q-35-1-25-18 12-12 25 18Zm0 0q35-1 25-18-12-12-25 18Z"/>',
 '<path d="M56 24h48v24q0 23-24 23T56 48Zm24 47v31m-19 5h38"/><path class="art-red" d="M47 16h66M61 43h38"/><text x="22" y="99" class="art-letter">V</text>',
 '<path d="m39 43 41-21 42 21v50l-42 21-41-21Zm0 0 41 21 42-21M80 64v50M60 32l42 21v17"/><path class="art-red" d="m55 68 12 6m-12 2 12 6"/>',
 '<path d="M31 28h98v58H82l-22 19V86H31Z"/><path class="art-red" d="m58 48 15 20m0-20L58 68M88 49h20m-20 17h12"/>',
 '<rect x="38" y="20" width="62" height="83" rx="7" transform="rotate(-10 69 61)"/><rect x="60" y="25" width="62" height="83" rx="7" transform="rotate(12 91 66)"/><path class="art-red" d="m92 48 13 17-13 17-13-17Z"/>',
 '<path d="m40 48 9-23 20 18 23-1 19-17 8 29-8 34-31 17-29-17Z"/><circle cx="64" cy="62" r="3"/><circle cx="96" cy="62" r="3"/><path class="art-red" d="m73 77 7 5 7-5m-7 5v9"/>',
 '<path d="M43 18h62l13 14v77H43Zm62 0v18h13M56 51h43m-43 12h38m-38 12h25"/><path class="art-red" d="m78 94 4-7 6 1 1 7-5 5Z"/>',
 '<path d="M19 43q25-17 48-4M95 38q25 15 47 0M20 103q28-14 51-2M99 104q21-13 43-6M58 80h46l-8 12H66Zm22 0V40l20 30H80"/><path class="art-red" d="m46 30 5 9m63 55 7 10"/>',
 '<path d="M28 26h104v82H28ZM28 47h45m22 0h37M47 26v21m65-21v21M28 76h28m47 0h29m-85 0v32m65-32v32"/><path class="art-red" d="m75 51 14-2 12 13-7 18-20-3-6-12Z"/>',
 '<path d="M47 108V27l11-12h45l11 12v81M47 32h67M80 32v76M55 45h17v28H55Zm33 0h17v28H88Z"/><path class="art-red" d="M57 21h46M57 91h15m16 0h16"/>',
 '<path d="M28 50h39v27q-20 18-39 0Zm39 5h9q16 13-9 17m24-22h39v27q-19 18-39 0Zm39 5h6q16 13-6 17M20 93h58m5 0h57M40 37q-8-7 0-14m65 14q8-7 0-14"/>',
 '<path d="m67 29-8 16 9 18-23 44h70L92 63l9-18-8-16-13 10ZM68 63h24"/><path class="art-red" d="M66 21q14-13 28 0M53 109h54"/>',
 '<path d="m25 65 45-8V22q10-12 20 0v35l45 8v12l-45-2v21l15 8v6l-25-5-25 5v-6l15-8V75l-45 2Z"/>',
 '<path class="art-red" d="m31 53 49-35 49 35M43 48v60h75V48Z"/><path d="M71 109V80h20v29M54 57h12v12H54Zm41 0h12v12H95Z"/>',
 '<path d="m28 45 52-23 52 23-52 23Zm20 10v26q32 20 64 0V55M132 45v43m-5 0h10v15h-10Z"/><path class="art-red" d="M44 104h72"/>',
 '<rect x="26" y="32" width="108" height="60" rx="3"/><path d="M35 43q10 0 10-6m71 0q0 6 10 6M35 81q10 0 10 6m71 0q0-6 10-6"/><circle cx="80" cy="62" r="17"/><path class="art-red" d="M49 105h65m-11 0 11-8m0 8-11 8"/>',
 '<path d="m36 62 9-30h69l12 30v35H36Zm0 0h90M51 40h54l5 17H47ZM43 97v11m76-11v11M45 78h12m48 0h12"/><path class="art-red" d="M68 20h24v12H68Z"/>',
 '<path d="M57 88 39 66q-11-21-1-25l21 25-10-33q-3-18 7-18l14 40-5-38q0-14 9-10l11 45 1-27q2-17 11-9l6 50q1 27-23 39Z"/><path class="art-red" d="m117 29 12-7m-9 24 15 2m-18 16 12 8"/>',
 '<rect x="34" y="37" width="92" height="68" rx="8"/><path d="M62 37V23h36v14M50 38v67m60-67v67M71 70h18v13H71Z"/><path class="art-red" d="M44 114h72"/>',
 '<path d="M35 22h74l17 17v72H35Zm74 0v20h17M49 53h53m-53 14h43m-43 14h48"/><path class="art-red" d="M83 98q17-8 29-1"/>',
 '<circle cx="80" cy="63" r="34"/><circle cx="80" cy="63" r="18"/><path d="M80 16v20m0 54v20M33 63h20m54 0h20"/><path class="art-red" d="m47 24 11 5m48 71 11 5"/>',
 '<path d="M44 111V17h74v94M52 111V25h58v86"/><circle cx="99" cy="74" r="3"/><text x="61" y="53" class="art-small">302</text>',
 '<path d="M31 49q49-32 98 0v27q-49 26-98 0Zm49-10v48M32 56H20v16h12m97-16h11v16h-11"/><circle cx="116" cy="22" r="5"/><circle cx="103" cy="10" r="3"/><path class="art-red" d="M57 96q23-8 46 0m-37 12h27"/>',
 '<path d="m30 78 16-44h18l4 27q13 18 38 14l22 8v16H30Zm1 12h95M45 99v13m68-13v13"/><path class="art-red" d="m48 45 11 4m-14 6 13 4"/>',
 '<path d="M38 109V23h84v86M80 23v86M38 63h84M28 111h104"/><circle cx="61" cy="46" r="7"/><path class="art-red" d="M49 104V82q12-19 24 0v22"/>',
 '<path d="M34 25h93v80H34Zm10 11h33v33H44Zm43 0h29m-29 11h29m-29 11h20M44 82h72m-72 10h60"/><path class="art-red" d="m52 62 6-14 9 12"/>',
 '<ellipse cx="80" cy="54" rx="54" ry="20"/><path d="M26 54v21q54 42 108 0V54M43 86v24m73-24v24"/><ellipse cx="80" cy="53" rx="20" ry="9"/><path class="art-red" d="M55 32h50"/>',
 '<path d="M45 84h70L105 72V48q-3-25-25-25T55 48v24ZM68 92q12 16 24 0M80 23v-9"/><path class="art-red" d="M30 41q-13 22 0 40m100-40q13 22 0 40"/>',
 '<path d="m39 52 8-25h66l10 25v43H39Zm0 0h84M50 37h59m-61 58v13m66-13v13"/><circle cx="80" cy="76" r="12"/><path class="art-red" d="m80 76 8-8m-8 8-8-8m8 8v12"/>',
 '<rect x="29" y="28" width="102" height="73" rx="6"/><path d="m45 37 15 30h40l15-30ZM57 80h46"/><circle cx="63" cy="51" r="11"/><circle cx="97" cy="51" r="11"/><path class="art-red" d="M44 18h72"/>',
 '<path d="M41 55q-15-25-22-14m22 14h43l19-31 14-7 2 15 15 16-5 12-17-6-7 26H51L37 70Zm7 25-7 29m20-29-1 29m31-29 7 29m8-34 12 34"/><circle cx="118" cy="38" r="2"/><path class="art-red" d="M107 25q-17 9-22 27"/>',
 '<path d="m29 50 35-15 34 17v48l-35 16-34-16Zm0 0 34 17 35-15M63 67v49m17-73 20-23 28 10v38l-20 13"/><path class="art-red" d="M100 20v22l28-12"/>',
 '<path d="M37 47h86v61H37ZM31 37h98v10H31Zm16 15v12m18-12v12m18-12v12m18-12v12m-48 15h52"/><path class="art-red" d="M70 27h20m-14-9h8"/>',
 '<path d="M32 25h98v82H32Zm13 12h71m-71 10h71M45 61h30v30H45Zm40 0h31m-31 12h31m-31 12h31"/><path class="art-red" d="M54 68h12v16H54Z"/>',
 '<path d="M38 105V28h84v77M80 28v77M80 28l-31 9v58l31 10m0-77 31 9v58l-31 10M31 110h99"/><path class="art-red" d="m123 47 14-6m-14 17 19-3"/>',
 '<path d="M71 25v43q-11 15 0 22 13 6 19-4V25Zm-1 79h22M54 47v20m52-30v39M36 56v13m88-18v19"/><path class="art-red" d="M73 18h15M56 96q24 19 49-4"/>',
 '<path d="M41 33h77v71H41Zm8-10h77v73M56 51h45m-45 12h34"/><circle cx="79" cy="83" r="7"/><path class="art-red" d="M71 83h16"/>',
 '<path d="M44 25v72m0-66q33-20 70-1v46q-37-19-70 0M34 108h27"/><path class="art-red" d="M58 34v14h14V30m0 18v14h14V46m0 16v12h14V60"/>',
 '<path d="M54 65V23h50v42M48 65h64v17H48Zm7 17-8 27m57-27 8 27M66 35h26m-26 12h26"/><path class="art-red" d="M29 114h102"/>',
 '<path d="M64 34q0-16 18-16t18 18q0 13-18 24v18"/><circle cx="82" cy="95" r="3"/><circle class="art-red" cx="81" cy="60" r="48" stroke-dasharray="2 10"/>'
];
const $=s=>document.querySelector(s),rules=$('#rules'),reader=$('#reader'),storageKey='contos-de-durmir-v1';let cards=[],selected=0,filter='all',solved=new Set();
try{const stored=JSON.parse(localStorage.getItem(storageKey)||'[]');if(Array.isArray(stored))solved=new Set(stored.filter(n=>Number.isInteger(n)&&n>=1&&n<=50))}catch{}
const escapeHTML=s=>String(s).replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
const normalize=s=>s.normalize('NFD').replace(/[\u0300-\u036f]/g,'').toLowerCase();
function art(c){return `<svg class="case-art" viewBox="0 0 160 130" role="img" aria-label="Ilustração de ${escapeHTML(c.title)}"><circle class="art-disc" cx="80" cy="64" r="52"/><g fill="none" stroke="currentColor" stroke-width="2.2" stroke-linejoin="round" stroke-linecap="round">${drawings[c.id-1]}</g></svg>`}
function save(){try{localStorage.setItem(storageKey,JSON.stringify([...solved]))}catch{}}
function renderCards(){const query=normalize($('#search').value.trim());const visible=cards.filter(c=>(!query||normalize(c.title).includes(query)||String(c.id).padStart(2,'0').includes(query))&&(filter==='all'||(filter==='read'?solved.has(c.id):!solved.has(c.id))));$('#cards').innerHTML=visible.map(c=>`<button class="case-card ${solved.has(c.id)?'is-solved':''}" data-id="${c.id}" aria-label="Abrir conto ${c.id}: ${escapeHTML(c.title)}"><span class="card-number">CONTO ${String(c.id).padStart(2,'0')}</span>${art(c)}<span class="card-title">${escapeHTML(c.title)}</span><span class="card-foot">${solved.has(c.id)?'✓ Desvendado':'Abrir o mistério'} <span aria-hidden="true">↗</span></span></button>`).join('');$('#empty').hidden=!!visible.length;$('#resultCount').textContent=visible.length===50?'50 contos à sua espera':`${visible.length} ${visible.length===1?'conto encontrado':'contos encontrados'}`;$('#progress').textContent=`${solved.size} de 50 desvendados`;$('#resetProgress').disabled=!solved.size;document.querySelectorAll('[data-id]').forEach(b=>b.onclick=()=>openCard(+b.dataset.id));document.querySelectorAll('[data-filter]').forEach(b=>b.setAttribute('aria-pressed',String(filter===b.dataset.filter)))}
function conceal(){ $('#solution').hidden=true;$('#solution').textContent='';$('#reveal').setAttribute('aria-expanded','false');$('#reveal').innerHTML='Revelar a solução <span aria-hidden="true">↗</span>';$('#solutionNote').hidden=false;$('.truth').classList.remove('revealed')}
function openCard(id){selected=cards.findIndex(c=>c.id===id);if(selected<0)return;const c=cards[selected];conceal();$('#storyNumber').textContent=`CONTO Nº ${String(c.id).padStart(2,'0')}`;$('#storyArt').innerHTML=art(c);$('#storyTitle').textContent=c.title;$('#storyText').textContent=c.story;$('#readerPosition').textContent=`${selected+1} / ${cards.length}`;updateSolvedButton();if(!reader.open)reader.showModal();reader.scrollTop=0;$('.reader-body').scrollTop=0;$('#closeReader').focus({preventScroll:true})}
function updateSolvedButton(){const done=solved.has(cards[selected]?.id);$('#markSolved').textContent=done?'✓ Conto desvendado · desfazer':'Marcar como desvendado';$('#markSolved').setAttribute('aria-pressed',String(done))}
function step(direction){openCard(cards[(selected+direction+cards.length)%cards.length].id)}
$('#reveal').onclick=()=>{const reveal=$('#solution').hidden;if(reveal){$('#solution').textContent=cards[selected].solution;$('#solution').hidden=false;$('#reveal').setAttribute('aria-expanded','true');$('#reveal').innerHTML='Ocultar a solução <span aria-hidden="true">↙</span>';$('#solutionNote').hidden=true;$('.truth').classList.add('revealed')}else conceal()};
$('#markSolved').onclick=()=>{const id=cards[selected].id;solved.has(id)?solved.delete(id):solved.add(id);save();updateSolvedButton();renderCards()};
$('#closeReader').onclick=()=>reader.close();reader.addEventListener('close',conceal);$('#previous').onclick=()=>step(-1);$('#next').onclick=()=>step(1);reader.addEventListener('keydown',e=>{if(e.key==='ArrowRight'){e.preventDefault();step(1)}if(e.key==='ArrowLeft'){e.preventDefault();step(-1)}});
$('#openRules').onclick=()=>rules.showModal();$('#closeRules').onclick=()=>rules.close();$('#startReading').onclick=()=>rules.close();for(const dialog of [rules,reader])dialog.addEventListener('click',e=>{if(e.target===dialog){const r=dialog.getBoundingClientRect();if(e.clientX<r.left||e.clientX>r.right||e.clientY<r.top||e.clientY>r.bottom)dialog.close()}});
$('#search').addEventListener('input',renderCards);document.querySelectorAll('[data-filter]').forEach(b=>b.onclick=()=>{filter=b.dataset.filter;renderCards()});$('#clearSearch').onclick=()=>{$('#search').value='';filter='all';renderCards()};
$('#random').onclick=()=>{const unseen=cards.filter(c=>!solved.has(c.id));const pool=unseen.length?unseen:cards;openCard(pool[Math.floor(Math.random()*pool.length)].id)};
$('#resetProgress').onclick=()=>{if(confirm('Limpar os contos marcados como desvendados neste navegador?')){solved.clear();save();renderCards()}};
async function load(){try{const response=await fetch('/static/contos/cards.json');if(!response.ok)throw Error('Falha ao abrir o arquivo');const data=await response.json();if(!Array.isArray(data)||data.length!==50||data.some((c,i)=>c.id!==i+1||!c.title||!c.story||!c.solution)||drawings.length!==50)throw Error('Arquivo de contos incompleto');cards=data;renderCards();$('#random').disabled=false}catch{$('#resultCount').textContent='Não foi possível abrir os contos. Recarregue a página para tentar novamente.'}}
rules.showModal();load();
