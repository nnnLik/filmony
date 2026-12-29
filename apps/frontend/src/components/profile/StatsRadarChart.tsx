import { useMemo } from 'react'

type RadarSegment = {
  label: string
  count: number
}

const CHART_SIZE = 220
const CENTER = CHART_SIZE / 2
const DATA_RADIUS = 72
const LABEL_RADIUS = 96
const GRID_FRACTIONS = [0.25, 0.5, 0.75, 1] as const

const MINT_STROKE = 'var(--filmony-mint, #5de1d4)'

function axisAngle(axisIndex: number, axisCount: number): number {
  return -Math.PI / 2 + (2 * Math.PI * axisIndex) / axisCount
}

function polarPoint(cx: number, cy: number, radius: number, angle: number): { x: number; y: number } {
  return {
    x: cx + radius * Math.cos(angle),
    y: cy + radius * Math.sin(angle),
  }
}

function pointsToAttribute(points: readonly { x: number; y: number }[]): string {
  return points.map((p) => `${p.x.toFixed(2)},${p.y.toFixed(2)}`).join(' ')
}

function truncateLabel(label: string, maxLen = 14): string {
  const trimmed = label.trim()
  if (trimmed.length <= maxLen) return trimmed
  return `${trimmed.slice(0, maxLen - 1)}…`
}

function labelAnchor(angle: number): 'start' | 'middle' | 'end' {
  const x = Math.cos(angle)
  if (x > 0.35) return 'start'
  if (x < -0.35) return 'end'
  return 'middle'
}

function labelOffsetDy(angle: number): number {
  const y = Math.sin(angle)
  if (y < -0.6) return -4
  if (y > 0.6) return 10
  return 4
}

export function StatsRadarChart({
  segments,
  maxAxes = 6,
}: {
  segments: readonly RadarSegment[]
  maxAxes?: number
}) {
  const chart = useMemo(() => {
    const cappedAxes = [...segments]
      .filter((segment) => segment.count > 0)
      .sort((a, b) => b.count - a.count || a.label.localeCompare(b.label, 'ru'))
      .slice(0, maxAxes)

    if (cappedAxes.length < 3) {
      return null
    }

    const maxCount = Math.max(...cappedAxes.map((axis) => axis.count), 1)
    const axisCount = cappedAxes.length

    const dataPoints = cappedAxes.map((axis, index) => {
      const fraction = axis.count / maxCount
      const angle = axisAngle(index, axisCount)
      return {
        ...polarPoint(CENTER, CENTER, DATA_RADIUS * fraction, angle),
        label: axis.label,
        count: axis.count,
        angle,
      }
    })

    const gridPolygons = GRID_FRACTIONS.map((level) => {
      const ringPoints = Array.from({ length: axisCount }, (_, index) =>
        polarPoint(CENTER, CENTER, DATA_RADIUS * level, axisAngle(index, axisCount)),
      )
      return pointsToAttribute(ringPoints)
    })

    const axisLines = cappedAxes.map((_, index) => {
      const angle = axisAngle(index, axisCount)
      const outer = polarPoint(CENTER, CENTER, DATA_RADIUS, angle)
      return { x2: outer.x, y2: outer.y }
    })

    const accessibleTitle = cappedAxes.map((axis) => `${axis.label} (${axis.count})`).join(', ')

    return {
      dataPolygon: pointsToAttribute(dataPoints),
      gridPolygons,
      axisLines,
      dataPoints,
      accessibleTitle,
    }
  }, [maxAxes, segments])

  if (chart == null) {
    return null
  }

  return (
    <svg
      width={CHART_SIZE}
      height={CHART_SIZE}
      viewBox={`0 0 ${CHART_SIZE} ${CHART_SIZE}`}
      className="mx-auto block shrink-0"
      role="img"
      aria-labelledby="stats-genre-radar-title"
    >
      <title id="stats-genre-radar-title">Распределение по жанрам: {chart.accessibleTitle}</title>

      {chart.gridPolygons.map((points, index) => (
        <polygon
          key={`grid-${index}`}
          points={points}
          fill="none"
          stroke="var(--tgui--divider_color, #334155)"
          strokeWidth={1}
          strokeOpacity={index === chart.gridPolygons.length - 1 ? 0.85 : 0.45}
        />
      ))}

      {chart.axisLines.map((line, index) => (
        <line
          key={`axis-${index}`}
          x1={CENTER}
          y1={CENTER}
          x2={line.x2}
          y2={line.y2}
          stroke="var(--tgui--divider_color, #334155)"
          strokeWidth={1}
          strokeOpacity={0.45}
        />
      ))}

      <polygon
        points={chart.dataPolygon}
        fill={MINT_STROKE}
        fillOpacity={0.28}
        stroke={MINT_STROKE}
        strokeWidth={2}
        strokeLinejoin="round"
      />

      {chart.dataPoints.map((point) => {
        const labelPos = polarPoint(CENTER, CENTER, LABEL_RADIUS, point.angle)
        return (
          <text
            key={point.label}
            x={labelPos.x}
            y={labelPos.y}
            textAnchor={labelAnchor(point.angle)}
            dominantBaseline="middle"
            dy={labelOffsetDy(point.angle)}
            className="fill-(--tgui--hint_color,#94a3b8)"
            style={{ fontSize: 10, fontWeight: 500 }}
          >
            {truncateLabel(point.label)}
          </text>
        )
      })}
    </svg>
  )
}
