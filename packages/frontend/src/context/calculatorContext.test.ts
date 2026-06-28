import { describe, it, expect } from 'vitest'
import { calculatorReducer, initialState } from './calculatorContext'
import type { CalculatorAction, CalculatorState, Operation } from '../types/calculator'

describe('calculatorReducer', () => {
  describe('INPUT_DIGIT', () => {
    it('appends digit to display when display is "0"', () => {
      const state: CalculatorState = { ...initialState, display: '0' }
      const action: CalculatorAction = { type: 'INPUT_DIGIT', digit: '5' }
      const result = calculatorReducer(state, action)
      expect(result.display).toBe('5')
    })

    it('appends digit to display normally', () => {
      const state: CalculatorState = { ...initialState, display: '12' }
      const action: CalculatorAction = { type: 'INPUT_DIGIT', digit: '3' }
      const result = calculatorReducer(state, action)
      expect(result.display).toBe('123')
    })

    it('handles negative numbers', () => {
      const state: CalculatorState = { ...initialState, display: '0' }
      const action: CalculatorAction = { type: 'INPUT_DIGIT', digit: '-' }
      const result = calculatorReducer(state, action)
      expect(result.display).toBe('-')
    })
  })

  describe('INPUT_DECIMAL', () => {
    it('adds decimal point when no decimal exists', () => {
      const state: CalculatorState = { ...initialState, display: '12' }
      const action: CalculatorAction = { type: 'INPUT_DECIMAL' }
      const result = calculatorReducer(state, action)
      expect(result.display).toBe('12.')
    })

    it('does not add decimal when one already exists', () => {
      const state: CalculatorState = { ...initialState, display: '12.5' }
      const action: CalculatorAction = { type: 'INPUT_DECIMAL' }
      const result = calculatorReducer(state, action)
      expect(result.display).toBe('12.5')
    })

    it('adds decimal after "0"', () => {
      const state: CalculatorState = { ...initialState, display: '0' }
      const action: CalculatorAction = { type: 'INPUT_DECIMAL' }
      const result = calculatorReducer(state, action)
      expect(result.display).toBe('0.')
    })
  })

  describe('INPUT_OPERATOR', () => {
    it('stores operand1 and clears display for binary operations', () => {
      const state: CalculatorState = { ...initialState, display: '42' }
      const action: CalculatorAction = { type: 'INPUT_OPERATOR', operation: 'add' }
      const result = calculatorReducer(state, action)
      expect(result.operand1).toBe('42')
      expect(result.display).toBe('')
      expect(result.waitingForOperand2).toBe(true)
      expect(result.operation).toBe('add')
    })

    it('does not set operation for sqrt', () => {
      const state: CalculatorState = { ...initialState, display: '144' }
      const action: CalculatorAction = { type: 'INPUT_OPERATOR', operation: 'sqrt' }
      const result = calculatorReducer(state, action)
      expect(result.operation).toBeNull()
      expect(result.waitingForOperand2).toBe(false)
    })

    it('sets operation for percentage in reducer (hook intercepts before dispatch)', () => {
      const state: CalculatorState = { ...initialState, display: '50' }
      const action: CalculatorAction = { type: 'INPUT_OPERATOR', operation: 'percentage' }
      const result = calculatorReducer(state, action)
      expect(result.operation).toBe('percentage')
      expect(result.waitingForOperand2).toBe(true)
    })
  })

  describe('INPUT_EQUALS', () => {
    it('stores operands and displays current value when operand1 and operand2 are set', () => {
      const state: CalculatorState = {
        ...initialState,
        display: '5',
        operand1: '10',
        operation: 'add',
        waitingForOperand2: true,
      }
      const action: CalculatorAction = { type: 'INPUT_EQUALS' }
      const result = calculatorReducer(state, action)
      expect(result.operand2).toBe('5')
      expect(result.previousResult).toBe('5')
      expect(result.display).toBe('5')
      expect(result.operand1).toBe('')
      expect(result.waitingForOperand2).toBe(false)
    })

    it('does nothing when operand1 is not set', () => {
      const state: CalculatorState = { ...initialState, display: '5' }
      const action: CalculatorAction = { type: 'INPUT_EQUALS' }
      const result = calculatorReducer(state, action)
      expect(result).toBe(state)
    })
  })

  describe('INPUT_CLEAR', () => {
    it('resets all state to initial', () => {
      const state: CalculatorState = {
        ...initialState,
        display: '42',
        operand1: '10',
        operation: 'add' as Operation,
        previousResult: '15',
        operand2: '5',
        waitingForOperand2: true,
        error: null,
      }
      const action: CalculatorAction = { type: 'INPUT_CLEAR' }
      const result = calculatorReducer(state, action)
      expect(result).toEqual(initialState)
    })
  })

  describe('SET_ERROR', () => {
    it('sets error and clears display', () => {
      const state: CalculatorState = { ...initialState }
      const action: CalculatorAction = { type: 'SET_ERROR', error: 'division by zero' }
      const result = calculatorReducer(state, action)
      expect(result.error).toBe('division by zero')
      expect(result.display).toBe('')
    })
  })

  describe('SET_RESULT', () => {
    it('sets the result display', () => {
      const state: CalculatorState = { ...initialState }
      const action: CalculatorAction = { type: 'SET_RESULT', result: '15' }
      const result = calculatorReducer(state, action)
      expect(result.display).toBe('15')
      expect(result.error).toBeNull()
    })
  })

  describe('initialState', () => {
    it('has correct initial values', () => {
      expect(initialState.display).toBe('0')
      expect(initialState.operand1).toBe('')
      expect(initialState.operand2).toBe('')
      expect(initialState.operation).toBeNull()
      expect(initialState.previousResult).toBe('')
      expect(initialState.waitingForOperand2).toBe(false)
      expect(initialState.error).toBeNull()
    })
  })

  describe('chained operations', () => {
    it('allows chaining: 10 + 5 = result via SET_RESULT', () => {
      let state: CalculatorState = initialState

      // Type 10
      state = calculatorReducer(state, { type: 'INPUT_DIGIT', digit: '1' })
      state = calculatorReducer(state, { type: 'INPUT_DIGIT', digit: '0' })
      expect(state.display).toBe('10')

      // Press +
      state = calculatorReducer(state, { type: 'INPUT_OPERATOR', operation: 'add' })
      expect(state.operand1).toBe('10')
      expect(state.waitingForOperand2).toBe(true)

      // Type 5
      state = calculatorReducer(state, { type: 'INPUT_DIGIT', digit: '5' })
      expect(state.display).toBe('5')

      // Press = — stores operands, display shows current value
      state = calculatorReducer(state, { type: 'INPUT_EQUALS' })
      expect(state.operand2).toBe('5')
      expect(state.operand1).toBe('')

      // Simulate API call returning result via SET_RESULT
      state = calculatorReducer(state, { type: 'SET_RESULT', result: '15' })
      expect(state.display).toBe('15')
      expect(state.previousResult).toBe('15')

      // Press + again
      state = calculatorReducer(state, { type: 'INPUT_OPERATOR', operation: 'add' })
      expect(state.operand1).toBe('15')

      // Type 3
      state = calculatorReducer(state, { type: 'INPUT_DIGIT', digit: '3' })
      expect(state.display).toBe('3')

      // Press = — stores operands
      state = calculatorReducer(state, { type: 'INPUT_EQUALS' })
      expect(state.operand2).toBe('3')

      // Simulate API call
      state = calculatorReducer(state, { type: 'SET_RESULT', result: '18' })
      expect(state.display).toBe('18')
    })
  })

  describe('operator precedence — same operator', () => {
    it('updates operand2 when pressing operator while waiting for operand2', () => {
      const state: CalculatorState = {
        ...initialState,
        display: '5',
        operand1: '10',
        operation: 'add' as Operation,
        waitingForOperand2: true,
      }
      // User changes their mind and presses * instead of +
      const action: CalculatorAction = { type: 'INPUT_OPERATOR', operation: 'multiply' }
      const result = calculatorReducer(state, action)
      expect(result.operation).toBe('multiply')
      expect(result.display).toBe('')
    })
  })
})
