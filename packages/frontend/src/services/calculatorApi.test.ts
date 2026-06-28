import { describe, it, expect, vi } from 'vitest'
import { calculate, healthCheck } from './calculatorApi'
import type { CalculateResponse, ErrorResponse } from '../types/calculator'

const mockFetch = vi.fn()
vi.stubGlobal('fetch', mockFetch)

describe('calculatorApi', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('calculate', () => {
    it('sends a POST request to the correct endpoint', async () => {
      mockFetch.mockResolvedValueOnce({
        ok: true,
        json: async () => ({ result: 15, operation: 'add', operands: [10, 5] }),
      })

      await calculate({ operation: 'add', operands: [10, 5] })

      expect(mockFetch).toHaveBeenCalledWith('/api/v1/calculate', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ operation: 'add', operands: [10, 5], precision: 2 }),
      })
    })

    it('sends with custom precision when provided', async () => {
      mockFetch.mockResolvedValueOnce({
        ok: true,
        json: async () => ({ result: 0.3333, operation: 'divide', operands: [1, 3] }),
      })

      await calculate({ operation: 'divide', operands: [1, 3], precision: 4 })

      expect(mockFetch).toHaveBeenCalledWith('/api/v1/calculate', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ operation: 'divide', operands: [1, 3], precision: 4 }),
      })
    })

    it('returns the response data on success', async () => {
      const expected: CalculateResponse = { result: 1024, operation: 'power', operands: [2, 10] }
      mockFetch.mockResolvedValueOnce({
        ok: true,
        json: async () => expected,
      })

      const result = await calculate({ operation: 'power', operands: [2, 10] })

      expect(result).toEqual(expected)
    })

    it('rejects on error response', async () => {
      const errorResp: ErrorResponse = { error: 'division by zero', code: 'DIVISION_BY_ZERO' }
      mockFetch.mockResolvedValueOnce({
        ok: false,
        status: 400,
        json: async () => errorResp,
      })

      await expect(calculate({ operation: 'divide', operands: [10, 0] })).rejects.toThrow('division by zero')
    })

    it('rejects on network error', async () => {
      mockFetch.mockRejectedValueOnce(new Error('Network error'))

      await expect(calculate({ operation: 'add', operands: [1, 2] })).rejects.toThrow('Network error')
    })
  })

  describe('healthCheck', () => {
    it('returns true on success', async () => {
      mockFetch.mockResolvedValueOnce({
        ok: true,
        json: async () => ({ status: 'ok' }),
      })

      const result = await healthCheck()

      expect(result).toBe(true)
    })

    it('returns false on failure', async () => {
      mockFetch.mockResolvedValueOnce({
        ok: false,
        status: 503,
      })

      const result = await healthCheck()

      expect(result).toBe(false)
    })
  })
})
