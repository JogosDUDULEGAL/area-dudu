// Credentials are saved separately from large drawing drafts. A quota failure must
// never interrupt a joined message or discard the player's active room on reload.
window.RoomSession={
 save(key,value){const raw=JSON.stringify(value);for(const storage of ['sessionStorage','localStorage']){try{if(value)window[storage].setItem(key,raw);else window[storage].removeItem(key)}catch{}}try{document.cookie=encodeURIComponent(key)+'='+ (value?encodeURIComponent(raw):'')+'; Path=/; SameSite=Lax; Max-Age='+(value?604800:0)+(location.protocol==='https:'?'; Secure':'')}catch{}},
 load(key){const candidates=[];try{candidates.push(sessionStorage.getItem(key))}catch{};try{candidates.push(localStorage.getItem(key))}catch{};const prefix=encodeURIComponent(key)+'=';let cookie;try{cookie=document.cookie.split('; ').find(s=>s.startsWith(prefix))}catch{};if(cookie){try{candidates.push(decodeURIComponent(cookie.slice(prefix.length)))}catch{}}for(const raw of candidates){try{const value=JSON.parse(raw);if(value?.code&&value?.token)return value}catch{}}return null}
};
