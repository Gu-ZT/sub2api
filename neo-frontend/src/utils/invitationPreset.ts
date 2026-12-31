import type {
  AdminUser,
  GroupPlatform,
  InvitationUserPreset,
  UserAttributeValuesMap
} from '@/types'

export interface InvitationUserPresetFormState {
  username: string
  role: AdminUser['role']
  notes: string
  concurrency: string | number | null
  rpm_limit: string | number | null
  customAttributes: UserAttributeValuesMap
}

export interface InvitationGroupConfigItem {
  groupId: number
  groupName: string
  platform: GroupPlatform
  isExclusive: boolean
  defaultRate: number
  customRate: number | null
  isSelected: boolean
}

export function createEmptyInvitationPresetForm(): InvitationUserPresetFormState {
  return {
    username: '',
    role: 'user',
    notes: '',
    concurrency: null,
    rpm_limit: null,
    customAttributes: {}
  }
}

function parseNonNegativeInt(value: string | number | null | undefined): number | undefined {
  if (value === null || value === undefined || value === '') {
    return undefined
  }
  const num = typeof value === 'number' ? value : Number(String(value).trim())
  if (!Number.isInteger(num) || num < 0) {
    return undefined
  }
  return num
}

function isBlankAttributeValue(value: string | undefined): boolean {
  if (value === undefined) {
    return true
  }
  const trimmed = value.trim()
  if (trimmed === '') {
    return true
  }
  if (trimmed.startsWith('[') && trimmed.endsWith(']')) {
    try {
      const parsed = JSON.parse(trimmed)
      if (Array.isArray(parsed) && parsed.length === 0) {
        return true
      }
    } catch {
      return false
    }
  }
  return false
}

export function buildInvitationPresetPayload(
  formState: InvitationUserPresetFormState,
  groupConfigs: InvitationGroupConfigItem[],
  restrictPublicGroups: boolean
): InvitationUserPreset | undefined {
  const preset: InvitationUserPreset = {}

  const username = formState.username.trim()
  if (username !== '') {
    preset.username = username
  }
  // 注册默认角色即为 user，仅显式设为 admin 时写入，避免无改动表单生成非空 preset。
  if (formState.role === 'admin') {
    preset.role = 'admin'
  }
  if (formState.notes.trim() !== '') {
    preset.notes = formState.notes
  }

  const concurrency = parseNonNegativeInt(formState.concurrency)
  if (concurrency !== undefined) {
    preset.concurrency = concurrency
  }
  const rpmLimit = parseNonNegativeInt(formState.rpm_limit)
  if (rpmLimit !== undefined) {
    preset.rpm_limit = rpmLimit
  }

  const customAttributes: Record<number, string> = {}
  for (const [rawId, value] of Object.entries(formState.customAttributes)) {
    const attrId = Number(rawId)
    if (!Number.isInteger(attrId) || attrId <= 0 || isBlankAttributeValue(value)) {
      continue
    }
    customAttributes[attrId] = value
  }
  if (Object.keys(customAttributes).length > 0) {
    preset.custom_attributes = customAttributes
  }

  const allowedGroups = groupConfigs
    .filter((c) => c.isSelected && (c.isExclusive || restrictPublicGroups))
    .map((c) => c.groupId)
  if (allowedGroups.length > 0) {
    preset.allowed_groups = allowedGroups
  }
  if (restrictPublicGroups) {
    preset.restrict_public_groups = true
  }

  const groupRates: Record<number, number> = {}
  for (const c of groupConfigs) {
    if (c.customRate !== null && Number.isFinite(c.customRate) && c.customRate > 0) {
      groupRates[c.groupId] = c.customRate
    }
  }
  if (Object.keys(groupRates).length > 0) {
    preset.group_rates = groupRates
  }

  return Object.keys(preset).length > 0 ? preset : undefined
}

export function countInvitationUserPresetFields(formState: InvitationUserPresetFormState): number {
  let count = 0
  if (formState.username.trim() !== '') {
    count += 1
  }
  if (formState.role === 'admin') {
    count += 1
  }
  if (formState.notes.trim() !== '') {
    count += 1
  }
  if (parseNonNegativeInt(formState.concurrency) !== undefined) {
    count += 1
  }
  if (parseNonNegativeInt(formState.rpm_limit) !== undefined) {
    count += 1
  }
  for (const value of Object.values(formState.customAttributes)) {
    if (!isBlankAttributeValue(value)) {
      count += 1
    }
  }
  return count
}

export function countInvitationGroupPresetItems(
  groupConfigs: InvitationGroupConfigItem[],
  restrictPublicGroups: boolean
): number {
  let count = restrictPublicGroups ? 1 : 0
  for (const c of groupConfigs) {
    const selectedExplicitly = c.isSelected && (c.isExclusive || restrictPublicGroups)
    const hasCustomRate = c.customRate !== null && Number.isFinite(c.customRate) && c.customRate > 0
    if (selectedExplicitly || hasCustomRate) {
      count += 1
    }
  }
  return count
}
