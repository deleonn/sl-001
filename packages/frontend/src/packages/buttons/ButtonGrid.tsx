import type { Operation } from '../../types/calculator'
import type { ButtonProps, ButtonGridProps } from './types'

function Button({ label, onClick, ariaLabel, variant = 'default' }: ButtonProps) {
  const baseClasses =
    'rounded-xl font-semibold text-xl transition-colors duration-150 focus:outline-none focus:ring-2 focus:ring-blue-400 select-none active:scale-95'

  const variantClasses = {
    default: 'bg-[var(--calc-btn)] hover:bg-[var(--calc-btn-hover)] text-[var(--calc-text)]',
    operator: 'bg-[var(--calc-btn-operator)] hover:bg-[var(--calc-btn-operator-hover)] text-white',
    equals: 'bg-[var(--calc-btn-equals)] hover:bg-[var(--calc-btn-equals-hover)] text-white',
    clear: 'bg-[var(--calc-btn-clear)] hover:bg-[var(--calc-btn-clear-hover)] text-white',
  }

  return (
    <button
      className={`${baseClasses} ${variantClasses[variant]}`}
      style={{ aspectRatio: '1', display: 'flex', alignItems: 'center', justifyContent: 'center' }}
      onClick={onClick}
      aria-label={ariaLabel}
    >
      {label}
    </button>
  )
}

const BUTTON_CONFIG: Array<{
  label: string
  onClick: () => void
  ariaLabel: string
  variant?: 'default' | 'operator' | 'equals' | 'clear'
}> = [
  { label: 'C', variant: 'clear' as const },
  { label: '\u00B1', variant: 'operator' as const },
  { label: '%', variant: 'operator' as const },
  { label: '/', variant: 'operator' as const },

  { label: '7' },
  { label: '8' },
  { label: '9' },
  { label: '*', variant: 'operator' as const },

  { label: '4' },
  { label: '5' },
  { label: '6' },
  { label: '-', variant: 'operator' as const },

  { label: '1' },
  { label: '2' },
  { label: '3' },
  { label: '+', variant: 'operator' as const },

  { label: '0' },
  { label: '.' },
  { label: '\u221A', variant: 'operator' as const },
  { label: '=', variant: 'equals' as const },
]

function ButtonGrid({ onDigit, onDecimal, onOperator, onEquals, onClear }: ButtonGridProps) {
  const buttons: Array<ButtonProps & { variant?: 'default' | 'operator' | 'equals' | 'clear' }> = [
    { label: 'C', onClick: onClear, ariaLabel: 'Clear', variant: 'clear' },
    { label: '\u00B1', onClick: () => onDigit('-'), ariaLabel: 'Negative', variant: 'operator' },
    { label: '%', onClick: () => onOperator('percentage'), ariaLabel: '%', variant: 'operator' },
    { label: '/', onClick: () => onOperator('divide'), ariaLabel: '/', variant: 'operator' },

    { label: '7', onClick: () => onDigit('7'), ariaLabel: '7' },
    { label: '8', onClick: () => onDigit('8'), ariaLabel: '8' },
    { label: '9', onClick: () => onDigit('9'), ariaLabel: '9' },
    { label: '*', onClick: () => onOperator('multiply'), ariaLabel: '*', variant: 'operator' },

    { label: '4', onClick: () => onDigit('4'), ariaLabel: '4' },
    { label: '5', onClick: () => onDigit('5'), ariaLabel: '5' },
    { label: '6', onClick: () => onDigit('6'), ariaLabel: '6' },
    { label: '-', onClick: () => onOperator('subtract'), ariaLabel: '-', variant: 'operator' },

    { label: '1', onClick: () => onDigit('1'), ariaLabel: '1' },
    { label: '2', onClick: () => onDigit('2'), ariaLabel: '2' },
    { label: '3', onClick: () => onDigit('3'), ariaLabel: '3' },
    { label: '+', onClick: () => onOperator('add'), ariaLabel: '+', variant: 'operator' },

    { label: '0', onClick: () => onDigit('0'), ariaLabel: '0' },
    { label: '.', onClick: onDecimal, ariaLabel: 'Decimal point' },
    { label: '\u221A', onClick: () => onOperator('sqrt'), ariaLabel: 'Square root', variant: 'operator' },
    { label: '=', onClick: onEquals, ariaLabel: 'Equals', variant: 'equals' },
  ]

  return (
    <div className="grid grid-cols-4 gap-2 w-full">
      {buttons.map((btn) => (
        <Button key={btn.label} {...btn} />
      ))}
    </div>
  )
}

export { Button }
export default ButtonGrid
