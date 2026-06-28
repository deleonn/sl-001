import { describe, it, expect } from 'vitest'
import { render, screen } from '@testing-library/react'
import Display from './Display'

describe('Display', () => {
  it('shows the current display value', () => {
    render(<Display display="42" previousResult="" error={null} />)
    expect(screen.getByText('42')).toBeInTheDocument()
  })

  it('shows the previous result above the main display', () => {
    render(<Display display="15" previousResult="10 + 5" error={null} />)
    expect(screen.getByText('10 + 5')).toBeInTheDocument()
  })

  it('shows an error message when present', () => {
    render(<Display display="" previousResult="" error="division by zero" />)
    expect(screen.getByText('division by zero')).toBeInTheDocument()
  })

  it('prefers showing error over display value', () => {
    render(<Display display="42" previousResult="" error="invalid input" />)
    expect(screen.getByText('invalid input')).toBeInTheDocument()
    expect(screen.queryByText('42')).not.toBeInTheDocument()
  })

  it('shows "0" when display is empty and no error', () => {
    render(<Display display="" previousResult="" error={null} />)
    expect(screen.getByText('0')).toBeInTheDocument()
  })

  it('is responsive with max-width styling', () => {
    const { container } = render(<Display display="100" previousResult="" error={null} />)
    const displayEl = container.firstChild as HTMLElement
    expect(displayEl).toHaveClass('w-full')
  })
})
