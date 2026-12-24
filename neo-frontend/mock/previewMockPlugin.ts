import type { Plugin, Connect } from 'vite'
import type { IncomingMessage, ServerResponse } from 'http'

function readBody(req: IncomingMessage): Promise<Record<string, any>> {
  return new Promise((resolve) => {
    const chunks: Buffer[] = []
    req.on('data', (chunk: Buffer) => chunks.push(chunk))
    req.on('end', () => {
      if (chunks.length === 0) return resolve({})
      try {
        resolve(JSON.parse(Buffer.concat(chunks).toString('utf-8')))
      } catch {
        resolve({})
      }
    })
    req.on('error', () => resolve({}))
  })
}

function sendJson(res: ServerResponse, data: unknown, status = 200) {
  res.statusCode = status
  res.setHeader('Content-Type', 'application/json; charset=utf-8')
  res.end(JSON.stringify({ code: 0, message: 'ok', data }))
}

function buildTrend(days = 7) {
  const result = []
  const now = new Date()
  for (let i = days - 1; i >= 0; i--) {
    const d = new Date(now)
    d.setDate(now.getDate() - i)
    const date = d.toISOString().slice(0, 10)
    const requests = 1200 + ((days - i) * 340) % 1800
    const input_tokens = requests * 820
    const output_tokens = requests * 310
    const cache_tokens = requests * 240
    const total_tokens = input_tokens + output_tokens + cache_tokens
    const cost = Number((requests * 0.0125).toFixed(4))
    result.push({
      date,
      requests,
      input_tokens,
      output_tokens,
      cache_tokens,
      total_tokens,
      cost,
      actual_cost: Number((cost * 0.85).toFixed(4))
    })
  }
  return result
}

export function createPreviewMockPlugin(): Plugin {
  const nowIso = new Date().toISOString()

  let currentUser = {
    id: 1,
    email: 'admin@demo.local',
    username: 'Admin Preview',
    role: 'admin',
    balance: 256.8,
    frozen_balance: 0,
    concurrency: 20,
    status: 'active',
    allowed_groups: [1, 2, 3],
    created_at: '2026-01-10T08:00:00Z',
    updated_at: nowIso
  }

  const mockGroups = [
    {
      id: 1,
      name: 'Claude Pro Pool',
      description: 'Anthropic Claude 4.5 / 4.6 高速主力池',
      platform: 'anthropic',
      rate_multiplier: 1.0,
      is_exclusive: false,
      status: 'active',
      subscription_type: 'standard',
      account_count: 12,
      created_at: '2026-01-12T08:00:00Z',
      updated_at: nowIso
    },
    {
      id: 2,
      name: 'OpenAI Standard',
      description: 'GPT-5 / Codex / Responses 统一通道',
      platform: 'openai',
      rate_multiplier: 1.0,
      is_exclusive: false,
      status: 'active',
      subscription_type: 'standard',
      account_count: 18,
      created_at: '2026-01-15T08:00:00Z',
      updated_at: nowIso
    },
    {
      id: 3,
      name: 'Gemini Ultra',
      description: 'Gemini 2.5 Pro / Flash 多模态通道',
      platform: 'gemini',
      rate_multiplier: 0.8,
      is_exclusive: false,
      status: 'active',
      subscription_type: 'standard',
      account_count: 9,
      created_at: '2026-02-01T08:00:00Z',
      updated_at: nowIso
    },
    {
      id: 4,
      name: 'Enterprise Dedicated',
      description: '高并发专属独享分组',
      platform: 'anthropic',
      rate_multiplier: 1.2,
      is_exclusive: true,
      status: 'active',
      subscription_type: 'subscription',
      account_count: 6,
      created_at: '2026-02-18T08:00:00Z',
      updated_at: nowIso
    }
  ]

  let mockKeys = [
    {
      id: 101,
      user_id: 1,
      key: 'sk-sub2api-preview-01a8b9c0d1e2f3a4b5c6',
      name: 'Claude Code CLI',
      group_id: 1,
      group: mockGroups[0],
      status: 'active',
      quota: 100,
      quota_used: 34.62,
      today_cost: 4.18,
      total_cost: 34.62,
      last_used_at: nowIso,
      created_at: '2026-03-01T09:15:00Z',
      updated_at: nowIso
    },
    {
      id: 102,
      user_id: 1,
      key: 'sk-sub2api-preview-02f4e5d6c7b8a9012345',
      name: 'Cursor IDE Gateway',
      group_id: 2,
      group: mockGroups[1],
      status: 'active',
      quota: 200,
      quota_used: 88.4,
      today_cost: 9.72,
      total_cost: 88.4,
      last_used_at: nowIso,
      created_at: '2026-03-05T11:30:00Z',
      updated_at: nowIso
    },
    {
      id: 103,
      user_id: 1,
      key: 'sk-sub2api-preview-039876543210abcdef12',
      name: 'Gemini Batch Worker',
      group_id: 3,
      group: mockGroups[2],
      status: 'active',
      quota: 50,
      quota_used: 12.15,
      today_cost: 1.45,
      total_cost: 12.15,
      last_used_at: nowIso,
      created_at: '2026-03-10T14:20:00Z',
      updated_at: nowIso
    },
    {
      id: 104,
      user_id: 1,
      key: 'sk-sub2api-preview-04deadbeef1234567890',
      name: 'Staging Sandbox Key',
      group_id: 1,
      group: mockGroups[0],
      status: 'inactive',
      quota: 20,
      quota_used: 2.05,
      today_cost: 0,
      total_cost: 2.05,
      last_used_at: '2026-03-18T16:40:00Z',
      created_at: '2026-03-12T10:00:00Z',
      updated_at: nowIso
    }
  ]

  const mockAccounts = [
    {
      id: 1,
      name: 'Anthropic-OAuth-01',
      platform: 'anthropic',
      type: 'oauth',
      status: 'active',
      schedulable: true,
      priority: 10,
      concurrency: 5,
      current_concurrency: 2,
      group_ids: [1],
      groups: [mockGroups[0]],
      last_used_at: nowIso,
      created_at: '2026-01-20T08:00:00Z',
      updated_at: nowIso
    },
    {
      id: 2,
      name: 'OpenAI-Codex-Pool-02',
      platform: 'openai',
      type: 'oauth',
      status: 'active',
      schedulable: true,
      priority: 20,
      concurrency: 8,
      current_concurrency: 3,
      group_ids: [2],
      groups: [mockGroups[1]],
      last_used_at: nowIso,
      created_at: '2026-01-24T08:00:00Z',
      updated_at: nowIso
    },
    {
      id: 3,
      name: 'Gemini-AIStudio-03',
      platform: 'gemini',
      type: 'apikey',
      status: 'active',
      schedulable: true,
      priority: 15,
      concurrency: 10,
      current_concurrency: 1,
      group_ids: [3],
      groups: [mockGroups[2]],
      last_used_at: nowIso,
      created_at: '2026-02-02T08:00:00Z',
      updated_at: nowIso
    },
    {
      id: 4,
      name: 'Anthropic-Backup-04',
      platform: 'anthropic',
      type: 'apikey',
      status: 'inactive',
      schedulable: false,
      priority: 50,
      concurrency: 4,
      current_concurrency: 0,
      group_ids: [4],
      groups: [mockGroups[3]],
      last_used_at: '2026-03-15T12:00:00Z',
      created_at: '2026-02-14T08:00:00Z',
      updated_at: nowIso
    }
  ]

  const mockUsers = [
    currentUser,
    {
      id: 2,
      email: 'alice@studio.dev',
      username: 'Alice',
      role: 'user',
      balance: 84.5,
      frozen_balance: 0,
      concurrency: 8,
      status: 'active',
      allowed_groups: [1, 2],
      created_at: '2026-02-03T09:00:00Z',
      updated_at: nowIso
    },
    {
      id: 3,
      email: 'bob@acme.io',
      username: 'Bob',
      role: 'user',
      balance: 19.25,
      frozen_balance: 5,
      concurrency: 5,
      status: 'active',
      allowed_groups: [2, 3],
      created_at: '2026-02-19T14:30:00Z',
      updated_at: nowIso
    },
    {
      id: 4,
      email: 'charlie@ops.net',
      username: 'Charlie',
      role: 'user',
      balance: 0,
      frozen_balance: 0,
      concurrency: 2,
      status: 'disabled',
      allowed_groups: [1],
      created_at: '2026-03-02T11:20:00Z',
      updated_at: nowIso
    }
  ]

  const mockUsageLogs = Array.from({ length: 12 }, (_, idx) => {
    const models = ['claude-sonnet-4-5', 'gpt-5.2', 'gemini-2.5-pro', 'claude-opus-4-6']
    const model = models[idx % models.length]
    const inputTokens = 1200 + idx * 430
    const outputTokens = 450 + idx * 180
    const cacheRead = 600 + idx * 120
    const cost = Number(((inputTokens * 0.000003) + (outputTokens * 0.000015)).toFixed(5))
    const ts = new Date(Date.now() - idx * 18 * 60 * 1000).toISOString()
    return {
      id: 5000 + idx,
      user_id: currentUser.id,
      api_key_id: mockKeys[idx % mockKeys.length].id,
      account_id: mockAccounts[idx % mockAccounts.length].id,
      group_id: mockGroups[idx % mockGroups.length].id,
      model,
      stream: true,
      input_tokens: inputTokens,
      output_tokens: outputTokens,
      cache_creation_tokens: 120,
      cache_read_tokens: cacheRead,
      total_tokens: inputTokens + outputTokens + cacheRead + 120,
      total_cost: cost,
      actual_cost: Number((cost * 0.9).toFixed(5)),
      rate_multiplier: 1.0,
      duration_ms: 820 + idx * 115,
      first_token_ms: 210 + idx * 25,
      status: 'success',
      created_at: ts,
      user: currentUser,
      api_key: mockKeys[idx % mockKeys.length],
      group: mockGroups[idx % mockGroups.length]
    }
  })

  const mockProxies = [
    { id: 1, name: 'Tokyo-Edge-01', protocol: 'socks5', host: '10.0.1.12', port: 1080, status: 'active', account_count: 6, created_at: nowIso, updated_at: nowIso },
    { id: 2, name: 'Singapore-SS-02', protocol: 'ss', host: '10.0.2.24', port: 8388, status: 'active', account_count: 4, created_at: nowIso, updated_at: nowIso },
    { id: 3, name: 'US-West-HTTP-03', protocol: 'http', host: '10.0.3.36', port: 8080, status: 'inactive', account_count: 0, created_at: nowIso, updated_at: nowIso }
  ]

  const buildPelicanSvg = (accent: string, bg: string, label: string, degraded = false) => {
    if (degraded) {
      return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 400 300"><rect width="400" height="300" fill="#111113"/><circle cx="140" cy="210" r="24" fill="none" stroke="#52525b" stroke-width="3"/><line x1="140" y1="210" x2="220" y2="170" stroke="#52525b" stroke-width="3"/><text x="200" y="90" fill="#71717a" font-size="14" text-anchor="middle" font-family="monospace">INCOMPLETE OUTPUT</text></svg>`
    }
    return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 400 300">
      <defs>
        <linearGradient id="sky-${label}" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stop-color="${bg}"/>
          <stop offset="100%" stop-color="#09090b"/>
        </linearGradient>
      </defs>
      <rect width="400" height="300" fill="url(#sky-${label})"/>
      <circle cx="320" cy="72" r="34" fill="${accent}" opacity="0.22"/>
      <line x1="20" y1="246" x2="380" y2="246" stroke="#3f3f46" stroke-width="2"/>
      <!-- Bicycle wheels -->
      <circle cx="135" cy="210" r="34" fill="none" stroke="#fafafa" stroke-width="5"/>
      <circle cx="265" cy="210" r="34" fill="none" stroke="#fafafa" stroke-width="5"/>
      <circle cx="135" cy="210" r="6" fill="${accent}"/>
      <circle cx="265" cy="210" r="6" fill="${accent}"/>
      <!-- Bicycle frame -->
      <path d="M135 210 L195 160 L252 160 L265 210 M195 160 L205 210 L135 210 M242 135 L260 135 M252 160 L246 135" fill="none" stroke="${accent}" stroke-width="5" stroke-linecap="round" stroke-linejoin="round"/>
      <!-- Pelican body -->
      <ellipse cx="188" cy="128" rx="34" ry="22" fill="#fafafa"/>
      <path d="M160 124 Q142 118 148 136 Q165 142 175 135 Z" fill="#e4e4e7"/>
      <!-- Neck & head -->
      <path d="M210 116 Q226 88 218 72" fill="none" stroke="#fafafa" stroke-width="14" stroke-linecap="round"/>
      <circle cx="220" cy="68" r="13" fill="#fafafa"/>
      <circle cx="224" cy="65" r="2.8" fill="#09090b"/>
      <!-- Pelican beak & pouch -->
      <path d="M230 66 L278 74 L232 82 Z" fill="#f59e0b"/>
      <path d="M232 76 Q254 98 274 75 Z" fill="#fbbf24"/>
      <!-- Wing & legs on pedals -->
      <path d="M174 126 Q196 112 212 132 Q194 142 174 126 Z" fill="#d4d4d8"/>
      <path d="M192 146 L205 206 M182 146 L176 188" stroke="#f59e0b" stroke-width="4" stroke-linecap="round"/>
      <text x="20" y="28" fill="#a1a1aa" font-size="11" font-family="monospace">${label}</text>
    </svg>`
  }

  let pelicanJudgeConfig = {
    base_url: 'https://api.openai.com/v1',
    api_key_configured: true,
    model: 'gpt-5.2',
    reference_image: '',
    test_prompt: '生成一个 SVG ，内容是一只鹈鹕在骑自行车',
    judge_prompt: '你是 AI 模型智商/绘图质量评审裁判。对比参考图与待测模型生成的 SVG 渲染截图，仅返回包含 disable (bool) 与 reson (string) 的 JSON。',
    retention_per_group: 20,
    retention_days: 7
  }

  const pelicanGroupConfigs: Record<number, any> = {
    1: { group_id: 1, enabled: true, interval_minutes: 120, jitter_percent: 20, sample_count: 2, model_id: 'claude-sonnet-4-5', reasoning_effort: 'medium', last_run_at: nowIso },
    2: { group_id: 2, enabled: true, interval_minutes: 120, jitter_percent: 15, sample_count: 2, model_id: 'gpt-5.2-codex', reasoning_effort: 'low', last_run_at: nowIso },
    3: { group_id: 3, enabled: false, interval_minutes: 180, jitter_percent: 20, sample_count: 1, model_id: 'gemini-2.5-pro', reasoning_effort: 'low' }
  }

  let pelicanResults: any[] = [
    {
      id: 901,
      group_id: 2,
      account_id: 2,
      platform: 'openai',
      model_id: 'gpt-5.2-codex',
      reasoning_effort: 'low',
      svg_content: buildPelicanSvg('#e4e4e7', '#18181b', 'CODEX-POOL-01'),
      screenshot_data_url: '',
      disable: false,
      reason: '构图完整，鹈鹕长喙与喉囊特征明显，双轮车架结构连贯，无明显降智迹象。',
      status: 'success',
      duration_ms: 14200,
      input_tokens: 48,
      output_tokens: 1840,
      total_tokens: 1888,
      account_name: 'OpenAI-Codex-Pool-02',
      account_email: 'codex-pro-02@openai-oauth.demo',
      account_usage: { codex_5h_used_percent: 28.4, codex_7d_used_percent: 41.2, plan_type: 'pro' },
      created_at: new Date(Date.now() - 35 * 60 * 1000).toISOString()
    },
    {
      id: 902,
      group_id: 2,
      account_id: 2,
      platform: 'openai',
      model_id: 'gpt-5.2-codex',
      reasoning_effort: 'medium',
      svg_content: buildPelicanSvg('#a1a1aa', '#111113', 'CODEX-POOL-02'),
      screenshot_data_url: '',
      disable: false,
      reason: '主体与自行车比例协调，细节丰富，符合参考图质量基线。',
      status: 'success',
      duration_ms: 18600,
      input_tokens: 48,
      output_tokens: 2150,
      total_tokens: 2198,
      account_name: 'OpenAI-Codex-Pool-03',
      account_email: 'codex-plus-03@openai-oauth.demo',
      account_usage: { codex_5h_used_percent: 62.0, codex_7d_used_percent: 55.8, plan_type: 'plus' },
      created_at: new Date(Date.now() - 2 * 60 * 60 * 1000).toISOString()
    },
    {
      id: 903,
      group_id: 2,
      account_id: 4,
      platform: 'openai',
      model_id: 'gpt-5.2-codex',
      reasoning_effort: 'low',
      svg_content: buildPelicanSvg('#52525b', '#09090b', 'DEGRADED', true),
      screenshot_data_url: '',
      disable: true,
      reason: '生成结果严重退化：仅绘制残缺线条与单圆，完全缺失鹈鹕主体与完整自行车，判定严重降智并自动禁用账号。',
      status: 'success',
      duration_ms: 6300,
      input_tokens: 48,
      output_tokens: 210,
      total_tokens: 258,
      account_name: 'OpenAI-Degraded-04',
      account_email: 'degraded-04@openai-oauth.demo',
      account_usage: { codex_5h_used_percent: 94.5, codex_7d_used_percent: 88.0, plan_type: 'plus' },
      created_at: new Date(Date.now() - 4 * 60 * 60 * 1000).toISOString()
    },
    {
      id: 904,
      group_id: 1,
      account_id: 1,
      platform: 'anthropic',
      model_id: 'claude-sonnet-4-5',
      reasoning_effort: 'medium',
      svg_content: buildPelicanSvg('#d4d4d8', '#18181b', 'CLAUDE-PRO-01'),
      screenshot_data_url: '',
      disable: false,
      reason: '矢量线条干净，鹈鹕姿态自然，骑行动作清晰，评估通过。',
      status: 'success',
      duration_ms: 11800,
      input_tokens: 52,
      output_tokens: 1620,
      total_tokens: 1672,
      account_name: 'Anthropic-OAuth-01',
      account_email: 'claude-pro@anthropic.demo',
      account_usage: null,
      created_at: new Date(Date.now() - 50 * 60 * 1000).toISOString()
    }
  ]

  const publicSettings = {
    site_name: 'Sub2API',
    site_subtitle: 'Monochrome DSH UI Preview',
    site_logo: '/logo.svg',
    version: '0.2.32-preview',
    registration_enabled: true,
    email_verify_enabled: false,
    promo_code_enabled: true,
    password_reset_enabled: true,
    turnstile_enabled: false,
    tencent_captcha_enabled: false,
    aliyun_captcha_enabled: false,
    linuxdo_oauth_enabled: false,
    dingtalk_oauth_enabled: false,
    wechat_oauth_enabled: false,
    oidc_oauth_enabled: false,
    github_oauth_enabled: false,
    google_oauth_enabled: false,
    passkey_enabled: false,
    backend_mode_enabled: false,
    model_plaza_enabled: true,
    subscription_enabled: true,
    payment_enabled: false,
    compact_home_enabled: false,
    custom_menu_items: []
  }

  const paginate = <T>(items: T[], url: URL) => {
    const page = Math.max(1, Number(url.searchParams.get('page') || 1))
    const pageSize = Math.max(1, Number(url.searchParams.get('page_size') || 20))
    const start = (page - 1) * pageSize
    const sliced = items.slice(start, start + pageSize)
    return {
      items: sliced,
      total: items.length,
      page,
      page_size: pageSize,
      pages: Math.max(1, Math.ceil(items.length / pageSize))
    }
  }

  const middleware: Connect.NextHandleFunction = async (req, res, next) => {
    const rawUrl = req.url || '/'
    if (!rawUrl.startsWith('/api/') && !rawUrl.startsWith('/setup')) {
      return next()
    }

    const url = new URL(rawUrl, 'http://127.0.0.1')
    const pathname = url.pathname
    const method = (req.method || 'GET').toUpperCase()

    // Setup status
    if (pathname === '/setup/status') {
      return sendJson(res, { needs_setup: false, step: 'completed' })
    }

    // Public settings
    if (pathname === '/api/v1/settings/public') {
      return sendJson(res, publicSettings)
    }

    // Auth: login / register (accept ANY credentials)
    if ((pathname === '/api/v1/auth/login' || pathname === '/api/v1/auth/register') && method === 'POST') {
      const body = await readBody(req)
      const rawEmail = String(body.email || '').trim()
      const email = rawEmail || 'admin@demo.local'
      const username = String(body.username || email.split('@')[0] || 'Admin Preview')
      currentUser = {
        ...currentUser,
        email,
        username,
        role: 'admin'
      }
      return sendJson(res, {
        access_token: 'mock-preview-access-token',
        refresh_token: 'mock-preview-refresh-token',
        expires_in: 86400,
        token_type: 'Bearer',
        user: currentUser
      })
    }

    if (pathname === '/api/v1/auth/logout') {
      return sendJson(res, { ok: true })
    }

    if (pathname === '/api/v1/auth/me' || pathname === '/api/v1/user/profile') {
      return sendJson(res, currentUser)
    }

    // Announcements & subscriptions & compliance & version
    if (pathname === '/api/v1/announcements' || pathname === '/api/v1/announcements/unread') {
      return sendJson(res, [])
    }
    if (pathname === '/api/v1/usage/dashboard/api-keys-usage') {
      const stats: Record<string, { today_actual_cost: number; total_actual_cost: number }> = {}
      for (const k of mockKeys) {
        stats[String(k.id)] = {
          today_actual_cost: k.today_cost,
          total_actual_cost: k.total_cost
        }
      }
      return sendJson(res, { stats })
    }
    if (pathname === '/api/v1/subscriptions/active' || pathname === '/api/v1/subscriptions') {
      return sendJson(res, [])
    }
    if (pathname === '/api/v1/admin/compliance/status') {
      return sendJson(res, { required: false, acknowledged: true })
    }
    if (pathname === '/api/v1/admin/system/version') {
      return sendJson(res, { current_version: '0.2.32-preview', latest_version: '0.2.32-preview', has_update: false, build_type: 'preview' })
    }

    // User API Keys CRUD
    if (pathname === '/api/v1/keys' && method === 'GET') {
      const search = (url.searchParams.get('search') || '').toLowerCase()
      const status = url.searchParams.get('status') || ''
      let list = [...mockKeys]
      if (search) list = list.filter((k) => k.name.toLowerCase().includes(search) || k.key.toLowerCase().includes(search))
      if (status) list = list.filter((k) => k.status === status)
      return sendJson(res, paginate(list, url))
    }
    if (pathname === '/api/v1/keys' && method === 'POST') {
      const body = await readBody(req)
      const group = mockGroups.find((g) => g.id === Number(body.group_id)) || mockGroups[0]
      const created = {
        id: Date.now(),
        user_id: currentUser.id,
        key: `sk-sub2api-preview-${Math.random().toString(36).slice(2, 14)}`,
        name: body.name || 'New Preview Key',
        group_id: group.id,
        group,
        status: 'active',
        quota: Number(body.quota || 0),
        quota_used: 0,
        today_cost: 0,
        total_cost: 0,
        last_used_at: nowIso,
        created_at: nowIso,
        updated_at: nowIso
      }
      mockKeys = [created, ...mockKeys]
      return sendJson(res, created)
    }

    // Groups
    if (pathname === '/api/v1/groups/available' || pathname === '/api/v1/admin/groups/all') {
      return sendJson(res, mockGroups)
    }
    if (pathname === '/api/v1/admin/groups' && method === 'GET') {
      return sendJson(res, paginate(mockGroups, url))
    }

    // Users & Accounts & Proxies
    if (pathname === '/api/v1/admin/users' && method === 'GET') {
      return sendJson(res, paginate(mockUsers, url))
    }
    if (pathname === '/api/v1/admin/accounts' && method === 'GET') {
      return sendJson(res, paginate(mockAccounts, url))
    }
    if (pathname === '/api/v1/admin/proxies' && method === 'GET') {
      return sendJson(res, paginate(mockProxies, url))
    }

    // Usage & Dashboard stats
    if (pathname === '/api/v1/usage/dashboard/stats') {
      return sendJson(res, {
        total_api_keys: mockKeys.length,
        active_api_keys: mockKeys.filter((k) => k.status === 'active').length,
        total_requests: 12480,
        total_input_tokens: 9420000,
        total_output_tokens: 3180000,
        total_cache_creation_tokens: 420000,
        total_cache_read_tokens: 2850000,
        total_tokens: 15870000,
        total_cost: 142.85,
        total_actual_cost: 137.22,
        today_requests: 642,
        today_input_tokens: 512000,
        today_output_tokens: 184000,
        today_cache_creation_tokens: 24000,
        today_cache_read_tokens: 196000,
        today_tokens: 916000,
        today_cost: 16.4,
        today_actual_cost: 15.35,
        average_duration_ms: 1120,
        rpm: 14.2,
        tpm: 18450
      })
    }

    if (pathname === '/api/v1/admin/dashboard/stats') {
      return sendJson(res, {
        total_users: mockUsers.length,
        today_new_users: 1,
        active_users: 3,
        total_api_keys: mockKeys.length,
        active_api_keys: 3,
        total_accounts: mockAccounts.length,
        normal_accounts: 3,
        error_accounts: 0,
        ratelimit_accounts: 0,
        overload_accounts: 0,
        total_requests: 48920,
        total_input_tokens: 38200000,
        total_output_tokens: 12900000,
        total_cache_creation_tokens: 1650000,
        total_cache_read_tokens: 9400000,
        total_tokens: 62150000,
        total_cost: 612.4,
        total_actual_cost: 548.9,
        today_requests: 2840,
        today_tokens: 3420000,
        today_cost: 42.15,
        today_actual_cost: 38.6,
        average_duration_ms: 980,
        rpm: 46.8,
        tpm: 62400
      })
    }

    if (pathname.endsWith('/dashboard/trend')) {
      const trend = buildTrend(7)
      return sendJson(res, {
        trend,
        start_date: trend[0].date,
        end_date: trend[trend.length - 1].date,
        granularity: 'day'
      })
    }

    if (pathname.endsWith('/dashboard/models')) {
      return sendJson(res, {
        models: [
          { model: 'claude-sonnet-4-5', requests: 5820, input_tokens: 4200000, output_tokens: 1560000, total_tokens: 5760000, cost: 68.4, actual_cost: 62.1 },
          { model: 'gpt-5.2', requests: 4120, input_tokens: 3100000, output_tokens: 1120000, total_tokens: 4220000, cost: 49.2, actual_cost: 45.8 },
          { model: 'gemini-2.5-pro', requests: 2540, input_tokens: 2120000, output_tokens: 500000, total_tokens: 2620000, cost: 25.25, actual_cost: 21.4 }
        ],
        start_date: buildTrend(7)[0].date,
        end_date: buildTrend(7)[6].date
      })
    }

    if (pathname === '/api/v1/usage' || pathname === '/api/v1/admin/usage') {
      return sendJson(res, paginate(mockUsageLogs, url))
    }

    if (pathname === '/api/v1/usage/stats' || pathname === '/api/v1/admin/usage/stats') {
      return sendJson(res, {
        total_requests: mockUsageLogs.length,
        total_input_tokens: 46800,
        total_output_tokens: 17280,
        total_cache_tokens: 15840,
        total_tokens: 79920,
        total_cost: 1.48,
        total_actual_cost: 1.33,
        average_duration_ms: 1240
      })
    }

    // Redeem
    if (pathname === '/api/v1/redeem/history') {
      return sendJson(res, paginate([
        { id: 1, code: 'DEMO-MONOCHROME-2026', type: 'balance', value: 50, used_at: nowIso, notes: 'Preview Welcome Bonus' },
        { id: 2, code: 'DEMO-CONCURRENCY-10', type: 'concurrency', value: 10, used_at: '2026-03-10T10:00:00Z', notes: '' }
      ], url))
    }
    if (pathname === '/api/v1/redeem' && method === 'POST') {
      currentUser.balance = Number((currentUser.balance + 25).toFixed(2))
      return sendJson(res, {
        message: '预览兑换成功（Mock）',
        type: 'balance',
        value: 25,
        new_balance: currentUser.balance
      })
    }

    // Pelican Showcase & Admin Config Mock
    if (pathname === '/api/v1/pelican-showcase' && method === 'GET') {
      const groups = mockGroups
        .filter((g) => pelicanGroupConfigs[g.id]?.enabled || pelicanResults.some((r) => r.group_id === g.id))
        .map((g) => {
          const items = pelicanResults.filter((r) => r.group_id === g.id)
          return {
            group_id: g.id,
            group_name: g.name,
            platform: g.platform,
            enabled: Boolean(pelicanGroupConfigs[g.id]?.enabled),
            item_count: items.length,
            last_updated_at: items[0]?.created_at,
            items
          }
        })
      return sendJson(res, {
        retention_per_group: pelicanJudgeConfig.retention_per_group,
        retention_days: pelicanJudgeConfig.retention_days,
        is_admin: true,
        groups
      })
    }
    if (pathname === '/api/v1/admin/pelican/config' && method === 'GET') {
      return sendJson(res, pelicanJudgeConfig)
    }
    if (pathname === '/api/v1/admin/pelican/config' && method === 'PUT') {
      const body = await readBody(req)
      pelicanJudgeConfig = {
        ...pelicanJudgeConfig,
        ...body,
        api_key_configured: pelicanJudgeConfig.api_key_configured || Boolean(body.api_key)
      }
      return sendJson(res, pelicanJudgeConfig)
    }
    if (pathname === '/api/v1/admin/pelican/groups' && method === 'GET') {
      return sendJson(res, Object.values(pelicanGroupConfigs))
    }
    const pelicanGroupMatch = pathname.match(/^\/api\/v1\/admin\/pelican\/groups\/(\d+)$/)
    if (pelicanGroupMatch) {
      const gid = Number(pelicanGroupMatch[1])
      if (method === 'GET') {
        return sendJson(
          res,
          pelicanGroupConfigs[gid] || {
            group_id: gid,
            enabled: false,
            interval_minutes: 120,
            jitter_percent: 20,
            sample_count: 2,
            model_id: '',
            reasoning_effort: ''
          }
        )
      }
      if (method === 'PUT') {
        const body = await readBody(req)
        pelicanGroupConfigs[gid] = {
          ...(pelicanGroupConfigs[gid] || { group_id: gid }),
          ...body,
          group_id: gid
        }
        return sendJson(res, pelicanGroupConfigs[gid])
      }
    }
    const pelicanRunMatch = pathname.match(/^\/api\/v1\/admin\/pelican\/groups\/(\d+)\/run$/)
    if (pelicanRunMatch && method === 'POST') {
      const gid = Number(pelicanRunMatch[1])
      const grp = mockGroups.find((g) => g.id === gid) || mockGroups[0]
      const created = {
        id: Date.now(),
        group_id: gid,
        account_id: 2,
        platform: grp.platform,
        model_id: pelicanGroupConfigs[gid]?.model_id || 'gpt-5.2-codex',
        reasoning_effort: pelicanGroupConfigs[gid]?.reasoning_effort || 'low',
        svg_content: buildPelicanSvg('#fafafa', '#18181b', `LIVE-${String(Date.now()).slice(-4)}`),
        screenshot_data_url: '',
        disable: false,
        reason: '实时抽测通过：鹈鹕骑自行车构图清晰，元素完整。',
        status: 'success',
        duration_ms: 9400,
        input_tokens: 48,
        output_tokens: 1790,
        total_tokens: 1838,
        account_name: 'OpenAI-Codex-Live',
        account_email: 'live-sample@openai-oauth.demo',
        account_usage: { codex_5h_used_percent: 31.2, codex_7d_used_percent: 44.5, plan_type: 'pro' },
        created_at: new Date().toISOString()
      }
      pelicanResults = [created, ...pelicanResults]
      return sendJson(res, { group_id: gid, count: 1, items: [created] })
    }

    // Admin settings
    if (pathname === '/api/v1/admin/settings') {
      return sendJson(res, publicSettings)
    }

    // Generic fallback so any other page loads cleanly without 500s
    if (method === 'GET') {
      return sendJson(res, paginate([], url))
    }
    return sendJson(res, { ok: true })
  }

  return {
    name: 'neo-frontend-preview-mock',
    apply: 'serve',
    configureServer(server) {
      server.middlewares.use(middleware)
    }
  }
}
