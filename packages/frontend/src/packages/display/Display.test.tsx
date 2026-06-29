import { describe, it, expect } from 'vitest'
import { render, screen } from '@testing-library/react'
import Display from './Display'
import type { DisplayProps } from './types'

function renderDisplay(props: Partial<DisplayProps>) {
  const defaultProps: DisplayProps = {
    display: '0',
    previousResult: '',
    error: null,
    ...props,
  }
  return render(<Display {...defaultProps} />)
}

describe('Display', () => {
  it('renders the current display value', () => {
    renderDisplay({ display: '42' })
    expect(screen.getByText('42')).toBeInTheDocument()
  })

  it('renders previous result above display', () => {
    renderDisplay({ display: '5', previousResult: '10 + ' })
    expect(screen.getByText(/10/)).toBeInTheDocument()
    expect(screen.getByText('5')).toBeInTheDocument()
  })

  it('does not render previous result when empty', () => {
    const { container } = renderDisplay({ display: '5', previousResult: '' })
    // When previousResult is empty, only the value div should be present inside the display container.
    const displayContainer = container.querySelector('div.bg-\\[var\\(--calc-display\\)\\]')
    const children = displayContainer?.querySelectorAll(':scope > *')
    expect(children?.length).toBe(1)
  })

  it('renders error message when present', () => {
    renderDisplay({ display: '', error: 'division by zero' })
    expect(screen.getByText('division by zero')).toBeInTheDocument()
  })

  it('error takes priority over display value', () => {
    renderDisplay({ display: '42', error: 'overflow' })
    expect(screen.getByText('overflow')).toBeInTheDocument()
    expect(screen.queryByText('42')).not.toBeInTheDocument()
  })

  it('shows "0" when display is empty', () => {
    renderDisplay({ display: '' })
    expect(screen.getByText('0')).toBeInTheDocument()
  })

  it('applies responsive font sizes for long values', () => {
    const { container } = renderDisplay({ display: '123456789012345' })
    const textEl = container.querySelector('div.font-bold')
    expect(textEl?.classList.contains('text-2xl')).toBe(true)
  })
})
