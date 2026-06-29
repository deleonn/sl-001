import type { Operation } from '../../types/calculator'

export interface ButtonProps {
  label: string
  onClick: () => void
  ariaLabel: string
  variant?: 'default' | 'operator' | 'equals' | 'clear'
}

export interface ButtonGridProps {
  onDigit: (digit: string) => void
  onDecimal: () => void
  onOperator: (op: Operation) => void
  onEquals: () => void
  onClear: () => void
}
