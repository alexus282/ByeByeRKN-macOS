const fs = require('node:fs'),vm = require('node:vm'),assert=require('node:assert/strict')
const code=fs.readFileSync('cmd/app/app.js','utf8'), html=fs.readFileSync('cmd/app/index.html','utf8')
const ids=Array.from(html.matchAll(/\bid="([^"]+)"/g), match=>match[1])
assert.equal(ids.length, new Set(ids).size)
for(const [,id] of code.matchAll(/(?:\$|\btext)\('([A-Za-z0-9_-]+)'/g)){
    assert(ids.includes(id), id+' missing')
}
const nodes=Object.fromEntries(ids.map(id=>[id,{}]))
const ctx={ tr:value=>value, $:id=>nodes[id],text:(id,value)=>{nodes[id].textContent=value} }
vm.runInNewContext(code.slice(code.indexOf('const milliseconds'),code.indexOf('function showNetwork')),ctx)
const test = (psi, state, warp, relay, route, main, extra) => {
  ctx.showLatency({State:state, RTT:warp, PsiphonRTT:relay, RouteRTT:route, Mask:'LIGHT'},psi)
  assert.equal(nodes.ping.innerHTML, main + ' <small>мс</small>')
  assert.equal(nodes.transport.textContent, extra)
  assert.equal(nodes.pingTitle.textContent, psi ? 'Общий пинг' : 'Пинг WARP')
}
const chain = 'WARP → Psiphon'
// None of the three measurements is the sum of the others.
test(true, 'connected', 29, 57, 78, '78', chain)
test(true, 'connected', 12, 44, 49, '49', chain)
test(true, 'connected', 35, 42, 0, '—', chain)
test(true, 'connected', 35, 42, undefined, '—', chain)
test(true, 'connected', 0, 0, 113, '113', chain)
test(false, 'connected', 35, 85, 114, '35', 'AmneziaWG · LIGHT')
test(true, 'idle', 35, 85, 114, '—', chain)
test(true, 'error', 35, 85, 114, '—', chain)
console.log('PASS', ids.length, 'HTML IDs, independent route latency, WARP, updates, timeout and disconnect')
