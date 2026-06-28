import { useCallback, useReducer, useRef } from 'react'
import type { CalculatorAction, CalculatorState, Operation } from '../types/calculator'
import { calculate } from '../services/calculatorApi'

export const initialState: CalculatorState = {
  display: '0',
  operand1: '',
  operand2: '',
  operation: null,
  previousResult: '',
  waitingForOperand2: false,
  error: null,
}

export const SINGLE_OPERAND_OPS: ReadonlySet<Operation> = new Set(['sqrt'])

function calculatorReducer(state: CalculatorState, action: CalculatorAction): CalculatorState {
  switch (action.type) {
    case 'INPUT_DIGIT': {
      if (action.digit === '-' && state.display === '0') {
        return { ...state, display: '-' }
      }
      if (state.waitingForOperand2 || (state.display === '0' && action.digit !== '-')) {
        return { ...state, display: action.digit, waitingForOperand2: false }
      }
      return { ...state, display: state.display + action.digit }
    }

    case 'INPUT_DECIMAL': {
      if (state.waitingForOperand2) {
        return { ...state, display: '0.', waitingForOperand2: false }
      }
      if (state.display.includes('.')) {
        return state
      }
      return { ...state, display: state.display + '.' }
    }

    case 'INPUT_OPERATOR': {
      const currentOperand = state.display === '' ? state.operand1 : state.display
      const isUnary = SINGLE_OPERAND_OPS.has(action.operation)

      if (isUnary) {
        return {
          ...state,
          operand1: currentOperand,
          operation: null,
          waitingForOperand2: false,
        }
      }

      return {
        ...state,
        operand1: currentOperand,
        operation: action.operation,
        display: '',
        waitingForOperand2: true,
        error: null,
      }
    }

    case 'INPUT_EQUALS': {
      if (!state.operand1 || !state.display) {
        return state
      }

      return {
        ...state,
        operand1: '',
        operand2: state.display,
        display: state.display,
        previousResult: state.display,
        waitingForOperand2: false,
        error: null,
      }
    }

    case 'INPUT_CLEAR':
      return { ...initialState }

    case 'SET_ERROR':
      return { ...state, error: action.error, display: '' }

    case 'SET_RESULT':
      return {
        ...state,
        display: action.result,
        previousResult: action.result,
        error: null,
        operand1: '',
        operand2: '',
        operation: null,
        waitingForOperand2: false,
      }

    default:
      return state
  }
}

function useCalculator() {
  const [state, dispatch] = useReducer(calculatorReducer, initialState)
  const stateRef = useRef(state)

  // Keep ref in sync so async callbacks always see latest state
  stateRef.current = state

  const inputDigit = useCallback((digit: string) => {
    dispatch({ type: 'INPUT_DIGIT', digit })
  }, [])

  const inputDecimal = useCallback(() => {
    dispatch({ type: 'INPUT_DECIMAL' })
  }, [])

  const executeUnaryOperation = useCallback(async (operation: Operation) => {
    const current = stateRef.current
    const value = current.display === '' ? current.operand1 : current.display
    if (!value) return

    try {
      const response = await calculate({
        operation,
        operands: [parseFloat(value)],
      })
      dispatch({ type: 'SET_RESULT', result: String(response.result) })
    } catch {
      dispatch({ type: 'SET_ERROR', error: 'Calculation failed' })
    }
  }, [])

  const divideBy100 = useCallback(() => {
    const current = stateRef.current
    const value = current.display === '' ? current.operand1 : current.display
    if (!value) return
    const num = parseFloat(value)
    if (isNaN(num)) return
    const result = String(num / 100)
    dispatch({ type: 'SET_RESULT', result })
  }, [])

  const inputOperator = useCallback(async (operation: Operation) => {
    if (operation === 'percentage') {
      divideBy100()
      return
    }
    if (SINGLE_OPERAND_OPS.has(operation)) {
      dispatch({ type: 'INPUT_OPERATOR', operation })
      await executeUnaryOperation(operation)
      return
    }
    dispatch({ type: 'INPUT_OPERATOR', operation })
  }, [executeUnaryOperation, divideBy100])

  const inputClear = useCallback(() => {
    dispatch({ type: 'INPUT_CLEAR' })
  }, [])

  const calculateResult = useCallback(async () => {
    const current = stateRef.current
    if (!current.operand1 || !current.display) return

    try {
      const response = await calculate({
        operation: current.operation ?? 'add',
        operands: [parseFloat(current.operand1), parseFloat(current.display)],
      })
      dispatch({ type: 'SET_RESULT', result: String(response.result) })
    } catch {
      dispatch({ type: 'SET_ERROR', error: 'Calculation failed' })
    }
  }, [])

  return { state, dispatch, inputDigit, inputDecimal, inputOperator, inputClear, calculateResult }
}

export { calculatorReducer }
export default useCalculator
