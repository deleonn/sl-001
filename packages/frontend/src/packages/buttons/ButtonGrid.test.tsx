import { describe, it, expect, vi } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import ButtonGrid from './ButtonGrid'
import type { ButtonGridProps } from './types'

function renderButtonGrid(overrides?: Partial<ButtonGridProps>) {
  const handlers: ButtonGridProps = {
    onDigit: vi.fn(),
    onDecimal: vi.fn(),
    onOperator: vi.fn(),
    onEquals: vi.fn(),
    onClear: vi.fn(),
    ...overrides,
  }
  return { ...render(<ButtonGrid {...handlers} />), handlers }
}

describe('ButtonGrid', () => {
  it('renders all number buttons 0-9', () => {
    renderButtonGrid()
    for (let i = 0; i <= 9; i++) {
      expect(screen.getByLabelText(String(i))).toBeInTheDocument()
    }
  })

  it('renders operator buttons', () => {
    renderButtonGrid()
    expect(screen.getByLabelText('+')).toBeInTheDocument()
    expect(screen.getByLabelText('-')).toBeInTheDocument()
    expect(screen.getByLabelText('*')).toBeInTheDocument()
    expect(screen.getByLabelText('/')).toBeInTheDocument()
  })

  it('renders special operation buttons', () => {
    renderButtonGrid()
    expect(screen.getByLabelText('Square root')).toBeInTheDocument()
    expect(screen.getByLabelText('%')).toBeInTheDocument()
  })

  it('renders clear button', () => {
    renderButtonGrid()
    expect(screen.getByLabelText('Clear')).toBeInTheDocument()
  })

  it('renders decimal button', () => {
    renderButtonGrid()
    expect(screen.getByLabelText('Decimal point')).toBeInTheDocument()
  })

  it('calls onDigit when a number button is clicked', () => {
    const { handlers } = renderButtonGrid()
    fireEvent.click(screen.getByLabelText('5'))
    expect(handlers.onDigit).toHaveBeenCalledWith('5')
  })

  it('calls onDecimal when decimal button is clicked', () => {
    const { handlers } = renderButtonGrid()
    fireEvent.click(screen.getByLabelText('Decimal point'))
    expect(handlers.onDecimal).toHaveBeenCalled()
  })

  it('calls onOperator when an operator is clicked', () => {
    const { handlers } = renderButtonGrid()
    fireEvent.click(screen.getByLabelText('+'))
    expect(handlers.onOperator).toHaveBeenCalledWith('add')
  })

  it('calls onEquals when equals button is clicked', () => {
    const { handlers } = renderButtonGrid()
    fireEvent.click(screen.getByLabelText('Equals'))
    expect(handlers.onEquals).toHaveBeenCalled()
  })

  it('calls onClear when clear button is clicked', () => {
    const { handlers } = renderButtonGrid()
    fireEvent.click(screen.getByLabelText('Clear'))
    expect(handlers.onClear).toHaveBeenCalled()
  })

  it('calls onDigit with "-" for negative button', () => {
    const { handlers } = renderButtonGrid()
    fireEvent.click(screen.getByLabelText('Negative'))
    expect(handlers.onDigit).toHaveBeenCalledWith('-')
  })

  it('calls onOperator with "sqrt" for square root button', () => {
    const { handlers } = renderButtonGrid()
    fireEvent.click(screen.getByLabelText('Square root'))
    expect(handlers.onOperator).toHaveBeenCalledWith('sqrt')
  })

  it('calls onOperator with "percentage" for percent button', () => {
    const { handlers } = renderButtonGrid()
    fireEvent.click(screen.getByLabelText('%'))
    expect(handlers.onOperator).toHaveBeenCalledWith('percentage')
  })
})
