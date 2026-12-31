import type { ActivityStatus } from '@/types/activity'

export type ActivityPhase = 'upcoming' | 'running' | 'ended' | 'disabled'

export function getActivityPhase(
  startsAt: string,
  endsAt: string,
  status: ActivityStatus,
  nowMs: number = Date.now()
): ActivityPhase {
  if (status === 'disabled') {
    return 'disabled'
  }
  if (status === 'settled') {
    return 'ended'
  }
  const start = new Date(startsAt).getTime()
  const end = new Date(endsAt).getTime()
  if (!Number.isFinite(start) || !Number.isFinite(end)) {
    return 'upcoming'
  }
  if (nowMs < start) {
    return 'upcoming'
  }
  if (nowMs >= end) {
    return 'ended'
  }
  return 'running'
}

export function getActivityTimeProgress(
  startsAt: string,
  endsAt: string,
  nowMs: number = Date.now()
): number {
  const start = new Date(startsAt).getTime()
  const end = new Date(endsAt).getTime()
  if (!Number.isFinite(start) || !Number.isFinite(end) || end <= start) {
    return 0
  }
  if (nowMs <= start) {
    return 0
  }
  if (nowMs >= end) {
    return 100
  }
  const ratio = ((nowMs - start) / (end - start)) * 100
  return Math.round(Math.min(100, Math.max(0, ratio)) * 10) / 10
}

export function formatActivityDurationParts(ms: number): {
  days: number
  hours: number
  minutes: number
} {
  const safe = Math.max(0, Math.floor(ms / 60000))
  const days = Math.floor(safe / (60 * 24))
  const hours = Math.floor((safe % (60 * 24)) / 60)
  const minutes = safe % 60
  return { days, hours, minutes }
}
