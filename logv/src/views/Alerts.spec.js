import { describe, it, expect, vi } from 'vitest'

vi.mock('@/api/alert', () => ({
  listRules: vi.fn().mockResolvedValue({ code: 0, data: { list: [], total: 0 } }),
  getQuota: vi.fn().mockResolvedValue({ code: 0, data: { enabled: 0, fired24h: 0, failed24h: 0 } }),
  listEvents: vi.fn().mockResolvedValue({ code: 0, data: { list: [], total: 0 } }),
}))

vi.mock('@/api/logs', () => ({
  queryLogClients: vi.fn().mockResolvedValue({ code: 0, data: [] }),
  queryItemsByClient: vi.fn().mockResolvedValue({ code: 0, data: [] }),
}))

describe('Alerts', () => {
  // 说明：慢机器（Windows + 机械盘）首次动态 import Alerts.vue 的 SFC 转换耗时可达 ~18s，
  // 超过 vitest 默认 5s testTimeout（已在未改动的 HEAD 版本复现，属环境性而非代码问题）。
  // 这里显式放宽超时，避免机器性能波动造成误报。
  it('component module exists', async () => {
    const mod = await import('./Alerts.vue')
    expect(mod.default).toBeDefined()
  }, 60000)

  it('has setup function', async () => {
    const mod = await import('./Alerts.vue')
    expect(typeof mod.default).toBe('object')
  }, 60000)
})
