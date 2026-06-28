import { describe, it, expect, vi } from 'vitest'
import { render } from '@testing-library/react'
import App from './App'
import useCalculator, { SINGLE_OPERAND_OPS } from './context/calculatorContext'

vi.mock('./context/calculatorContext', async (importOriginal) => {
  const actual = await importOriginal<typeof import('./context/calculatorContext')>()
  return {
    ...actual,
    default: vi.fn(),
  }
})

describe('App snapshots', () => {
  describe('basic state', () => {
    it('renders calculator with initial state', () => {
      ;(useCalculator as ReturnType<typeof vi.fn>).mockReturnValue({
        state: {
          display: '0',
          operand1: '',
          operand2: '',
          operation: null,
          previousResult: '',
          waitingForOperand2: false,
          error: null,
        },
        inputDigit: vi.fn(),
        inputDecimal: vi.fn(),
        inputOperator: vi.fn(),
        inputClear: vi.fn(),
        calculateResult: vi.fn(),
      })

      const { container } = render(<App />)
      expect(container.firstChild).toMatchSnapshot()
    })

    it('renders with a number displayed', () => {
      ;(useCalculator as ReturnType<typeof vi.fn>).mockReturnValue({
        state: {
          display: '42',
          operand1: '',
          operand2: '',
          operation: null,
          previousResult: '',
          waitingForOperand2: false,
          error: null,
        },
        inputDigit: vi.fn(),
        inputDecimal: vi.fn(),
        inputOperator: vi.fn(),
        inputClear: vi.fn(),
        calculateResult: vi.fn(),
      })

      const { container } = render(<App />)
      expect(container.firstChild).toMatchSnapshot()
    })

    it('renders with an expression in progress', () => {
      ;(useCalculator as ReturnType<typeof vi.fn>).mockReturnValue({
        state: {
          display: '5',
          operand1: '10',
          operand2: '',
          operation: 'add',
          previousResult: '',
          waitingForOperand2: true,
          error: null,
        },
        inputDigit: vi.fn(),
        inputDecimal: vi.fn(),
        inputOperator: vi.fn(),
        inputClear: vi.fn(),
        calculateResult: vi.fn(),
      })

      const { container } = render(<App />)
      expect(container.firstChild).toMatchSnapshot()
    })

    it('renders with an error', () => {
      ;(useCalculator as ReturnType<typeof vi.fn>).mockReturnValue({
        state: {
          display: '',
          operand1: '',
          operand2: '',
          operation: null,
          previousResult: '',
          waitingForOperand2: false,
          error: 'division by zero',
        },
        inputDigit: vi.fn(),
        inputDecimal: vi.fn(),
        inputOperator: vi.fn(),
        inputClear: vi.fn(),
        calculateResult: vi.fn(),
      })

      const { container } = render(<App />)
      expect(container.firstChild).toMatchSnapshot()
    })

    it('renders with a result displayed', () => {
      ;(useCalculator as ReturnType<typeof vi.fn>).mockReturnValue({
        state: {
          display: '15',
          operand1: '',
          operand2: '',
          operation: null,
          previousResult: '15',
          waitingForOperand2: false,
          error: null,
        },
        inputDigit: vi.fn(),
        inputDecimal: vi.fn(),
        inputOperator: vi.fn(),
        inputClear: vi.fn(),
        calculateResult: vi.fn(),
      })

      const { container } = render(<App />)
      expect(container.firstChild).toMatchSnapshot()
    })
  })

  describe('SINGLE_OPERAND_OPS', () => {
    it('includes sqrt only', () => {
      expect(SINGLE_OPERAND_OPS.has('sqrt')).toBe(true)
      expect(SINGLE_OPERAND_OPS.has('percentage')).toBe(false)
    })

    it('excludes binary operations', () => {
      expect(SINGLE_OPERAND_OPS.has('add')).toBe(false)
      expect(SINGLE_OPERAND_OPS.has('subtract')).toBe(false)
      expect(SINGLE_OPERAND_OPS.has('multiply')).toBe(false)
      expect(SINGLE_OPERAND_OPS.has('divide')).toBe(false)
      expect(SINGLE_OPERAND_OPS.has('power')).toBe(false)
    })
  })
})
