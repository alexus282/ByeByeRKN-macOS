const assert = require('node:assert/strict')
const fs = require('node:fs')
const vm = require('node:vm')

const read = file => fs.readFileSync(file, 'utf8')
const translations = JSON.parse(read('internal/locale/strings.json'))
const html = read('cmd/app/index.html')
const source = read('cmd/app/language.js')
const app = read('cmd/app/app.js')
const nodes = {
  countries: { children: [] }, tag: { dataset: {} }, originFlag: { dataset: {} },
  detailList: { dataset: {} }, log: { dataset: {}, children: [] }
}
const document = {
  documentElement: {},
  createTreeWalker: () => ({ nextNode: () => false }),
  querySelectorAll: () => []
}
const ctx = vm.createContext({translations, document, NodeFilter: {}, $: id => nodes[id], prefs: {}})
vm.runInContext(source, ctx)
vm.runInContext(app.slice(app.indexOf('function format('), app.indexOf('function chart(')), ctx)

const row = { firstChild: {}, lastChild: {}, dataset: {
  timestamp: '1234567890', message: 'Нет ответа на пробы WARP. Повтор через 24 с'
}}
nodes.log.children.push(row)
for (const [lang, heading, delay, quantity] of [
  ['en', 'Overall ping', 'Retry in 24 seconds', '1.5 MB'],
  ['fa', 'پینگ کل', 'تلاش مجدد پس از 24 ثانیه', '\u20661.5 MB\u2069'],
  ['ru', 'Общий пинг', 'Повтор через 24 с', '1,5 МБ']
]) {
  assert(html.includes('lang="' + lang + '" value="' + lang + '"'))
  ctx.applyLanguage(lang)
  assert.equal(document.documentElement.lang, lang)
  assert.equal(document.documentElement.dir, lang === 'fa' ? 'rtl' : 'ltr')
  assert.equal(ctx.tr('Общий пинг'), heading)
  assert(row.lastChild.textContent.endsWith(delay), row.lastChild.textContent)
  assert.equal(ctx.format(1572864), quantity)
  assert.equal(ctx.duration(403), '00:06:43')
  if (lang !== 'ru') {
    for (const phrase of [row.lastChild.textContent, ctx.tr('Проверяю WARP · QUIC · MTU 1280')])
      assert.doesNotMatch(phrase, /\p{Script=Cyrillic}/u)
  }
}
ctx.applyLanguage('invalid')
assert.equal(document.documentElement.lang, 'ru')
console.log('PASS language switching, existing log rows, RTL, transfer units and timing')
