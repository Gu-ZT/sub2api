export const SHADOWSOCKS_CIPHERS = [
  // AEAD
  'aes-256-gcm',
  'aes-128-gcm',
  'aes-192-gcm',
  'chacha20-ietf-poly1305',
  'xchacha20-ietf-poly1305',
  // Shadowsocks 2022
  '2022-blake3-aes-256-gcm',
  '2022-blake3-aes-128-gcm',
  '2022-blake3-chacha20-poly1305',
  // Legacy stream
  'aes-256-ctr',
  'aes-192-ctr',
  'aes-128-ctr',
  'aes-256-cfb',
  'aes-192-cfb',
  'aes-128-cfb',
  'chacha20-ietf',
  'xchacha20',
  'rc4-md5',
  // Plain
  'none'
] as const

export type ShadowsocksCipher = (typeof SHADOWSOCKS_CIPHERS)[number]

const CIPHER_SET = new Set<string>(SHADOWSOCKS_CIPHERS)

export function isSupportedShadowsocksCipher(method: string): boolean {
  return CIPHER_SET.has(method.trim().toLowerCase())
}

function decodeBase64ToBytes(raw: string): Uint8Array | null {
  const cleaned = raw.trim().replace(/-/g, '+').replace(/_/g, '/')
  if (!cleaned || !/^[A-Za-z0-9+/]+={0,2}$/.test(cleaned)) {
    return null
  }
  const padLen = (4 - (cleaned.length % 4)) % 4
  const padded = cleaned + '='.repeat(padLen)
  try {
    const binary = atob(padded)
    const bytes = new Uint8Array(binary.length)
    for (let i = 0; i < binary.length; i++) {
      bytes[i] = binary.charCodeAt(i)
    }
    return bytes
  } catch {
    return null
  }
}

function decodeBase64ToUtf8(raw: string): string | null {
  const bytes = decodeBase64ToBytes(raw)
  if (!bytes) return null
  try {
    return new TextDecoder('utf-8', { fatal: true }).decode(bytes)
  } catch {
    return null
  }
}

function encodeUtf8ToBase64Url(value: string): string {
  const bytes = new TextEncoder().encode(value)
  let binary = ''
  for (let i = 0; i < bytes.length; i++) {
    binary += String.fromCharCode(bytes[i])
  }
  return btoa(binary).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '')
}

function safeDecodeURIComponent(value: string): string {
  try {
    return decodeURIComponent(value)
  } catch {
    return value
  }
}

export function validateShadowsocksCredentials(method: string, password: string): boolean {
  const normalized = method.trim().toLowerCase()
  if (!CIPHER_SET.has(normalized)) return false
  if (normalized === 'none') return true
  if (!password) return false

  if (normalized.startsWith('2022-blake3-')) {
    const expectedLen = normalized === '2022-blake3-aes-128-gcm' ? 16 : 32
    const segments = password.split(':')
    if (normalized === '2022-blake3-chacha20-poly1305' && segments.length > 1) {
      return false
    }
    for (const seg of segments) {
      if (!seg) return false
      const decoded = decodeBase64ToBytes(seg)
      if (!decoded || decoded.length !== expectedLen) {
        return false
      }
    }
  }
  return true
}

export interface ParsedShadowsocksProxy {
  protocol: 'ss'
  host: string
  port: number
  username: string
  password: string
  name?: string
}

function parseHostPort(hostPort: string): { host: string; port: number } | null {
  const match = hostPort.match(/^(\[[0-9a-f:.]+\]|[^:\[\]]+):(\d+)$/i)
  if (!match) return null
  const [, rawHost, portStr] = match
  const port = parseInt(portStr, 10)
  if (port < 1 || port > 65535) return null
  const host = rawHost.replace(/^\[|\]$/g, '').trim()
  if (!host) return null
  return { host, port }
}

function parseUserInfo(rawUserInfo: string): { method: string; password: string } | null {
  if (!rawUserInfo) return null
  const colonIdx = rawUserInfo.indexOf(':')
  if (colonIdx !== -1) {
    const method = safeDecodeURIComponent(rawUserInfo.slice(0, colonIdx)).trim().toLowerCase()
    const password = safeDecodeURIComponent(rawUserInfo.slice(colonIdx + 1))
    return { method, password }
  }
  if (rawUserInfo.trim().toLowerCase() === 'none') {
    return { method: 'none', password: '' }
  }
  const decoded = decodeBase64ToUtf8(rawUserInfo)
  if (!decoded) return null
  const decodedColon = decoded.indexOf(':')
  if (decodedColon <= 0) return null
  return {
    method: decoded.slice(0, decodedColon).trim().toLowerCase(),
    password: decoded.slice(decodedColon + 1)
  }
}

function hasPluginQuery(query: string): boolean {
  if (!query) return false
  return /(?:^|&)plugin=/i.test(query)
}

export function parseShadowsocksUrl(line: string): ParsedShadowsocksProxy | null {
  const trimmed = line.trim()
  if (!/^ss:\/\//i.test(trimmed)) return null

  let body = trimmed.slice(5)
  let name: string | undefined
  const hashIdx = body.indexOf('#')
  if (hashIdx !== -1) {
    const rawName = body.slice(hashIdx + 1)
    const decodedName = safeDecodeURIComponent(rawName).trim()
    if (decodedName) {
      name = decodedName
    }
    body = body.slice(0, hashIdx)
  }

  let query = ''
  const queryIdx = body.indexOf('?')
  if (queryIdx !== -1) {
    query = body.slice(queryIdx + 1)
    body = body.slice(0, queryIdx)
  }
  if (hasPluginQuery(query)) return null

  body = body.replace(/\/+$/, '')
  if (!body) return null

  // Legacy full Base64 format: ss://base64(method:password@host:port)
  if (!body.includes('@')) {
    const decoded = decodeBase64ToUtf8(body)
    if (!decoded || !decoded.includes('@')) return null
    let innerBody = decoded
    const innerQueryIdx = innerBody.indexOf('?')
    if (innerQueryIdx !== -1) {
      if (hasPluginQuery(innerBody.slice(innerQueryIdx + 1))) return null
      innerBody = innerBody.slice(0, innerQueryIdx)
    }
    body = innerBody.replace(/\/+$/, '')
  }

  const atIdx = body.lastIndexOf('@')
  if (atIdx <= 0) return null

  const rawUserInfo = body.slice(0, atIdx)
  const rawHostPort = body.slice(atIdx + 1).replace(/\/+$/, '')

  const hostPort = parseHostPort(rawHostPort)
  if (!hostPort) return null

  const userInfo = parseUserInfo(rawUserInfo)
  if (!userInfo) return null

  if (!validateShadowsocksCredentials(userInfo.method, userInfo.password)) {
    return null
  }

  return {
    protocol: 'ss',
    host: hostPort.host,
    port: hostPort.port,
    username: userInfo.method,
    password: userInfo.password,
    ...(name ? { name } : {})
  }
}

export function formatProxyHost(host: string): string {
  const trimmed = host.trim()
  if (trimmed.includes(':') && !trimmed.startsWith('[')) {
    return `[${trimmed}]`
  }
  return trimmed
}

export function buildShadowsocksUrl(row: {
  host: string
  port: number
  username?: string | null
  password?: string | null
}): string {
  const method = (row.username || '').trim().toLowerCase()
  const password = row.password || ''
  const encodedUserInfo = encodeUtf8ToBase64Url(`${method}:${password}`)
  return `ss://${encodedUserInfo}@${formatProxyHost(row.host)}:${row.port}`
}

export function buildShadowsocksPlainUrl(row: {
  host: string
  port: number
  username?: string | null
  password?: string | null
}): string {
  const method = (row.username || '').trim().toLowerCase()
  const password = row.password || ''
  const host = formatProxyHost(row.host)
  if (method === 'none' && !password) {
    return `ss://none@${host}:${row.port}`
  }
  return `ss://${encodeURIComponent(method)}:${encodeURIComponent(password)}@${host}:${row.port}`
}
