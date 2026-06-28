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
      return { ...state, display: state.display.slice(0, 19) + action.digit }
    }

    case 'INPUT_DECIMAL': {
      if (state.waitingForOperand2) {
        return { ...state, display: '0.', waitingForOperand2: false }
      }
      if (state.display.includes('.')) {
        return state
      }
      return { ...state, display: state.display.slice(0, 19) + '.' }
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
  const dispatchRef = useRef(dispatch)

  // Keep dispatch ref current so async callbacks always have a live reference
  dispatchRef.current = dispatch

  const inputDigit = useCallback((digit: string) => {
    dispatch({ type: 'INPUT_DIGIT', digit })
  }, [])

  const inputDecimal = useCallback(() => {
    dispatch({ type: 'INPUT_DECIMAL' })
  }, [])

  const executeUnaryOperation = useCallback(async (operation: Operation, currentValue: string) => {
    if (!currentValue) return

    try {
      const response = await calculate({
        operation,
        operands: [parseFloat(currentValue)],
      })
      dispatch({ type: 'SET_RESULT', result: String(response.result) })
    } catch {
      dispatch({ type: 'SET_ERROR', error: 'Calculation failed' })
    }
  }, [])

  const divideBy100 = useCallback((currentValue: string) => {
    if (!currentValue) return
    const num = parseFloat(currentValue)
    if (isNaN(num)) return
    const result = String(num / 100)
    dispatch({ type: 'SET_RESULT', result })
  }, [])

  const inputOperator = useCallback(async (operation: Operation) => {
    if (operation === 'percentage') {
      divideBy100(state.display || state.operand1)
      return
    }
    if (SINGLE_OPERAND_OPS.has(operation)) {
      dispatch({ type: 'INPUT_OPERATOR', operation })
      await executeUnaryOperation(operation, state.display || state.operand1)
      return
    }
    dispatch({ type: 'INPUT_OPERATOR', operation })
  }, [executeUnaryOperation, divideBy100, state.display, state.operand1])

  const inputClear = useCallback(() => {
    dispatch({ type: 'INPUT_CLEAR' })
  }, [])

  const calculateResult = useCallback(async () => {
    if (!state.operand1 || !state.display) return

    try {
      const response = await calculate({
        operation: state.operation ?? 'add',
        operands: [parseFloat(state.operand1), parseFloat(state.display)],
      })
      dispatch({ type: 'SET_RESULT', result: String(response.result) })
    } catch {
      dispatch({ type: 'SET_ERROR', error: 'Calculation failed' })
    }
  }, [state.operand1, state.display, state.operation])

  return { state, dispatch, inputDigit, inputDecimal, inputOperator, inputClear, calculateResult }
}

export { calculatorReducer }
export default useCalculator
