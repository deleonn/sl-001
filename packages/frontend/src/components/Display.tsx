interface DisplayProps {
  display: string
  previousResult: string
  error: string | null
}

function Display({ display, previousResult, error }: DisplayProps) {
  const showValue = error || display || '0'

  return (
    <div className="w-full mb-4">
      <div className="bg-[var(--calc-display)] rounded-xl p-5 shadow-sm border border-gray-200 dark:border-gray-700 overflow-hidden">
        {previousResult && (
          <div className="text-[var(--calc-text-secondary)] text-sm text-right mb-1 truncate">
            {previousResult}
          </div>
        )}
        <div
          className={`text-right font-bold text-[var(--calc-text)] break-all leading-tight ${
            showValue.length > 10 ? 'text-2xl' : showValue.length > 7 ? 'text-3xl' : 'text-4xl'
          }`}
        >
          {showValue}
        </div>
      </div>
    </div>
  )
}

export default Display
