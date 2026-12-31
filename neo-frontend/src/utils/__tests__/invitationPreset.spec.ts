import { describe, expect, it } from 'vitest'
import {
  buildInvitationPresetPayload,
  countInvitationGroupPresetItems,
  countInvitationUserPresetFields,
  createEmptyInvitationPresetForm,
  type InvitationGroupConfigItem
} from '../invitationPreset'

const sampleGroups = (): InvitationGroupConfigItem[] => [
  {
    groupId: 1,
    groupName: 'Exclusive A',
    platform: 'openai',
    isExclusive: true,
    defaultRate: 1,
    customRate: null,
    isSelected: false
  },
  {
    groupId: 2,
    groupName: 'Public B',
    platform: 'anthropic',
    isExclusive: false,
    defaultRate: 2,
    customRate: null,
    isSelected: true
  }
]

describe('invitationPreset utils', () => {
  it('returns undefined when all fields are empty or default', () => {
    const form = createEmptyInvitationPresetForm()
    const groups = sampleGroups()
    expect(buildInvitationPresetPayload(form, groups, false)).toBeUndefined()
    expect(countInvitationUserPresetFields(form)).toBe(0)
    expect(countInvitationGroupPresetItems(groups, false)).toBe(0)
  })

  it('distinguishes explicit zero limits from unset values and filters blank attributes', () => {
    const form = {
      username: '  alice  ',
      role: 'admin' as const,
      notes: 'vip note',
      concurrency: 0,
      rpm_limit: '',
      customAttributes: {
        1: 'VIP',
        2: '   ',
        3: '[]'
      }
    }
    const payload = buildInvitationPresetPayload(form, sampleGroups(), false)
    expect(payload).toEqual({
      username: 'alice',
      role: 'admin',
      notes: 'vip note',
      concurrency: 0,
      custom_attributes: { 1: 'VIP' }
    })
    expect(countInvitationUserPresetFields(form)).toBe(5)
  })

  it('builds allowed_groups, restrict_public_groups, and group_rates matching group config semantics', () => {
    const form = createEmptyInvitationPresetForm()
    const groups = sampleGroups()
    groups[0].isSelected = true
    groups[0].customRate = 0.5
    groups[1].isSelected = true
    groups[1].customRate = 1.5

    expect(buildInvitationPresetPayload(form, groups, false)).toEqual({
      allowed_groups: [1],
      group_rates: { 1: 0.5, 2: 1.5 }
    })
    expect(countInvitationGroupPresetItems(groups, false)).toBe(2)

    expect(buildInvitationPresetPayload(form, groups, true)).toEqual({
      allowed_groups: [1, 2],
      restrict_public_groups: true,
      group_rates: { 1: 0.5, 2: 1.5 }
    })
    expect(countInvitationGroupPresetItems(groups, true)).toBe(3)
  })
})
