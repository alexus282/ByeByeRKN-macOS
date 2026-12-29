// Orthographic projection. The atlas stores land, outlines and city glow in
// separate channels. It is built once, then sampled from a rotated sphere.
function makeGlobe(data) {
  const el = (id) => document.getElementById(id)
  const globe = el('earth'),
    sky = el('sky'),
    flight = el('flight'),
    map = el('map')
  const tag = el('tag'),
    origin = map.querySelector('.origin')
  const rad = Math.PI / 180,
    tau = 2 * Math.PI
  const clamp = (v, lo, hi) => Math.max(lo, Math.min(v, hi))
  const ease = (v) => v * v * (3 - 2 * v)
  const random = (seed) => () => {
    seed = (Math.imul(seed, 1664525) + 1013904223) >>> 0
    return seed / 4294967296
  }
  const W = 3600,
    H = 1800
  function atlas() {
    const c = document.createElement('canvas')
    c.width = W
    c.height = H
    const ctx = c.getContext('2d', { willReadFrequently: true })
    ctx.fillStyle = '#000'
    ctx.fillRect(0, 0, W, H)
    const outlines = new Path2D()
    for (const [hole, x, y, ...p] of data.rings) {
      const path = new Path2D()
      path.moveTo(x / 2, y / 2)
      for (let i = 0; i < p.length; i += 2) path.lineTo(p[i] / 2, p[i + 1] / 2)
      path.closePath()
      ctx.fillStyle = hole ? '#000' : '#f00'
      ctx.fill(path)
      outlines.addPath(path)
    }
    ctx.globalCompositeOperation = 'lighter'
    for (const [width, intensity] of [
      [6, 0.065],
      [2.5, 0.18],
      [1.15, 0.59],
    ]) {
      ctx.lineWidth = width
      ctx.strokeStyle = 'rgba(0,255,0,' + intensity + ')'
      ctx.stroke(outlines)
    }
    const rng = random(827)
    const light = document.createElement('canvas')
    light.width = light.height = 40
    const glow = light.getContext('2d'),
      g = glow.createRadialGradient(20, 20, 0, 20, 20, 20)
    g.addColorStop(0, '#0000ff')
    g.addColorStop(0.14, '#0000ff90')
    g.addColorStop(0.4, '#0000ff33')
    g.addColorStop(1, '#0000ff00')
    glow.fillStyle = g
    glow.fillRect(0, 0, 40, 40)
    const places = data.cities
    for (let i = 0; i < places.length; i += 3) {
      const x = places[i] / 2,
        y = places[i + 1] / 2,
        v = places[i + 2],
        size = 7 + 1.6 * v
      ctx.globalAlpha = 0.12 + 0.05 * v
      ctx.drawImage(light, x - size / 2, y - size / 2, size, size)
      ctx.fillStyle = '#00f'
      ctx.globalAlpha = 0.48 + 0.05 * v
      for (let k = 0; k < v * 2 + 2; k++) {
        const r = (0.4 + v * 0.63) * rng() ** 1.8,
          a = rng() * tau
        ctx.fillRect(x + r * Math.cos(a), y + r * Math.sin(a), 1.2, 1.2)
      }
    }
    return ctx.getImageData(0, 0, W, H).data
  }
  const pixels = atlas()
  let w,
    h,
    cx,
    cy,
    radius,
    base,
    dpr,
    overlay,
    drag,
    travel,
    started = 0,
    frame = 0,
    lastPaint = -100
  let motion = true,
    visible = true,
    state = 'idle',
    code = '',
    goal,
    pose = { lon: 1, lat: 33, zoom: 1 }
  let source,
    start,
    orbits = true
  function target() {
    // Normalize the sum of the two unit vectors to frame the route, including
    // routes crossing the date line. Do not pan to an invented source.
    if (start && goal) {
      const vector = ([lon, lat]) => [
        Math.cos(lon * rad) * Math.cos(lat * rad),
        Math.sin(lon * rad) * Math.cos(lat * rad),
        Math.sin(lat * rad),
      ]
      const a = vector(start),
        b = vector(goal)
      const [x, y, z] = a.map((v, i) => v + b[i])
      const length = Math.hypot(x, y, z)
      if (length > 0.0001)
        return {
          lon: Math.atan2(y, x) / rad,
          lat: clamp(Math.atan2(z, Math.hypot(x, y)) / rad - Math.min(5, length * 3), -89, 89),
          zoom: 1,
        }
    }
    const [lon, lat] = goal || source || [17, 43]
    return { lon, lat: clamp(lat - 5, -80, 80), zoom: 1 }
  }
  function project(lon, lat) {
    const u = (lon - pose.lon) * rad,
      v = lat * rad,
      b = pose.lat * rad
    const x = Math.cos(v) * Math.sin(u),
      z = Math.cos(v) * Math.cos(u)
    return [
      cx + radius * x,
      cy - radius * (Math.sin(v) * Math.cos(b) - z * Math.sin(b)),
      z * Math.cos(b) + Math.sin(v) * Math.sin(b),
    ]
  }
  function gradient(ctx, x, y, r, colors) {
    const g = ctx.createRadialGradient(x, y, 0, x, y, r)
    for (const [p, c] of colors) g.addColorStop(p, c)
    ctx.fillStyle = g
    ctx.fillRect(x - r, y - r, 2 * r, 2 * r)
  }
  function canvasSize(canvas) {
    canvas.width = Math.round(w * dpr)
    canvas.height = Math.round(h * dpr)
    const ctx = canvas.getContext('2d')
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0)
    return ctx
  }
  function drawSky() {
    const s = canvasSize(sky),
      rng = random(127)
    s.fillStyle = '#0b0c0e'
    s.fillRect(0, 0, w, h)
    gradient(s, cx, cy, base * 1.65, [
      [0, '#075465'],
      [0.56, '#072830'],
      [0.8, '#091b21a0'],
      [1, '#10101200'],
    ])
    for (let i = 0; i < 760; i++) {
      const x = rng() * w,
        y = rng() * h,
        a = 0.07 + rng() ** 4 * 0.66,
        sz = 0.35 + rng() ** 4 * 1.1
      s.fillStyle = 'rgba(167,228,240,' + a + ')'
      s.fillRect(x, y, sz, sz)
      if (sz > 1.3 && a > 0.42)
        gradient(s, x, y, 4, [
          [0, '#7eeaff87'],
          [1, '#00d5fe00'],
        ])
    }
  }
  // The expensive layer only changes when rotating or zooming. Rerender
  // at Retina resolution on release, using a lower resolution during motion.
  function drawPlanet(fast = false) {
    radius = base * pose.zoom
    const size = 2 * radius * 1.23
    const n = Math.round(Math.min(fast ? 460 : 1360, size * (fast ? 0.86 : dpr * 1.15)))
    globe.width = globe.height = n
    Object.assign(globe.style, {
      width: size + 'px',
      height: size + 'px',
      left: cx - size / 2 + 'px',
      top: cy - size / 2 + 'px',
    })
    const ctx = globe.getContext('2d')
    const im = ctx.createImageData(n, n),
      out = im.data
    const scale = 2.46 / n,
      cos = Math.cos(pose.lat * rad),
      sin = Math.sin(pose.lat * rad),
      offset = W / 2 + pose.lon * 10
    for (let j = 0; j < n; j++) {
      const y = (n / 2 - j - 0.5) * scale,
        yy = y * y
      for (let i = 0; i < n; i++) {
        const x = (i + 0.5 - n / 2) * scale,
          rr = yy + x * x,
          k = (j * n + i) * 4
        if (rr > 1.51) continue
        const light = Math.max(0, 0.52 - 0.3 * x + 0.43 * y)
        if (rr > 1) {
          const dist = Math.sqrt(rr) - 1,
            glow = (0.34 + 0.66 * light) * (0.65 * Math.exp(-dist * 36) + 0.35 * Math.exp(-dist * 15))
          out[k] = 140 * Math.exp(-dist * 160)
          out[k + 1] = 194 + 50 * Math.exp(-dist * 110)
          out[k + 2] = 244
          out[k + 3] = 255 * glow
          continue
        }
        const z = Math.sqrt(1 - rr),
          lat = Math.asin(y * cos + z * sin),
          lon = Math.atan2(x, z * cos - y * sin)
        const u = ((((lon * W) / tau + offset) % W) + W) % W,
          v = (0.5 - lat / Math.PI) * H
        const iu = u | 0,
          iv = v | 0,
          p = 4 * (iv * W + iu)
        const land = pixels[p] / 255,
          outline = pixels[p + 1] / 255,
          lit = pixels[p + 2] / 255
        const dotX = (u % 7) - 3.5,
          dotY = (v % 7) - 3.5
        const grain = land * Math.max(0, 1 - (dotX * dotX + dotY * dotY) / 6)
        const grid = Math.max(
          0,
          1 - Math.min(Math.abs(((u + 75) % 150) - 75), Math.abs(((v + 75) % 150) - 75)) / 1.55,
        )
        const rim = (1 - z) ** 3,
          edge = (1 - z) ** 13
        const sun = 0.36 + 0.64 * light
        const a = land * sun,
          lines = outline * (0.38 + 0.62 * z),
          stars = lit * (0.24 + 0.76 * z),
          shine = rim * (0.42 + 0.58 * light)
        const noise = (((iu * 71113) ^ (iv * 69457)) & 31) / 31
        out[k] =
          5 + 3 * sun + 5 * a + 11 * grain + 6 * lines + 145 * stars ** 2 + 11 * shine + 117 * edge + 3 * grid
        out[k + 1] =
          11 +
          24 * sun +
          62 * a +
          43 * grain +
          70 * lines +
          157 * stars +
          113 * shine +
          109 * edge +
          10 * grid
        out[k + 2] =
          16 +
          32 * sun +
          78 * a +
          54 * grain +
          82 * lines +
          151 * stars +
          148 * shine +
          109 * edge +
          14 * grid +
          noise * 4
        out[k + 3] = 255
      }
    }
    ctx.putImageData(im, 0, 0)
    const r = n / 2.46
    ctx.lineWidth = (1.15 * n) / size
    ctx.beginPath()
    ctx.arc(n / 2, n / 2, r, 0, tau)
    const rim = ctx.createLinearGradient(0, 0, 0.7 * n, n)
    rim.addColorStop(0, '#aff8ff')
    rim.addColorStop(0.45, '#00d5fe')
    rim.addColorStop(1, '#009fc073')
    ctx.strokeStyle = rim
    ctx.stroke()
  }
  function paint(t) {
    const ctx = overlay
    ctx.clearRect(0, 0, w, h)
    const running = state === 'working',
      up = state === 'connected',
      fade = state === 'stopping'
    const color = up ? '#bffaff' : running ? '#6deaff' : '#00d5fe'
    const elapsed = t - started
    const pulse = motion ? (((elapsed / 1750) % 1) + 1) % 1 : 0.42
    // A pair of orbital tracks is hidden where it passes behind the sphere.
    for (let i = 0; orbits && i < 2; i++) {
      ctx.save()
      ctx.translate(cx, cy)
      ctx.rotate(i ? -0.43 : 0.27)
      const rx = radius * (i ? 1.52 : 1.35),
        ry = radius * (i ? 0.46 : 0.59)
      const crossing = Math.acos(Math.sqrt((radius * radius - ry * ry) / (rx * rx - ry * ry)))
      const arc = (angle) => [rx * Math.cos(angle), ry * Math.sin(angle)]
      ctx.beginPath()
      ctx.ellipse(0, 0, rx, ry, 0, Math.PI - crossing, tau + crossing)
      ctx.strokeStyle = i ? '#00d5fe52' : '#50dcfa32'
      ctx.lineWidth = 0.85
      ctx.stroke()
      const phase = motion ? t / 34000 : 0
      for (const a of [3.42 + i * 0.46 + phase, 5.97 + i * 0.38 + phase, 2.77 - i * 0.24 + phase]) {
        const [x, y] = arc(a)
        if (x * x + y * y < radius * radius) continue
        gradient(ctx, x, y, 7, [
          [0, '#33dfffb0'],
          [1, '#00d5fe00'],
        ])
        ctx.fillStyle = '#c3f5ff'
        ctx.beginPath()
        ctx.arc(x, y, 1.45, 0, tau)
        ctx.fill()
      }
      ctx.restore()
    }
    // Until the exit is known, show activity around the globe without
    // attributing an arbitrary country to an automatic connection.
    if (!goal) {
      tag.hidden = origin.hidden = true
      if (running) {
        const a = motion ? elapsed / 550 : 0
        ctx.save()
        ctx.lineWidth = 2
        ctx.strokeStyle = color
        ctx.shadowBlur = 8 * dpr
        ctx.shadowColor = color
        ctx.beginPath()
        ctx.arc(cx, cy, radius + 4, a, a + 1.15)
        ctx.stroke()
        ctx.restore()
      }
      return
    }
    const [dx, dy, z] = project(...goal)
    const onScreen = z > 0.08 && dx > 16 && dx < w - 16 && dy > 46 && dy < h - 16
    tag.hidden = !onScreen
    if (!onScreen) {
      origin.hidden = true
      return
    }
    const [sx, sy, sz] = start ? project(...start) : [0, 0, -1]
    const pathVisible = sz > 0.04 && sx > 10 && sx < w - 10 && sy > 52 && sy < h - 20
    const dist = Math.hypot(dx - sx, dy - sy)
    const horizontal = dx >= sx ? 1 : -1
    const narrow = pathVisible && Math.abs(dx - sx) < 115
    const tagWidth = tag.offsetWidth / 2 + 8
    const labelX = dx + (pathVisible ? horizontal * (tagWidth - 10) : 0)
    tag.style.left = clamp(labelX, tagWidth, w - tagWidth) + 'px'
    const above = dy > 75 + tag.offsetHeight
    tag.style.top = (above ? dy - 20 : dy + 21 + tag.offsetHeight) + 'px'
    ctx.save()
    ctx.globalAlpha = clamp(z * 4, 0, 1) * (fade ? 0.45 : 1)
    origin.hidden = !pathVisible
    if (pathVisible) {
      const originWidth = origin.offsetWidth / 2 + 8
      origin.style.left = clamp(sx - (narrow ? horizontal * 36 : 0), originWidth, w - originWidth) + 'px'
      const below = sy < h - 90 && !(Math.abs(sy - dy) < 88 && !above && narrow)
      origin.style.top = (below ? sy + 19 : sy - 18 - origin.offsetHeight) + 'px'
      ctx.save()
      ctx.globalAlpha *= clamp(sz * 5, 0, 1)
      const lift = clamp(dist * 0.33, 26, 85)
      const bend = Math.abs(dx - sx) < 56 ? -horizontal * lift * 1.25 : 0
      const a = [sx + (dx - sx) * 0.28 + bend, sy - lift]
      const b = [sx + (dx - sx) * 0.7 + bend, dy - lift * 0.64]
      function point(f) {
        const inv = 1 - f,
          c = 3 * inv * inv * f,
          d = 3 * inv * f * f
        return [
          inv ** 3 * sx + c * a[0] + d * b[0] + f ** 3 * dx,
          inv ** 3 * sy + c * a[1] + d * b[1] + f ** 3 * dy,
        ]
      }
      ctx.lineCap = 'round'
      ctx.beginPath()
      const progress = motion && up ? ease(clamp(elapsed / 780, 0, 1)) : 1
      ctx.moveTo(sx, sy)
      for (let i = 1; i <= 54; i++) ctx.lineTo(...point((i / 54) * progress))
      ctx.strokeStyle = up ? '#e7fdff' : '#8becffd5'
      ctx.lineWidth = up ? 1.8 : 1.25
      if (!up) ctx.setLineDash([3.5, 5])
      ctx.shadowColor = '#00d5fe'
      ctx.shadowBlur = 7 * dpr
      ctx.stroke()
      ctx.shadowBlur = 0
      ctx.setLineDash([])
      if ((running || up) && motion) {
        const time = elapsed / (running ? 1280 : 2600)
        for (let i = 0; i < (up ? 2 : 1); i++) {
          const head = ((Math.max(time, 0) + i * 0.5) % 1) * progress
          for (let n = 0; n < 28; n++) {
            const f = head - 0.005 * n
            if (f <= 0 || f > 1) continue
            ctx.strokeStyle =
              color +
              Math.round(245 * (1 - n / 28))
                .toString(16)
                .padStart(2, '0')
            ctx.lineWidth = 2.6 - n * 0.047
            ctx.beginPath()
            ctx.moveTo(...point(f))
            ctx.lineTo(...point(f - 0.006))
            ctx.stroke()
          }
          const [px, py] = point(head)
          gradient(ctx, px, py, 14, [
            [0, 'white'],
            [0.12, color],
            [0.4, color + '72'],
            [1, color + '00'],
          ])
        }
      }
      gradient(ctx, sx, sy, 22, [
        [0, '#e1fbff99'],
        [1, '#00d5fe00'],
      ])
      ctx.beginPath()
      ctx.arc(sx, sy, 7, 0, tau)
      ctx.fillStyle = '#122531'
      ctx.fill()
      ctx.strokeStyle = '#e2faff'
      ctx.lineWidth = 1.6
      ctx.stroke()
      ctx.beginPath()
      ctx.arc(sx, sy, 3, 0, tau)
      ctx.fillStyle = '#f1feff'
      ctx.fill()
      ctx.restore()
    }
    gradient(ctx, dx, dy, up ? 44 : 33, [
      [0, color + 'c0'],
      [0.38, color + '45'],
      [1, color + '00'],
    ])
    ctx.lineWidth = 1.3
    ctx.beginPath()
    ctx.arc(dx, dy, 10 + pulse * 19, 0, tau)
    ctx.strokeStyle =
      color +
      Math.round(208 * (1 - pulse))
        .toString(16)
        .padStart(2, '0')
    ctx.stroke()
    ctx.beginPath()
    ctx.arc(dx, dy, 10, 0, tau)
    ctx.fillStyle = up ? '#00badf' : '#007990'
    ctx.fill()
    ctx.strokeStyle = color
    ctx.stroke()
    ctx.beginPath()
    ctx.arc(dx, dy, 4.6, 0, tau)
    ctx.fillStyle = 'white'
    ctx.fill()
    ctx.restore()
  }
  function redraw(fast = false) {
    drawPlanet(fast)
    paint(motion ? performance.now() : started)
  }
  function loop(t) {
    frame = 0
    if (!visible || !motion) return
    const orbiting = !!travel
    if (travel) {
      const p = clamp((t - travel.start) / travel.ms, 0, 1)
      for (const k of ['lon', 'lat', 'zoom'])
        pose[k] = travel.from[k] + (travel.to[k] - travel.from[k]) * ease(p)
      drawPlanet(p < 1)
      if (p >= 1) travel = null
    }
    if (orbiting || t - lastPaint >= 32) {
      paint(t)
      lastPaint = t
    }
    frame = requestAnimationFrame(loop)
  }
  function run() {
    if (frame) {
      cancelAnimationFrame(frame)
      frame = 0
    }
    if (visible && motion) frame = requestAnimationFrame(loop)
    else if (travel) {
      pose = travel.to
      travel = null
      redraw()
    } else paint(started)
  }
  function move(to, ms = 950) {
    to.lon = pose.lon + ((((to.lon - pose.lon) % 360) + 540) % 360) - 180
    if (motion && visible) {
      travel = { from: { ...pose }, to, start: performance.now(), ms }
      run()
    } else {
      pose = to
      travel = null
      redraw()
    }
    el('zoomOut').disabled = to.zoom <= 0.75
    el('zoomIn').disabled = to.zoom >= 2.1
  }
  function zoom(step) {
    const to = { ...(travel?.to || pose) }
    to.zoom = clamp(to.zoom + step, 0.75, 2.1)
    move(to, 300)
  }
  el('focusMap').onclick = tag.onclick = () => move(target())
  el('zoomOut').onclick = () => zoom(-0.25)
  el('zoomIn').onclick = () => zoom(0.25)
  map.addEventListener('pointerdown', (event) => {
    if (event.target.closest('button') || event.button !== 0) return
    travel = null
    drag = { x: event.clientX, y: event.clientY, ...pose }
    map.setPointerCapture(event.pointerId)
  })
  let queued = 0
  map.addEventListener('pointermove', (event) => {
    if (!drag) return
    pose.lon = drag.lon - ((event.clientX - drag.x) * 65) / radius
    pose.lat = clamp(drag.lat + ((event.clientY - drag.y) * 65) / radius, -85, 85)
    if (!queued)
      queued = requestAnimationFrame(() => {
        queued = 0
        if (drag) redraw(true)
      })
  })
  map.addEventListener('lostpointercapture', () => {
    drag = null
    redraw()
  })
  function resize() {
    w = map.clientWidth
    h = map.clientHeight
    cx = w * 0.506
    cy = h * 0.546
    base = Math.min(w * 0.338, h * 0.412)
    dpr = Math.min(2, window.devicePixelRatio || 1)
    drawSky()
    overlay = canvasSize(flight)
    redraw()
  }
  new ResizeObserver(resize).observe(map)
  resize()
  return {
    update(next, mode, animate, route) {
      orbits = route.orbits
      const position = route.from || data.centers[route.origin]
      const destination = route.to || data.centers[next]
      const key = JSON.stringify([next, route.origin, position, destination])
      const changed = key !== code
      if (motion !== animate) {
        motion = animate
        run()
      }
      if (state !== mode) {
        state = mode
        started = performance.now()
        // A user may have rotated away from the destination before connecting.
        if (!changed && goal && (mode === 'working' || mode === 'connected') && !travel && !drag) {
          const [x, y, z] = project(...goal)
          if (z < 0.2 || x < 25 || x > w - 25 || y < 72 || y > h - 25) move(target())
        }
      }
      if (changed) {
        const initial = !code
        code = key
        source = position
        goal = destination
        start = source && goal && route.origin !== next ? source : null
        map.dataset.route = start ? 'arc' : goal ? 'point' : 'unknown'
        if (initial) {
          pose = target()
          redraw()
          run()
        } else move(target(), 1100)
      }
      if (visible) paint(motion ? performance.now() : started)
    },
    visible(value) {
      visible = value
      run()
    },
  }
}
