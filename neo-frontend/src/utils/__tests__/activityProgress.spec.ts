import { describe, expect, it } from 'vitest'
import {
  formatActivityDurationParts,
  getActivityPhase,
  getActivityTimeProgress
} from '../activityProgress'

describe('activityProgress utils', () => {
  const start = '2026-12-01T00:00:00Z'
  const end = '2026-12-03T00:00:00Z'
  const startMs = new Date(start).getTime()
  const midMs = new Date('2026-12-02T00:00:00Z').getTime()
  const endMs = new Date(end).getTime()

  it('computes activity phase based on status and timestamps', () => {
    expect(getActivityPhase(start, end, 'disabled', midMs)).toBe('disabled')
    expect(getActivityPhase(start, end, 'settled', startMs)).toBe('ended')
    expect(getActivityPhase(start, end, 'active', startMs - 1000)).toBe('upcoming')
    expect(getActivityPhase(start, end, 'active', midMs)).toBe('running')
    expect(getActivityPhase(start, end, 'active', endMs)).toBe('ended')
  })

  it('clamps progress percentage between 0 and 100', () => {
    expect(getActivityTimeProgress(start, end, startMs - 60000)).toBe(0)
    expect(getActivityTimeProgress(start, end, midMs)).toBe(50)
    expect(getActivityTimeProgress(start, end, endMs + 60000)).toBe(100)
    expect(getActivityTimeProgress(end, start, midMs)).toBe(0)
  })

  it('splits remaining milliseconds into days, hours, and minutes', () => {
    expect(formatActivityDurationParts((2 * 24 * 60 + 3 * 60 + 15) * 60000)).toEqual({
      days: 2,
      hours: 3,
      minutes: 15
    })
    expect(formatActivityDurationParts(-5000)).toEqual({ days: 0, hours: 0, minutes: 0 })
  })
})
