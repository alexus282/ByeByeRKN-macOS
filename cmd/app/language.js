'use strict'
// Catalog values contain English and Persian. Source phrases are Russian.
let language = 'ru'
let localeTag = 'ru-RU'
let countries = new Intl.DisplayNames(['ru'], { type: 'region' })
const phraseKeys = Object.keys(translations)
  .filter(key => key.length > 1)
  .sort((a,b) => b.length - a.length)

function tr(value) {
  if (language === 'ru' || typeof value !== 'string' || !/[а-яё]/i.test(value)) return value
  const index = language === 'fa' ? 1 : 0
  if (Object.hasOwn(translations,value)) return translations[value][index]
  // Status lines have variable profile names, timeouts, cities and counters.
  let line = value.replace(/(Повтор через \d+) с$/, '$1 секунд')
  for (const key of phraseKeys) {
    if (line.includes(key)) line = line.replaceAll(key,translations[key][index])
    if (!/[а-яё]/i.test(line)) break
  }
  return line
}

// Keep the original text node for each static label. Do not rewrite innerHTML
// or re-create form controls, open dialogs, the canvas or the native bridge.
function staticLabels() {
  const bindings = []
  const walk = document.createTreeWalker(document.body,NodeFilter.SHOW_TEXT)
  while (walk.nextNode()) {
    const node = walk.currentNode
    if (node.parentElement.closest('script,style,option[lang],#log')) continue
    const key = node.nodeValue.trim().replace(/\s+/g,' ')
    if (Object.hasOwn(translations,key)) bindings.push(() => {
      if (node.isConnected) node.nodeValue = tr(key)
    })
  }
  for (const attr of ['title','aria-label']) {
    for (const node of document.querySelectorAll('[' + attr + ']')) {
      const phrase = node.getAttribute(attr)
      if (Object.hasOwn(translations,phrase)) bindings.push(() => node.setAttribute(attr,tr(phrase)))
    }
  }
  return bindings
}
const labels = staticLabels()

function applyLanguage(next) {
  if (!['ru','en','fa'].includes(next) || language === next) return
  language = next
  localeTag = {ru:'ru-RU',en:'en-US',fa:'fa-IR-u-nu-latn'}[next]
  countries = new Intl.DisplayNames([next],{type:'region'})
  document.documentElement.lang = next
  document.documentElement.dir = next === 'fa' ? 'rtl' : 'ltr'
  for (const render of labels) render()
  for (const item of $('countries').children) {
    item.querySelector('span:last-of-type').textContent = countryName(item.dataset.code)
    const hint = item.querySelector('small')
    if (hint) hint.textContent = tr('По пингу и скорости')
  }
  delete $('tag').dataset.code
  delete $('originFlag').dataset.country
  delete $('detailList').dataset.key
  const journal = $('log')
  if (!journal.children.length) journal.textContent = tr(journal.dataset.empty || 'Подключений пока нет')
  for (const row of journal.children) {
    row.lastChild.textContent = tr(row.dataset.message)
    row.firstChild.textContent = new Date(Number(row.dataset.timestamp)).toLocaleTimeString(localeTag)
  }
}
