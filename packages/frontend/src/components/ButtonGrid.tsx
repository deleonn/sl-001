import type { Operation } from '../types/calculator'

interface ButtonProps {
  label: string
  onClick: () => void
  ariaLabel: string
  variant?: 'default' | 'operator' | 'equals' | 'clear'
}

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

interface ButtonGridProps {
  onDigit: (digit: string) => void
  onDecimal: () => void
  onOperator: (op: Operation) => void
  onEquals: () => void
  onClear: () => void
}

function ButtonGrid({ onDigit, onDecimal, onOperator, onEquals, onClear }: ButtonGridProps) {
  const buttons = [
    { label: 'C', onClick: onClear, ariaLabel: 'Clear', variant: 'clear' as const },
    { label: '±', onClick: () => onDigit('-'), ariaLabel: 'Negative', variant: 'operator' as const },
    { label: '%', onClick: () => onOperator('percentage'), ariaLabel: '%', variant: 'operator' as const },
    { label: '/', onClick: () => onOperator('divide'), ariaLabel: '/', variant: 'operator' as const },

    { label: '7', onClick: () => onDigit('7'), ariaLabel: '7' },
    { label: '8', onClick: () => onDigit('8'), ariaLabel: '8' },
    { label: '9', onClick: () => onDigit('9'), ariaLabel: '9' },
    { label: '*', onClick: () => onOperator('multiply'), ariaLabel: '*', variant: 'operator' as const },

    { label: '4', onClick: () => onDigit('4'), ariaLabel: '4' },
    { label: '5', onClick: () => onDigit('5'), ariaLabel: '5' },
    { label: '6', onClick: () => onDigit('6'), ariaLabel: '6' },
    { label: '-', onClick: () => onOperator('subtract'), ariaLabel: '-', variant: 'operator' as const },

    { label: '1', onClick: () => onDigit('1'), ariaLabel: '1' },
    { label: '2', onClick: () => onDigit('2'), ariaLabel: '2' },
    { label: '3', onClick: () => onDigit('3'), ariaLabel: '3' },
    { label: '+', onClick: () => onOperator('add'), ariaLabel: '+', variant: 'operator' as const },

    { label: '0', onClick: () => onDigit('0'), ariaLabel: '0' },
    { label: '.', onClick: onDecimal, ariaLabel: 'Decimal point' },
    { label: '√', onClick: () => onOperator('sqrt'), ariaLabel: 'Square root', variant: 'operator' as const },
    { label: '=', onClick: onEquals, ariaLabel: 'Equals', variant: 'equals' as const },
  ]

  return (
    <div className="grid grid-cols-4 gap-2 w-full">
      {buttons.map((btn) => (
        <Button
          key={btn.label}
          label={btn.label}
          onClick={btn.onClick}
          ariaLabel={btn.ariaLabel}
          variant={btn.variant}
        />
      ))}
    </div>
  )
}

export { Button }
export default ButtonGrid
