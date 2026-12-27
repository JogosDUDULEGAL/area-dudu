const {chromium}=require('../.ui-test/node_modules/playwright');
const fs=require('node:fs');
const assert=require('node:assert/strict');
(async()=>{const browser=await chromium.launch({channel:'chrome',headless:true});try{
 for(const width of [390,1440]){
  const page=await browser.newPage({viewport:{width,height:900}});
  const errors=[];page.on('pageerror',e=>errors.push(e.message));
  await page.route('https://palavria.test/**',route=>route.fulfill({contentType:'text/html',body:fs.readFileSync('static/palavriadu.html','utf8').replace('<script src="/static/room-session.js?v=2"></script>','<script>window.RoomSession={load:()=>null,save:()=>{}}</script>')}));
  await page.goto('https://palavria.test/');
  await page.evaluate(()=>{state={phase:'writing',round:1,rounds:7,word:'Teste',classes:['Substantivo'],deadline:Date.now()+90000,me:{id:'a',theme:'rosa',submitted:false},players:[]};render();window.originalAnswer=document.querySelector('#answer')});
  await page.locator('#answer').fill('Definição ainda incompleta');
  await page.locator('#answer').evaluate(e=>{e.focus();e.setSelectionRange(9,9)});
  await page.evaluate(()=>{state.players=[{id:'b',submitted:true}];render()});
  assert.deepEqual(await page.locator('#answer').evaluate(e=>({same:e===window.originalAnswer,focused:e===document.activeElement,start:e.selectionStart,value:e.value})),{same:true,focused:true,start:9,value:'Definição ainda incompleta'});
  await page.evaluate(()=>{state.me.submitted=true;render()});
  assert.equal(await page.locator('#edit').isVisible(),true);
  await page.evaluate(()=>{state.me.submitted=false;render()});
  assert.equal(await page.locator('#answer').isEnabled(),true);
  await page.evaluate(()=>{state.phase='reveal';state.options=['a','b','c'].map(id=>({id:'player-'+id,kind:'player',text:'Texto '+id,ownerName:id,isOwn:id==='a'}));render();window.sent=[];send=(type,data)=>window.sent.push({type,data})});
  assert.equal(await page.locator('[data-exact="a"]').count(),0);
  await page.locator('[data-exact="b"]').click();await page.locator('[data-exact="c"]').click();
  await page.evaluate(()=>render());
  assert.equal(await page.locator('[aria-pressed="true"]').count(),2);
  await page.locator('#confirm-exact').click();
  assert.deepEqual(await page.evaluate(()=>window.sent),[{type:'exactVote',data:{playerIds:['b','c']}}]);
  assert.deepEqual(errors,[]);await page.close();
 }
 console.log('PASS: desktop/mobile preserve textarea identity, focus, cursor, draft and multiple cravada selections');
}finally{await browser.close()}})().catch(e=>{console.error(e);process.exit(1)});
