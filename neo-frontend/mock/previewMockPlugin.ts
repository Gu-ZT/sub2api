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
