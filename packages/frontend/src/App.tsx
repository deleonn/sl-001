import useCalculator from './context/calculatorContext'
import Display from './packages/display/Display'
import ButtonGrid from './packages/buttons/ButtonGrid'

function App() {
  const { state, inputDigit, inputDecimal, inputOperator, inputClear, calculateResult } = useCalculator()

  const previousExpression =
    state.operand1 && state.operation
      ? `${state.operand1} ${state.operation}`
      : ''

  return (
    <div className="h-screen w-full flex items-center justify-center bg-[var(--calc-bg)] sm:min-h-screen sm:p-4">
      <div className="w-full sm:max-w-md px-4 sm:px-0 flex flex-col justify-center">
        <Display display={state.display} previousResult={previousExpression} error={state.error} />
        <ButtonGrid
          onDigit={inputDigit}
          onDecimal={inputDecimal}
          onOperator={inputOperator}
          onEquals={calculateResult}
          onClear={inputClear}
        />
      </div>
    </div>
  )
}

export default App
