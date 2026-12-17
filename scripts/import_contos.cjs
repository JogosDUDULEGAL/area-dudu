const fs=require('fs'),path=require('path');
const source=process.argv[2];if(!source)throw Error('Informe o arquivo de histórias anexado');
const text=fs.readFileSync(source,'utf8').replace(/^\uFEFF/,'');
const cards=text.split(/^-{20,}\s*$/m).flatMap(block=>{const m=block.trim().match(/^(\d+)\.\s+([^\r\n]+)\r?\n\s*A HISTÓRIA\s*\r?\n([\s\S]*?)\r?\n\s*A SOLUÇÃO\s*\r?\n([\s\S]+)$/);return m?[{id:+m[1],title:m[2].trim(),story:m[3].trim().replace(/\r\n/g,'\n'),solution:m[4].trim().replace(/\r\n/g,'\n')}]:[]});
if(cards.length!==50||cards.some((c,i)=>c.id!==i+1||!c.title||!c.story||!c.solution))throw Error('O arquivo precisa conter exatamente 50 contos completos e numerados');
const target=path.join(__dirname,'../static/contos/cards.json');fs.mkdirSync(path.dirname(target),{recursive:true});fs.writeFileSync(target,JSON.stringify(cards,null,2)+'\n');console.log(`Importados ${cards.length} contos sem alterar histórias e soluções`);
