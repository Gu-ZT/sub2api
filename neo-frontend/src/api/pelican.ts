import { apiClient } from './client'

export interface PelicanAccountUsageSnapshot {
  codex_5h_used_percent?: number
  codex_5h_reset_at?: string
  codex_7d_used_percent?: number
  codex_7d_reset_at?: string
  plan_type?: string
}

export type PelicanBenchmarkMode = 'pelican' | 'ciallo'

export interface PelicanTestResult {
  id: number
  group_id: number
  account_id?: number
  platform: string
  mode?: PelicanBenchmarkMode
  model_id: string
  reasoning_effort?: string
  svg_content: string
  raw_output?: string
  screenshot_data_url?: string
  disable: boolean
  reason: string
  status: string
  error_message?: string
  duration_ms: number
  input_tokens?: number
  output_tokens?: number
  total_tokens?: number
  account_name?: string
  account_email?: string
  account_status?: string
  account_usage?: PelicanAccountUsageSnapshot | null
  created_at: string
}

export interface PelicanShowcaseGroup {
  group_id: number
  group_name: string
  platform: string
  mode?: PelicanBenchmarkMode
  enabled: boolean
  item_count: number
  last_updated_at?: string
  items: PelicanTestResult[]
}

export interface PelicanShowcaseResponse {
  retention_per_group: number
  retention_days: number
  is_admin: boolean
  groups: PelicanShowcaseGroup[]
}

export interface PelicanJudgeConfig {
  base_url: string
  api_key?: string
  api_key_configured: boolean
  model: string
  reference_image: string
  test_prompt: string
  ciallo_prompt: string
  ciallo_match_rules: string
  judge_prompt: string
  retention_per_group: number
  retention_days: number
  test_context_size: number
  test_max_output_tokens: number
  judge_context_size: number
  judge_max_output_tokens: number
}

export interface PelicanGroupConfig {
  group_id: number
  enabled: boolean
  mode: PelicanBenchmarkMode
  interval_minutes: number
  jitter_percent: number
  sample_count: number
  model_id: string
  reasoning_effort: string
  last_run_at?: string
}

export const pelicanAPI = {
  async getShowcase(): Promise<PelicanShowcaseResponse> {
    const { data } = await apiClient.get<PelicanShowcaseResponse>('/pelican-showcase', {
      timeout: 60000
    })
    return data
  },

  async getJudgeConfig(): Promise<PelicanJudgeConfig> {
    const { data } = await apiClient.get<PelicanJudgeConfig>('/admin/pelican/config')
    return data
  },

  async updateJudgeConfig(payload: Partial<PelicanJudgeConfig>): Promise<PelicanJudgeConfig> {
    const { data } = await apiClient.put<PelicanJudgeConfig>('/admin/pelican/config', payload)
    return data
  },

  async listGroupConfigs(): Promise<PelicanGroupConfig[]> {
    const { data } = await apiClient.get<PelicanGroupConfig[]>('/admin/pelican/groups')
    return data
  },

  async getGroupConfig(groupId: number): Promise<PelicanGroupConfig> {
    const { data } = await apiClient.get<PelicanGroupConfig>(`/admin/pelican/groups/${groupId}`)
    return data
  },

  async updateGroupConfig(
    groupId: number,
    payload: Partial<PelicanGroupConfig>
  ): Promise<PelicanGroupConfig> {
    const { data } = await apiClient.put<PelicanGroupConfig>(
      `/admin/pelican/groups/${groupId}`,
      payload
    )
    return data
  },

  async runGroupBenchmark(groupId: number): Promise<{ group_id: number; count: number; items?: PelicanTestResult[] }> {
    const { data } = await apiClient.post<{ group_id: number; count: number; items?: PelicanTestResult[] }>(
      `/admin/pelican/groups/${groupId}/run`,
      undefined,
      { timeout: 300000 }
    )
    return data
  },

  async setResultAccountStatus(
    resultId: number,
    disable: boolean
  ): Promise<{ result_id: number; account_id: number; account_status: string; disable: boolean }> {
    const { data } = await apiClient.put<{
      result_id: number
      account_id: number
      account_status: string
      disable: boolean
    }>(`/admin/pelican/results/${resultId}/account-status`, { disable })
    return data
  }
}
