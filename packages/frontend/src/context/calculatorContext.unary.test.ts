import { describe, it, expect, vi, beforeEach } from 'vitest'
import { renderHook, act } from '@testing-library/react'

vi.mock('../services/calculatorApi', () => ({
  calculate: vi.fn(),
  healthCheck: vi.fn().mockResolvedValue(true),
}))

const { calculate } = await import('../services/calculatorApi')
const useCalc = (await import('./calculatorContext')).default

describe('useCalculator unary operations', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    ;(calculate as ReturnType<typeof vi.fn>).mockResolvedValue({
      result: 6.48,
      operation: 'sqrt',
      operands: [42],
    })
  })

  it('sqrt triggers API call when operator is pressed', async () => {
    const { result } = renderHook(() => useCalc())

    // Type 4, 2
    act(() => {
      result.current.inputDigit('4')
      result.current.inputDigit('2')
    })

    expect(result.current.state.display).toBe('42')

    // Press sqrt
    await act(async () => {
      await result.current.inputOperator('sqrt')
    })

    // API should have been called
    expect(calculate).toHaveBeenCalledWith({
      operation: 'sqrt',
      operands: [42],
    })
  })

  it('percentage divides by 100 locally without API call', async () => {
    const { result } = renderHook(() => useCalc())

    // Type 5, 0
    act(() => {
      result.current.inputDigit('5')
      result.current.inputDigit('0')
    })

    expect(result.current.state.display).toBe('50')

    // Press % — should compute 50/100 = 0.5 locally
    act(() => {
      result.current.inputOperator('percentage')
    })

    expect(result.current.state.display).toBe('0.5')
    expect(calculate).not.toHaveBeenCalled()
  })
})
