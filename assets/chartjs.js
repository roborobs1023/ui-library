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

function withAlpha(color, alpha) {
  const match = color.match(/^rgba?\(([^)]+)\)$/)
  if (!match) return color
  const [r, g, b] = match[1].split(",")
  return `rgba(${r.trim()}, ${g.trim()}, ${b.trim()}, ${alpha})`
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

function formatNumber(value) {
  return new Intl.NumberFormat(undefined, { maximumFractionDigits: 2 }).format(Number(value) || 0)
}

function chartDataset(series, color, kind, theme, read) {
  const isBar = kind === "bar"
  const resolve = (value) => (value ? read(value) : "")
  const base = resolve(series.color) || rgba(color)
  const values = series.values || []
  const pointColors =
    Array.isArray(series.colors) && series.colors.length > 0
      ? values.map((_, index) => resolve(series.colors[index]) || base)
      : null
  if (isBar) {
    return {
      label: series.name,
      data: values,
      backgroundColor: pointColors || base,
      hoverBackgroundColor: pointColors ? pointColors.map((c) => withAlpha(c, 0.78)) : withAlpha(base, 0.78),
      borderColor: base,
      borderWidth: 0,
      borderRadius: 4,
      borderSkipped: false,
      maxBarThickness: 28,
      categoryPercentage: 0.72,
      barPercentage: 0.86,
    }
  }
  const isArea = kind === "area"
  return {
    label: series.name,
    data: values,
    borderColor: base,
    backgroundColor: isArea ? withAlpha(base, 0.25) : base,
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
    pointRadius: 3,
    pointHoverRadius: 6,
    pointBackgroundColor: pointColors || base,
    pointBorderColor: theme.surface,
    pointBorderWidth: 1,
  }
}

function chartConfig(canvas, data) {
  const figure = canvas.closest(".ui-block-chart") || canvas.parentElement
  const isArea = data.kind === "area"
  const isBar = data.kind === "bar"
  const reader = createColorReader(figure)
  const theme = readTheme(figure, reader.read)
  let datasets
  try {
    datasets = data.series.map((series, index) =>
      chartDataset(series, theme.tones[index % theme.tones.length], data.kind, theme, reader.read),
    )
  } finally {
    reader.remove()
  }
  const reducedMotion = window.matchMedia("(prefers-reduced-motion: reduce)").matches
  return {
    type: isBar ? "bar" : "line",
    data: {
      labels: data.labels,
      datasets,
    },
    options: {
      responsive: true,
      maintainAspectRatio: false,
      animation: reducedMotion ? false : { duration: 350 },
      interaction: { mode: "index", intersect: false },
      plugins: {
        legend: {
          display: data.series.length > 1,
          position: "bottom",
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
              return ` ${context.dataset.label}: ${formatNumber(context.parsed.y)}`
            },
            footer(items) {
              if (items.length < 2) return ""
              const total = items.reduce((sum, item) => sum + (Number(item.parsed.y) || 0), 0)
              return `Total: ${formatNumber(total)}`
            },
          },
        },
      },
      scales: {
        x: {
          stacked: isArea,
          grid: { display: false },
          border: { color: theme.grid },
          ticks: { color: theme.muted, font: { family: theme.font } },
        },
        y: {
          stacked: isArea,
          beginAtZero: true,
          grid: { color: theme.grid },
          border: { display: false },
          ticks: { color: theme.muted, font: { family: theme.font } },
        },
      },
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
