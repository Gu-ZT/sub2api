import { apiClient } from './client'
import type {
  Activity,
  ActivityReward,
  ActivityStatus,
  ActivityType,
  ActivityWritePayload,
  PublicActivityDetail,
  PublicActivityParticipation,
  PublicActivitySummary
} from '@/types/activity'

export const activityAPI = {
  async list(): Promise<PublicActivitySummary[]> {
    const { data } = await apiClient.get<PublicActivitySummary[]>('/activities')
    return data ?? []
  },
  async getDetail(id: number): Promise<PublicActivityDetail> {
    const { data } = await apiClient.get<PublicActivityDetail>(`/activities/${id}`)
    return data
  }
}

export const adminActivityAPI = {
  async list(params?: { type?: ActivityType; status?: ActivityStatus }): Promise<Activity[]> {
    const { data } = await apiClient.get<Activity[]>('/admin/activities', { params })
    return data ?? []
  },
  async getById(id: number): Promise<Activity> {
    const { data } = await apiClient.get<Activity>(`/admin/activities/${id}`)
    return data
  },
  async create(payload: ActivityWritePayload): Promise<Activity> {
    const { data } = await apiClient.post<Activity>('/admin/activities', payload)
    return data
  },
  async update(id: number, payload: ActivityWritePayload): Promise<Activity> {
    const { data } = await apiClient.put<Activity>(`/admin/activities/${id}`, payload)
    return data
  },
  async delete(id: number): Promise<void> {
    await apiClient.delete(`/admin/activities/${id}`)
  },
  async getParticipation(id: number): Promise<PublicActivityParticipation> {
    const { data } = await apiClient.get<PublicActivityParticipation>(
      `/admin/activities/${id}/participation`
    )
    return data
  },
  async listRewards(id: number): Promise<ActivityReward[]> {
    const { data } = await apiClient.get<ActivityReward[]>(`/admin/activities/${id}/rewards`)
    return data ?? []
  },
  async settle(id: number): Promise<Activity> {
    const { data } = await apiClient.post<Activity>(`/admin/activities/${id}/settle`)
    return data
  },
  async retryRewards(id: number): Promise<Activity> {
    const { data } = await apiClient.post<Activity>(`/admin/activities/${id}/retry-rewards`)
    return data
  }
}
