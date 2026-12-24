import { describe, expect, it } from 'vitest'
import {
  buildShadowsocksPlainUrl,
  buildShadowsocksUrl,
  isSupportedShadowsocksCipher,
  parseShadowsocksUrl
} from '../shadowsocksUrl'

describe('shadowsocksUrl', () => {
  it('parses plaintext ss:// URL with remark and special characters', () => {
    const parsed = parseShadowsocksUrl(
      'ss://AES-256-GCM:p%40ss%3A123@proxy.example.com:8388#HK%20Node%2001'
    )
    expect(parsed).toEqual({
      protocol: 'ss',
      host: 'proxy.example.com',
      port: 8388,
      username: 'aes-256-gcm',
      password: 'p@ss:123',
      name: 'HK Node 01'
    })
  })

  it('parses SIP002 Base64URL userinfo with IPv6 host', () => {
    const userinfo = btoa('chacha20-ietf-poly1305:my:secret')
      .replace(/\+/g, '-')
      .replace(/\//g, '_')
      .replace(/=+$/, '')
    const parsed = parseShadowsocksUrl(`ss://${userinfo}@[2001:db8::1]:8388/#v6node`)
    expect(parsed).toEqual({
      protocol: 'ss',
      host: '2001:db8::1',
      port: 8388,
      username: 'chacha20-ietf-poly1305',
      password: 'my:secret',
      name: 'v6node'
    })
  })

  it('parses legacy full Base64 ss:// URL', () => {
    const encoded = btoa('aes-128-gcm:legacyPass@192.168.1.10:8388')
      .replace(/\+/g, '-')
      .replace(/\//g, '_')
      .replace(/=+$/, '')
    const parsed = parseShadowsocksUrl(`ss://${encoded}#Legacy`)
    expect(parsed).toEqual({
      protocol: 'ss',
      host: '192.168.1.10',
      port: 8388,
      username: 'aes-128-gcm',
      password: 'legacyPass',
      name: 'Legacy'
    })
  })

  it('supports none cipher without password', () => {
    expect(parseShadowsocksUrl('ss://none@127.0.0.1:8388')).toEqual({
      protocol: 'ss',
      host: '127.0.0.1',
      port: 8388,
      username: 'none',
      password: ''
    })
  })

  it('validates SS-2022 PSK length and multi-user keys', () => {
    const psk16 = btoa(String.fromCharCode(...new Uint8Array(16).fill(1)))
    const psk32 = btoa(String.fromCharCode(...new Uint8Array(32).fill(2)))

    expect(parseShadowsocksUrl(`ss://2022-blake3-aes-128-gcm:${psk16}@1.2.3.4:8388`)).toBeTruthy()
    expect(
      parseShadowsocksUrl(`ss://2022-blake3-aes-256-gcm:${psk32}:${psk32}@1.2.3.4:8388`)
    ).toBeTruthy()
    // Wrong key length for 256-bit cipher
    expect(parseShadowsocksUrl(`ss://2022-blake3-aes-256-gcm:${psk16}@1.2.3.4:8388`)).toBeNull()
    // Multi-user is unsupported on 2022-blake3-chacha20-poly1305
    expect(
      parseShadowsocksUrl(`ss://2022-blake3-chacha20-poly1305:${psk32}:${psk32}@1.2.3.4:8388`)
    ).toBeNull()
  })

  it('rejects SIP003 plugins, unsupported ciphers, and missing passwords', () => {
    expect(parseShadowsocksUrl('ss://aes-256-gcm:pass@1.2.3.4:8388/?plugin=obfs-local')).toBeNull()
    expect(parseShadowsocksUrl('ss://invalid-cipher:pass@1.2.3.4:8388')).toBeNull()
    expect(parseShadowsocksUrl('ss://aes-256-gcm:@1.2.3.4:8388')).toBeNull()
    expect(isSupportedShadowsocksCipher('aes-256-gcm')).toBe(true)
    expect(isSupportedShadowsocksCipher('unknown')).toBe(false)
  })

  it('builds SIP002 and plaintext URLs cleanly including IPv6 hosts', () => {
    const sip002 = buildShadowsocksUrl({
      host: '2001:db8::1',
      port: 8388,
      username: 'aes-256-gcm',
      password: 'secret'
    })
    expect(parseShadowsocksUrl(sip002)).toEqual({
      protocol: 'ss',
      host: '2001:db8::1',
      port: 8388,
      username: 'aes-256-gcm',
      password: 'secret'
    })
    expect(
      buildShadowsocksPlainUrl({
        host: '2001:db8::1',
        port: 8388,
        username: 'aes-256-gcm',
        password: 'p@ss'
      })
    ).toBe('ss://aes-256-gcm:p%40ss@[2001:db8::1]:8388')
  })
})
