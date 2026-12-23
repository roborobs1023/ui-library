/*
 * Chart.js renderer for blocks.Chart.
 *
 * The server renders a canvas with JSON in data-ui-chartjs and the hidden data
 * table. This module reads the JSON, builds the Chart.js config, resolves theme
 * colors from the page tokens and refreshes the charts when the theme changes.
 */
const CHART_CANVAS_SELECTOR = "canvas[data-ui-chartjs]"
const TONE_VARS = ["--primary", "--warning", "--success", "--info"]
const chartInstances = new Map()
const numberFormatter = new Intl.NumberFormat(undefined, { maximumFractionDigits: 2 })
const compactFormatter = new Intl.NumberFormat(undefined, {
  notation: "compact",
  maximumFractionDigits: 1,
})

const colorCanvas = document.createElement("canvas")
colorCanvas.width = 1
colorCanvas.height = 1
const colorContext = colorCanvas.getContext("2d", { willReadFrequently: true })

function rgba(color) {
  colorContext.clearRect(0, 0, 1, 1)
  colorContext.fillStyle = "#000000"
  colorContext.fillStyle = color
  colorContext.fillRect(0, 0, 1, 1)
  const [r, g, b, a] = colorContext.getImageData(0, 0, 1, 1).data
  return `rgba(${r}, ${g}, ${b}, ${a / 255})`
}

function parseColorChannels(color) {
  const match = color.match(/^rgba?\(([^)]+)\)$/)
  if (!match) return null
  const channels = match[1]
    .split(",")
    .slice(0, 3)
    .map((part) => Number.parseFloat(part.trim()))
  if (channels.length < 3 || channels.some((value) => Number.isNaN(value))) return null
  return channels
}

function withAlpha(color, alpha) {
  const channels = parseColorChannels(color)
  if (!channels) return color
  const [r, g, b] = channels
  return `rgba(${r}, ${g}, ${b}, ${alpha})`
}

function createColorReader(figure) {
  const probe = document.createElement("span")
  probe.style.cssText = "position:absolute;visibility:hidden;pointer-events:none"
  figure.appendChild(probe)
  const read = (value) => {
    probe.style.color = ""
    probe.style.color = value
    return rgba(getComputedStyle(probe).color)
  }
  const remove = () => probe.remove()
  return { read, remove }
}

function readTheme(figure, read) {
  return {
    tones: TONE_VARS.map(read),
    text: read("var(--ui-block-text, var(--text-primary))"),
    muted: read("var(--ui-block-text-muted, var(--text-muted))"),
    grid: read("var(--ui-block-border)"),
    surface: read("var(--ui-block-surface-raised, var(--surface-elevated))"),
    font: getComputedStyle(figure).fontFamily,
  }
}

function patternInk(color) {
  const channels = parseColorChannels(color)
  if (!channels) return "rgba(255, 255, 255, 0.5)"
  const [r, g, b] = channels
  const luminance = (0.2126 * r + 0.7152 * g + 0.0722 * b) / 255
  return luminance > 0.6 ? "rgba(0, 0, 0, 0.35)" : "rgba(255, 255, 255, 0.5)"
}

function createPattern(color, pattern) {
  if (pattern !== "stripes" && pattern !== "dots") return null
  const size = 10
  const tile = document.createElement("canvas")
  tile.width = size
  tile.height = size
  const context = tile.getContext("2d")
  if (!context) return null
  context.fillStyle = color
  context.fillRect(0, 0, size, size)
  const ink = patternInk(color)
  context.fillStyle = ink
  context.strokeStyle = ink
  if (pattern === "stripes") {
    context.lineWidth = 2
    for (let offset = -size; offset <= size * 2; offset += 5) {
      context.beginPath()
      context.moveTo(offset, 0)
      context.lineTo(offset + size, size)
      context.stroke()
    }
  } else {
    for (let y = 0; y < 2; y++) {
      for (let x = 0; x < 2; x++) {
        context.beginPath()
        context.arc(2.5 + x * 5, 2.5 + y * 5, 1.4, 0, Math.PI * 2)
        context.fill()
      }
    }
  }
  return context.createPattern(tile, "repeat")
}

function createPatternCache() {
  const cache = new Map()
  return (color, pattern) => {
    if (!pattern) return null
    const key = `${pattern}|${color}`
    if (!cache.has(key)) cache.set(key, createPattern(color, pattern))
    return cache.get(key)
  }
}

function formatTick(value, data) {
  const number = Number(value) || 0
  let text = numberFormatter.format(number)
  if (data.tickFormat === "compact") text = compactFormatter.format(number)
  else if (data.tickFormat === "percent") text = `${numberFormatter.format(number)}%`
  return `${data.tickPrefix || ""}${text}${data.tickSuffix || ""}`
}

function seriesPattern(series, index) {
  const patterns = Array.isArray(series.patterns) ? series.patterns : []
  return patterns[index] || series.pattern || ""
}

function chartDataset(series, color, data, theme, read, patternFor) {
  const isBar = data.kind === "bar"
  const resolve = (value) => (value ? read(value) : "")
  const base = resolve(series.color) || rgba(color)
  const values = series.values || []
  const pointColors =
    Array.isArray(series.colors) && series.colors.length > 0
      ? values.map((_, index) => resolve(series.colors[index]) || base)
      : null
  const pointPatterns = values.map((_, index) => seriesPattern(series, index))
  const hasPatterns = pointPatterns.some(Boolean)
  const styledPoints = Boolean(pointColors) || hasPatterns
  const pointColor = (index) => (pointColors ? pointColors[index] : base)
  const pointFill = (index) => patternFor(pointColor(index), pointPatterns[index]) || pointColor(index)
  if (isBar) {
    const hoverFill = (index) => {
      const hover = withAlpha(pointColor(index), 0.78)
      return patternFor(hover, pointPatterns[index]) || hover
    }
    return {
      label: series.name,
      data: values,
      backgroundColor: styledPoints ? values.map((_, index) => pointFill(index)) : base,
      hoverBackgroundColor: styledPoints ? values.map((_, index) => hoverFill(index)) : withAlpha(base, 0.78),
      borderColor: base,
      borderWidth: 0,
      borderRadius: 4,
      borderSkipped: false,
      maxBarThickness: 28,
      categoryPercentage: 0.72,
      barPercentage: 0.86,
    }
  }
  const isArea = data.kind === "area"
  const areaFill = withAlpha(base, 0.25)
  return {
    label: series.name,
    data: values,
    borderColor: base,
    backgroundColor: isArea
      ? patternFor(areaFill, pointPatterns.find(Boolean)) || areaFill
      : base,
    fill: isArea,
    ...(pointColors
      ? {
          segment: {
            borderColor(context) {
              return pointColors[context.p0DataIndex] || base
            },
          },
        }
      : {}),
    tension: 0.35,
    borderWidth: 2,
    pointRadius: hasPatterns ? 5 : 3,
    pointHoverRadius: hasPatterns ? 7 : 6,
    pointBackgroundColor: styledPoints ? values.map((_, index) => pointFill(index)) : base,
    pointBorderColor: theme.surface,
    pointBorderWidth: 1,
  }
}

function chartConfig(canvas, data) {
  const figure = canvas.closest(".ui-block-chart") || canvas.parentElement
  const isArea = data.kind === "area"
  const isBar = data.kind === "bar"
  const isHorizontal = isBar && Boolean(data.horizontal)
  const stacked = isArea || Boolean(data.stacked)
  const legendPosition = data.legendPosition || "bottom"
  const reader = createColorReader(figure)
  const theme = readTheme(figure, reader.read)
  const patternFor = createPatternCache()
  let datasets
  try {
    datasets = data.series.map((series, index) =>
      chartDataset(series, theme.tones[index % theme.tones.length], data, theme, reader.read, patternFor),
    )
  } finally {
    reader.remove()
  }
  const reducedMotion = window.matchMedia("(prefers-reduced-motion: reduce)").matches
  const valueOf = (parsed) => (isHorizontal ? parsed.x : parsed.y)
  const categoryScale = {
    stacked,
    grid: { display: false },
    border: { color: theme.grid },
    ticks: { color: theme.muted, font: { family: theme.font } },
  }
  const valueScale = {
    stacked,
    beginAtZero: true,
    grid: { color: theme.grid },
    border: { display: false },
    ticks: {
      color: theme.muted,
      font: { family: theme.font },
      callback(value) {
        return formatTick(value, data)
      },
    },
  }
  return {
    type: isBar ? "bar" : "line",
    data: {
      labels: data.labels,
      datasets,
    },
    options: {
      ...(isBar ? { indexAxis: isHorizontal ? "y" : "x" } : {}),
      responsive: true,
      maintainAspectRatio: false,
      animation: reducedMotion ? false : { duration: 350 },
      interaction: { mode: "index", intersect: false },
      plugins: {
        legend: {
          display: data.series.length > 1,
          position: legendPosition,
          labels: {
            color: theme.muted,
            usePointStyle: true,
            pointStyle: "circle",
            boxWidth: 8,
            boxHeight: 8,
            padding: 16,
            font: { family: theme.font },
          },
        },
        tooltip: {
          mode: "index",
          intersect: false,
          backgroundColor: theme.surface,
          titleColor: theme.text,
          bodyColor: theme.text,
          footerColor: theme.muted,
          borderColor: theme.grid,
          borderWidth: 1,
          padding: 10,
          usePointStyle: true,
          boxWidth: 8,
          boxHeight: 8,
          titleFont: { family: theme.font, weight: "600" },
          bodyFont: { family: theme.font },
          footerFont: { family: theme.font },
          callbacks: {
            label(context) {
              return ` ${context.dataset.label}: ${formatTick(valueOf(context.parsed), data)}`
            },
            footer(items) {
              if (items.length < 2) return ""
              const total = items.reduce((sum, item) => sum + (Number(valueOf(item.parsed)) || 0), 0)
              return `Total: ${formatTick(total, data)}`
            },
          },
        },
      },
      scales: isHorizontal ? { x: valueScale, y: categoryScale } : { x: categoryScale, y: valueScale },
    },
  }
}

function readChartData(canvas) {
  try {
    return JSON.parse(canvas.getAttribute("data-ui-chartjs") || "")
  } catch {
    return null
  }
}

function destroyChart(canvas) {
  const chart = chartInstances.get(canvas)
  if (!chart) return
  chart.destroy()
  chartInstances.delete(canvas)
}

function pruneCharts() {
  for (const canvas of [...chartInstances.keys()]) {
    if (!canvas.isConnected) destroyChart(canvas)
  }
}

function createChart(canvas, data, animate = true) {
  if (!window.Chart) return
  destroyChart(canvas)
  const config = chartConfig(canvas, data)
  if (!animate) config.options.animation = false
  chartInstances.set(canvas, new window.Chart(canvas, config))
}

function initCharts(root = document) {
  if (!window.Chart) return
  pruneCharts()
  for (const canvas of root.querySelectorAll(CHART_CANVAS_SELECTOR)) {
    if (chartInstances.has(canvas)) continue
    const data = readChartData(canvas)
    if (data) createChart(canvas, data)
  }
}

let refreshFrame = 0

function scheduleRefresh() {
  if (refreshFrame) return
  refreshFrame = window.requestAnimationFrame(() => {
    refreshFrame = 0
    pruneCharts()
    for (const canvas of [...chartInstances.keys()]) {
      const data = readChartData(canvas)
      if (data) createChart(canvas, data, false)
    }
  })
}

document.addEventListener("htmx:after:swap", () => initCharts(document))
document.addEventListener("htmx:after:process", () => initCharts(document))
new MutationObserver(scheduleRefresh).observe(document.documentElement, {
  attributes: true,
  attributeFilter: ["class"],
})
window.matchMedia("(prefers-color-scheme: dark)").addEventListener?.("change", scheduleRefresh)
initCharts(document)
