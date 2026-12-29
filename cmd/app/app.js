'use strict'
const $ = (id) => document.getElementById(id)
const regions = ['AUTO', 'AT', 'CA', 'CH', 'DE', 'FI', 'FR', 'GB', 'JP', 'NL', 'SE', 'SG', 'US']
const countryName = (code) =>
  code === 'US' ? tr('США') : /^[A-Z]{2}$/.test(code) ? countries.of(code) : tr('Автоматически')
const icon = (name) => '<svg aria-hidden="true"><use href="#' + name + '"/></svg>'
function flag(code) {
  if (!/^[A-Z]{2}$/.test(code)) return icon('net')
  const stripe = (colors, angle = 0) =>
    '<span class="flag" style="background:linear-gradient(' +
    angle +
    'deg,' +
    colors
      .split(' ')
      .reverse()
      .map((c, i, all) => '#' + c + ' ' + (i * 100) / all.length + '% ' + ((i + 1) * 100) / all.length + '%')
      .join(',') +
    ')"></span>'
  if (code === 'RU') return stripe('ffffff 0039a6 d52b1e')
  if (code === 'UA') return stripe('0057b7 ffd700')
  if (code === 'PL') return stripe('ffffff dc143c')
  if (code === 'DE') return stripe('111111 dd1426 ffce00')
  if (code === 'AT') return stripe('eb203b ffffff eb203b')
  if (code === 'NL') return stripe('bc2434 ffffff 264b9c')
  if (code === 'FR') return stripe('174393 ffffff ea3842', 270)
  const cross = (background, ink) =>
    '<path fill="#' +
    background +
    '" d="M0 0h36v24H0z"/><path fill="#' +
    ink +
    '" d="M10 0h5v24h-5zM0 9.5h36v5H0z"/>'
  const star = '<path d="M0-1.6 .4-.5 1.5-.5 .6.2 1 1.4 0 .7-1 1.4-.6.2-1.5-.5-.4-.5Z"/>'
  const paths = {
    SE: cross('006aa7', 'fecc02'),
    FI: cross('fff', '043780'),
    CH: '<path fill="#ed2029" d="M0 0h36v24H0z"/><path fill="#fff" d="M15.5 4h5v16h-5zM10 9.5h16v5H10z"/>',
    JP: '<path fill="#fff" d="M0 0h36v24H0z"/><circle fill="#be0035" cx="18" cy="12" r="7"/>',
    GB: '<path fill="#153677" d="M0 0h36v24H0z"/><path stroke="white" stroke-width="5" d="m0 0 36 24M36 0 0 24"/><path stroke="#db1f34" stroke-width="2" d="m0 0 36 24M36 0 0 24"/><path stroke="white" stroke-width="8" d="M18 0v24M0 12h36"/><path stroke="#db1f34" stroke-width="4" d="M18 0v24M0 12h36"/>',
    CA: '<path fill="white" d="M0 0h36v24H0z"/><path fill="#e51428" d="M0 0h8v24H0zM28 0h8v24h-8zM18 3l2 4 2-1-1 5 2-2 1 1 2-.3-1 3 1 1-5 3 1 1-3.5-.5V21h-1v-3.5L14 18l1-1-5-3 1-1-1-3.3 2 .3 1-1 2 2-1-5 2 1z"/>',
    SG:
      '<path fill="white" d="M0 0h36v24H0z"/><path fill="#ef3340" d="M0 0h36v12H0z"/><path fill="white" d="M9 1.5a4.5 4.5 0 1 0 0 9A5 5 0 0 1 9 1.5z"/><g fill="white">' +
      [0, 1, 2, 3, 4]
        .map(
          (i) =>
            '<g transform="translate(11 6) rotate(' +
            72 * i +
            ') translate(0 -2.7) scale(.63)">' +
            star +
            '</g>',
        )
        .join('') +
      '</g>',
    US:
      '<path fill="white" d="M0 0h36v24H0z"/>' +
      Array.from(
        { length: 7 },
        (_, i) => '<rect y="' + (i * 48) / 13 + '" width="36" height="1.85" fill="#c52240"/>',
      ).join('') +
      '<path fill="#1e3c75" d="M0 0h16v13H0z"/>' +
      Array.from(
        { length: 20 },
        (_, i) =>
          '<circle cx="' +
          (2 + 3 * (i % 5)) +
          '" cy="' +
          (2 + 3 * Math.floor(i / 5)) +
          '" r=".72" fill="white"/>',
      ).join(''),
  }
  if (paths[code])
    return (
      '<span class="flag"><svg viewBox="0 0 36 24" preserveAspectRatio="none">' +
      paths[code] +
      '</svg></span>'
    )
  return String.fromCodePoint(...[...code].map((c) => 127397 + c.charCodeAt(0)))
}
const cities = {
  WAW: 'Варшава',
  FRA: 'Франкфурт',
  HEL: 'Хельсинки',
  ARN: 'Стокгольм',
  AMS: 'Амстердам',
  VIE: 'Вена',
  PRG: 'Прага',
  BUD: 'Будапешт',
  RIX: 'Рига',
  TLL: 'Таллин',
  VNO: 'Вильнюс',
  DME: 'Москва',
  SVO: 'Москва',
  VKO: 'Москва',
  LED: 'Санкт-Петербург',
  KJA: 'Красноярск',
  SVX: 'Екатеринбург',
  OVB: 'Новосибирск',
  OTP: 'Бухарест',
  SOF: 'София',
  BEG: 'Белград',
  KIV: 'Кишинёв',
  DUS: 'Дюссельдорф',
  HAM: 'Гамбург',
  MUC: 'Мюнхен',
  BER: 'Берлин',
  TXL: 'Берлин',
  CPH: 'Копенгаген',
  OSL: 'Осло',
  LHR: 'Лондон',
  MAN: 'Манчестер',
  CDG: 'Париж',
  MRS: 'Марсель',
  MXP: 'Милан',
  FCO: 'Рим',
  ZRH: 'Цюрих',
  GVA: 'Женева',
  IST: 'Стамбул',
  EVN: 'Ереван',
  TBS: 'Тбилиси',
  GYD: 'Баку',
  ALA: 'Алматы',
  TAS: 'Ташкент',
  KBP: 'Киев',
  MSQ: 'Минск',
  ATH: 'Афины',
  LIS: 'Лиссабон',
  MAD: 'Мадрид',
  BCN: 'Барселона',
  BRU: 'Брюссель',
  DUB: 'Дублин',
  NRT: 'Токио',
  HND: 'Токио',
  KIX: 'Осака',
  SJC: 'Сан-Хосе',
  EWR: 'Ньюарк',
  IAD: 'Вашингтон',
  SIN: 'Сингапур',
  YYZ: 'Торонто',
  LAX: 'Лос-Анджелес',
  SEA: 'Сиэтл',
  ORD: 'Чикаго',
  HKG: 'Гонконг',
  DXB: 'Дубай',
  ICN: 'Сеул',
}
const defaults = Object.freeze({
  Language: 'ru',
  Motion: true,
  ShowSpeed: false,
  Mask: '',
  DNS: '',
  CheckInterval: 0,
  Position: '',
  NoReconnect: false,
  FreshServer: false,
  TelegramProxy: false,
  AutoConnect: false,
  QuitOnClose: false,
  HideIP: false,
  HideOrbits: false,
  Megabits: false,
})
const globe = makeGlobe(earthData)
const text = (name, value) => {
  value = tr(value)
  const node = $(name)
  if (node.textContent !== value) node.textContent = value
}
const controls = [...document.querySelectorAll('#preferences [data-key]')]
const proxyState = {
  loading: 'Загрузка списка',
  searching: 'Поиск MTProxy',
  ready: 'Прокси проверен',
  active: 'Telegram через MTProxy',
  fallback: 'Без прокси · через WARP',
}
function showSessionControls(event) {
  const connected = event.State === 'connected'
  const pending = !!event.ResetPending
  const reset = $('resetServer')
  reset.disabled = pending
  reset.hidden = pending && connected
  $('resetReconnect').hidden = !reset.hidden
  text('resetServer', pending ? 'Сброс запланирован' : 'Сбросить сервер')
  $('serverNote').toggleAttribute('data-error', !!event.ResetFailed)
  text(
    'serverNote',
    event.ResetFailed
      ? 'Не удалось сохранить сброс. Повторите попытку.'
      : pending
        ? connected
          ? 'Сброс запланирован. Текущий VPN работает.'
          : 'Следующее подключение начнётся с нового поиска.'
        : 'Новый поиск при следующем подключении',
  )
  const status = event.TelegramStatus
  const psi = options.Provider === 'psiphon'
  const on = prefs.TelegramProxy
  const changing = connected && !psi && on !== !!status
  $('tgReconnect').hidden = !changing
  const details = {
    loading: 'Список загружается через WARP.',
    searching: 'Проверяем доступность прокси через WARP.',
    ready: 'Ожидаем первое соединение Telegram.',
    active: 'Получен ответ на соединение Telegram.',
    fallback: 'Подходящий MTProxy пока не найден.',
  }
  const title = psi
    ? on
      ? 'Включён для WARP'
      : 'Прокси выключен'
    : proxyState[status] || (on && !connected ? 'Автоподбор включён' : 'Прокси выключен')
  text('tgState', title)
  $('tgState').toggleAttribute('data-ok', status === 'ready' || status === 'active')
  text(
    'tgContext',
    psi
      ? 'В режиме Psiphon эта функция не используется.'
      : changing
        ? on
          ? 'Чтобы включить прокси сейчас, переподключите WARP.'
          : 'Прокси отключится при следующем подключении.'
        : details[status] ||
          (on
            ? 'Поиск начнётся после подключения к WARP.'
            : 'Включите автоматический подбор MTProxy в режиме WARP.'),
  )
}
let helperStatus = 'available'
let helperNotice = ''
function drawHelper() {
  const state = helperStatus
  const installing = state === 'busy'
  const enabled = state === 'enabled'
  const pending = state === 'approval'
  const stale = state === 'outdated' || state === 'unavailable'
  const messages = {
    available: 'Подтвердите установку один раз, чтобы подключаться без ввода пароля после перезапуска Mac.',
    enabled: 'Запускается по запросу. При отключении VPN временные маршруты и DNS удаляются.',
    busy: 'Дождитесь подтверждения macOS…',
    unavailable: 'Разрешите фоновую работу ByeByeRKN в «Объектах входа» macOS. Если это не помогло, обновите помощник.',
    otherUser: 'Помощник зарегистрирован для другого пользователя Mac. Удалите его из той учётной записи.',
    outdated: 'Обновите помощник для этой сборки. Проверьте разрешение в «Объектах входа» macOS.',
    approval: 'Разрешите работу ByeByeRKN в фоновом режиме в разделе «Объекты входа» macOS.',
    missing: 'Файлы помощника недоступны. Переустановите приложение в папку «Программы».',
    move: 'Перетащите ByeByeRKN в папку «Программы» и откройте его оттуда.',
    legacy: 'Удалите предыдущую локальную установку, затем зарегистрируйте помощник заново.',
  }
  text('helperTitle', enabled && !helperNotice ? 'Помощник установлен' : 'Системный помощник')
  $('helperTitle').toggleAttribute('data-ok', enabled && !helperNotice)
  $('helperInstall').hidden = state !== 'available' && !stale
  $('helperApprove').hidden = !pending
  $('helperRemove').hidden = !enabled && !pending && !stale && state !== 'legacy'
  text('helperInstall', stale ? 'Обновить' : 'Установить')
  for (const id of ['helperInstall', 'helperRemove', 'helperApprove']) $(id).disabled = active || installing
  text('helperNote', active ? 'Чтобы изменить установку помощника, отключите VPN.' : helperNotice || messages[state])
  $('helperNote').toggleAttribute('data-error', !!helperNotice)
}
window.helperUpdate = (state, note, reveal = false) => {
  helperStatus = state
  helperNotice = note
  drawHelper()
  drawPower(lastEvent.State)
  if (reveal) {
    selectPanel('behavior')
    if (!$('preferences').open) $('preferences').showModal()
  }
}
for (const id of ['helperInstall', 'helperRemove', 'helperApprove']) $(id).onclick = () => send(id)

function showSettings() {
  drawHelper()
  for (const control of controls) {
    const value = prefs[control.dataset.key]
    if (control.type === 'checkbox') control.checked = control.hasAttribute('data-invert') ? !value : value
    else if (control.value !== String(value)) control.value = String(value)
  }
  text(
    'geoExplanation',
    {
      '': 'При подключении Cloudflare определит примерное положение по IP. Координаты не сохраняются. GPS не используется.',
      country:
        'Для начальной точки Cloudflare определит только страну. На карте используются условные центры стран.',
      off: 'Приложение не запрашивает исходную позицию. На карте видна только точка выхода.',
    }[prefs.Position],
  )
  text(
    'closeExplanation',
    prefs.QuitOnClose
      ? 'Красная кнопка и ⌘W остановят VPN и закроют приложение.'
      : 'При закрытии окна VPN продолжит работать в строке меню. Для полного выхода нажмите ⌘Q.',
  )
}
const milliseconds = (value) => (Number.isFinite(value) && value > 0 ? Math.round(value) : '—')
function showLatency(event, psi) {
  const up = event.State === 'connected'
  const warp = milliseconds(up ? event.RTT : 0)
  const route = milliseconds(up ? event.RouteRTT : 0)
  text('pingTitle', psi ? 'Общий пинг' : 'Пинг WARP')
  $('ping').innerHTML = (psi ? route : warp) + ' <small>' + tr('мс') + '</small>'
  text('transport', psi ? 'WARP → Psiphon' : 'AmneziaWG' + (up && event.Mask ? ' · ' + event.Mask : ''))
  $('latency').title = tr(psi
    ? 'Время до первого байта ответа Cloudflare через WARP и Psiphon без установки TCP и TLS. Обновляется каждые 5 секунд.'
    : 'Время TCP-соединения с Cloudflare через WARP. Обновляется каждые 5 секунд.')
}

function showNetwork(event, psi, code) {
  const connected = event.State === 'connected'
  const colo = event.WarpColo
  const place = colo && cities[colo] ? tr(cities[colo]) + ' · ' + colo : colo || '—'
  const ip = prefs.HideIP ? tr('Скрыт') : event.IP || '—'
  $('dc').hidden = !connected
  text('dcName', connected ? place : '')
  $('publicIP').hidden = !connected || prefs.HideIP || !event.IP
  text('publicIP', $('publicIP').hidden ? '' : ip)
  $('tag').title = tr(connected
    ? event.ExitPoint && prefs.Position === '' && event.Country === code
      ? 'Примерная позиция по IP'
      : 'Условная точка страны выхода'
    : 'Вернуть страну в центр карты')
  if (!connected && $('details').open) $('details').close()
  if (!connected) {
    delete $('detailList').dataset.key
    $('detailList').replaceChildren()
    return
  }
  const rows = [
    ['Режим', psi ? 'Psiphon через WARP' : 'WARP'],
    ['Дата-центр WARP', place],
    ...(psi ? [['Общий пинг', milliseconds(event.RouteRTT) + ' мс']] : []),
    ['Пинг WARP', milliseconds(event.RTT) + ' мс'],
    ...(psi ? [['Пинг Psiphon', milliseconds(event.PsiphonRTT) + ' мс']] : []),
    ['Публичный IP', ip],
    ...(!psi ? [['Telegram', proxyState[event.TelegramStatus] || 'Прокси выключен']] : []),
    ['Страна IP', event.Country ? countryName(event.Country) : '—'],
    ...(psi ? [['Регион Psiphon', countryName(code)]] : []),
    ['Сервер WARP', prefs.HideIP ? tr('Скрыт') : event.Endpoint || '—'],
    ['Профиль', 'AmneziaWG · ' + event.Mask],
    [
      'DNS',
      psi ? 'Psiphon' : { GOOGLE: 'Google', ADGUARD: 'AdGuard', QUAD9: 'Quad9' }[event.DNS] || 'Cloudflare',
    ],
    [
      'Исходная точка',
      prefs.Position === 'off'
        ? 'Отключена'
        : event.OriginCountry
          ? countryName(event.OriginCountry) +
            (event.OriginPoint && prefs.Position === '' ? ' · по IP' : ' · по стране')
          : 'Не определена',
    ],
  ]
  const key = JSON.stringify(rows)
  if ($('detailList').dataset.key === key) return
  $('detailList').dataset.key = key
  $('detailList').replaceChildren(
    ...rows.map(([name, value]) => {
      const row = document.createElement('div'),
        label = document.createElement('dt'),
        data = document.createElement('dd')
      label.textContent = tr(name)
      data.textContent = tr(value)
      data.dir = 'auto'
      row.append(label, data)
      return row
    }),
  )
}

let options = { Provider: 'psiphon', Region: 'DE' },
  prefs = { ...defaults },
  active = false,
  previous = '',
  lastSeconds = -1
const reduce = matchMedia('(prefers-reduced-motion: reduce)')
const samples = { down: [], up: [] }
let lastEvent = { State: 'idle' }
function send(Action, overrides = {}) {
  const msg = { ...options, Settings: prefs, ...overrides, Action }
  window.webkit?.messageHandlers?.client?.postMessage(JSON.stringify(msg))
}
function format(n, rate = false) {
  if (rate && prefs.Megabits)
    return (
      ((Math.max(0, Number(n) || 0) * 8) / 1e6).toLocaleString(localeTag, {
        maximumFractionDigits: n >= 12500000 ? 0 : 1,
      }) + ' <small>' + tr('Мбит/с') + '</small>'
    )
  let i = rate ? 1 : 0
  n = Math.max(0, Number(n) || 0) / 1024 ** i
  while (n >= 1024 && i < 4) {
    i++
    n /= 1024
  }
  const units = ['Б', 'КБ', 'МБ', 'ГБ', 'ТБ']
  const unit = tr(units[i]) + (rate ? tr('/с') : '')
  const value = n.toLocaleString(localeTag, { maximumFractionDigits: n >= 100 ? 0 : 1 })
  if (rate) return value + ' <small>' + unit + '</small>'
  // Keep the number with its Latin unit after an RTL label.
  const quantity = value + ' ' + unit
  return language === 'fa' ? '\u2066' + quantity + '\u2069' : quantity
}
function duration(n = 0) {
  return [Math.floor(n / 3600), Math.floor(n / 60) % 60, n % 60]
    .map((v) => String(v).padStart(2, '0'))
    .join(':')
}
function chart(id, data) {
  const canvas = $(id),
    ctx = canvas.getContext('2d')
  const width = canvas.clientWidth,
    height = canvas.clientHeight
  canvas.width = width * 2
  canvas.height = height * 2
  ctx.scale(2, 2)
  const color = getComputedStyle(canvas).getPropertyValue('--ink').trim()
  const peak = Math.max(1024, ...data)
  const points = Array(30 - data.length)
    .fill(0)
    .concat(data)
  ctx.beginPath()
  points.forEach((value, i) => ctx.lineTo((i * width) / 29, height - 6 - ((height - 9) * value) / peak))
  ctx.lineJoin = 'round'
  ctx.lineWidth = 1.6
  ctx.strokeStyle = color + (data.length ? 'ed' : '45')
  ctx.stroke()
  ctx.lineTo(width, height)
  ctx.lineTo(0, height)
  ctx.closePath()
  const g = ctx.createLinearGradient(0, 0, 0, height)
  g.addColorStop(0, color + '65')
  g.addColorStop(1, color + '00')
  ctx.fillStyle = g
  ctx.fill()
}
function log(message) {
  if (previous === message) return
  previous = message
  if (!$('log').children.length) $('log').textContent = ''
  const entry = document.createElement('div'),
    time = document.createElement('time')
  entry.dataset.timestamp = Date.now()
  entry.dataset.message = message
  time.textContent = new Date(Number(entry.dataset.timestamp)).toLocaleTimeString(localeTag)
  entry.append(time, document.createTextNode(tr(message)))
  $('log').prepend(entry)
  if ($('log').children.length > 80) $('log').lastChild.remove()
}

function drawPower(state) {
  const busy = helperStatus === 'busy'
  $('power').disabled = busy || state === 'stopping'
  const titles = { connected: 'Отключить', working: 'Отменить', stopping: 'Отключение…' }
  text('action', busy ? 'Настройка…' : titles[state] || 'Подключить')
}

function update(event, choices, settings) {
  options = choices
  prefs = { ...defaults, ...settings }
  applyLanguage(prefs.Language)
  if (prefs.CheckInterval === 30) prefs.CheckInterval = 0
  if (prefs.DNS === 'CLOUDFLARE') prefs.DNS = ''
  lastEvent = event
  const { State: s, Text: t } = event,
    psi = options.Provider === 'psiphon',
    up = s === 'connected'
  if (s === 'idle' && active) log('Отключено')
  active = up || s === 'working' || s === 'stopping'
  const moving = prefs.Motion && !reduce.matches
  document.body.toggleAttribute('data-still', !moving)
  document.body.dataset.provider = options.Provider
  document.body.dataset.state = s
  showSettings()
  showSessionControls(event)
  for (const mode of ['warp', 'psiphon']) {
    $(mode).setAttribute('aria-pressed', mode === options.Provider)
    $(mode).disabled = active
  }
  drawPower(s)
  text(
    'state',
    {
      idle: 'Не подключено',
      working: language === 'ru' ? 'Подключение' : 'Подключаюсь',
      error: 'Ошибка',
      stopping: 'Отключение',
      connected: 'Подключено',
    }[s] || 'Не подключено',
  )
  text('protection', up ? 'Ваше подключение защищено' : 'Ваше подключение не защищено')
  const provider = psi ? 'Psiphon через WARP' : 'Cloudflare WARP'
  text('status', up || s === 'idle' ? provider : t || '')
  $('lastHop').hidden = !psi
  $('hop').title = event.UpstreamCountry
    ? tr('Выход WARP') + ' · ' + countryName(event.UpstreamCountry)
    : 'Cloudflare WARP'
  $('duration').textContent = duration(event.Seconds)
  const code = up ? event.Region || event.Country || 'AUTO' : psi ? options.Region : 'AUTO'
  $('countryLabel').textContent = tr(up ? 'Страна подключения' : 'Страна выхода')
  $('place').textContent = countryName(code)
  $('country').disabled = active || !psi
  $('country').title = psi ? '' : tr('Страну выхода выбирает Cloudflare')
  if ($('locations').open && active) $('locations').close()
  for (const choice of $('countries').children)
    choice.setAttribute('aria-pressed', choice.dataset.code === options.Region)
  if ($('tag').dataset.code !== code) {
    $('tag').dataset.code = code
    $('flag').innerHTML = $('tagFlag').innerHTML = flag(code)
    $('tagLabel').textContent = code === 'AUTO' ? tr('Автовыбор') : countryName(code)
  }
  const source = prefs.Position === 'off' ? '' : event.OriginCountry || ''
  const precise = prefs.Position === ''
  if ($('originFlag').dataset.country !== source) {
    $('originFlag').dataset.country = source
    $('originFlag').innerHTML = source ? flag(source) : ''
    text('originText', source ? 'Вы · ' + countryName(source) : '')
  }
  showNetwork(event, psi, code)
  globe.update(code, s, moving, {
    origin: source,
    from: precise ? event.OriginPoint : null,
    to: precise && up && code === event.Country ? event.ExitPoint : null,
    orbits: !prefs.HideOrbits,
  })
  showLatency(event, psi)
  $('rx').textContent = tr('Получено') + ' ' + format(event.Rx)
  $('tx').textContent = tr('Отправлено') + ' ' + format(event.Tx)
  $('rateDown').innerHTML = format(event.RateDown, true)
  $('rateUp').innerHTML = format(event.RateUp, true)
  if (!up || event.Seconds < lastSeconds) {
    samples.down = []
    samples.up = []
    lastSeconds = -1
  }
  if (up && event.Seconds !== lastSeconds) {
    samples.down.push(event.RateDown || 0)
    samples.up.push(event.RateUp || 0)
    if (samples.down.length > 30) {
      samples.down.shift()
      samples.up.shift()
    }
    lastSeconds = event.Seconds
  }
  chart('downChart', samples.down)
  chart('upChart', samples.up)
  if (up) log('Подключено · WARP ' + (event.WarpColo || '') + ' · ' + event.Mask + ' · ' + code)
  else if (t) log(t)
}
for (const code of regions) {
  const item = document.createElement('button')
  item.dataset.code = code
  item.innerHTML = flag(code) + '<span></span>' + icon('check')
  item.querySelector('span:last-of-type').textContent = countryName(code)
  if (code === 'AUTO') {
    const hint = document.createElement('small')
    hint.textContent = tr('По пингу и скорости')
    item.insertBefore(hint, item.lastElementChild)
  }
  item.onclick = () => {
    $('locations').close()
    send('select', { Region: code })
  }
  $('countries').append(item)
}
for (const mode of ['warp', 'psiphon']) $(mode).onclick = () => send('select', { Provider: mode })
$('power').onclick = () => send(active ? 'stop' : 'connect')
$('country').onclick = () => {
  $('locations').showModal()
  $('countries').querySelector('[aria-pressed=true]')?.focus()
}
$('showLog').onclick = () => $('journal').showModal()
$('showPrefs').onclick = () => {
  $('preferences').showModal()
  if (!$('behavior').hidden) send('helperStatus')
}
for (const dialog of document.querySelectorAll('dialog')) {
  dialog.querySelector('.close').onclick = () => dialog.close()
  dialog.addEventListener('click', (e) => {
    if (e.target !== dialog) return
    const rect = dialog.getBoundingClientRect()
    if (e.clientX < rect.left || e.clientX > rect.right || e.clientY < rect.top || e.clientY > rect.bottom)
      dialog.close()
  })
}
$('dc').onclick = () => $('details').showModal()
function selectPanel(panel) {
  for (const button of document.querySelectorAll('[data-panel]')) {
    const selected = button.dataset.panel === panel
    $(button.dataset.panel).hidden = !selected
    button.setAttribute('aria-pressed', selected)
  }
}
for (const tab of document.querySelectorAll('[data-panel]'))
  tab.onclick = () => {
    selectPanel(tab.dataset.panel)
    if (tab.dataset.panel === 'behavior') send('helperStatus')
  }
for (const control of controls)
  control.onchange = () => {
    let value = control.value
    if (control.type === 'checkbox')
      value = control.hasAttribute('data-invert') ? !control.checked : control.checked
    else if (control.hasAttribute('data-number')) value = Number(value)
    else if (control.hasAttribute('data-bool')) value = value === 'true'
    send('settings', { Settings: { ...prefs, [control.dataset.key]: value } })
  }
$('resetServer').onclick = () => send('resetServer')
$('tgReconnect').onclick = $('resetReconnect').onclick = () => {
  $('preferences').close()
  send('reconnect')
}
$('resetPrefs').onclick = () => send('settings', { Settings: { ...defaults, Language: prefs.Language } })
let copyTimeout
window.logCopied = (ok) => {
  clearTimeout(copyTimeout)
  text('copyLog', ok ? 'Скопировано' : 'Не удалось скопировать')
  copyTimeout = setTimeout(() => text('copyLog', 'Скопировать журнал'), 2000)
}
$('copyLog').onclick = () => {
  const lines = [...$('log').children].map((row) => row.firstChild.textContent + '  ' + row.lastChild.textContent)
  const mode = options.Provider === 'psiphon' ? 'Psiphon' : 'WARP'
  send('copyLog', { Log: ['ByeByeRKN 0.8.1 · macOS · ' + mode, ...lines.reverse()].join('\n') })
}
$('clearLog').onclick = () => {
  previous = ''
  $('log').dataset.empty = 'Журнал очищен'
  $('log').textContent = tr('Журнал очищен')
}
reduce.addEventListener('change', () => update(lastEvent, options, prefs))
let shown = true
window.setVisible = (value) => {
  shown = value
  globe.visible(value && !document.hidden)
}
document.addEventListener('visibilitychange', () => globe.visible(shown && !document.hidden))
window.update = update
update(lastEvent, options, prefs)
send('ready')
