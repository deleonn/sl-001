import { describe, it, expect, vi } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import ButtonGrid from './ButtonGrid'

describe('ButtonGrid', () => {
  const mockHandlers = {
    onDigit: vi.fn(),
    onDecimal: vi.fn(),
    onOperator: vi.fn(),
    onEquals: vi.fn(),
    onClear: vi.fn(),
  }

  it('renders all number buttons 0-9', () => {
    render(<ButtonGrid {...mockHandlers} />)
    for (let i = 0; i <= 9; i++) {
      expect(screen.getByLabelText(String(i))).toBeInTheDocument()
    }
  })

  it('renders operator buttons', () => {
    render(<ButtonGrid {...mockHandlers} />)
    expect(screen.getByLabelText('+')).toBeInTheDocument()
    expect(screen.getByLabelText('-')).toBeInTheDocument()
    expect(screen.getByLabelText('*')).toBeInTheDocument()
    expect(screen.getByLabelText('/')).toBeInTheDocument()
  })

  it('renders special operation buttons', () => {
    render(<ButtonGrid {...mockHandlers} />)
    expect(screen.getByLabelText('Square root')).toBeInTheDocument()
    expect(screen.getByLabelText('%')).toBeInTheDocument()
  })

  it('calls onDigit when a number button is clicked', () => {
    render(<ButtonGrid {...mockHandlers} />)
    fireEvent.click(screen.getByLabelText('5'))
    expect(mockHandlers.onDigit).toHaveBeenCalledWith('5')
  })

  it('calls onDecimal when decimal button is clicked', () => {
    render(<ButtonGrid {...mockHandlers} />)
    fireEvent.click(screen.getByLabelText('Decimal point'))
    expect(mockHandlers.onDecimal).toHaveBeenCalled()
  })

  it('calls onOperator when an operator is clicked', () => {
    render(<ButtonGrid {...mockHandlers} />)
    fireEvent.click(screen.getByLabelText('+'))
    expect(mockHandlers.onOperator).toHaveBeenCalledWith('add')
  })

  it('calls onEquals when equals button is clicked', () => {
    render(<ButtonGrid {...mockHandlers} />)
    fireEvent.click(screen.getByLabelText('Equals'))
    expect(mockHandlers.onEquals).toHaveBeenCalled()
  })

  it('calls onClear when clear button is clicked', () => {
    render(<ButtonGrid {...mockHandlers} />)
    fireEvent.click(screen.getByLabelText('Clear'))
    expect(mockHandlers.onClear).toHaveBeenCalled()
  })
})
