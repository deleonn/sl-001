export type Operation = 'add' | 'subtract' | 'multiply' | 'divide' | 'power' | 'sqrt' | 'percentage';

export interface CalculateRequest {
  operation: Operation;
  operands: number[];
  precision?: number;
}

export interface CalculateResponse {
  result: number;
  operation: Operation;
  operands: number[];
}

export interface ErrorResponse {
  error: string;
  code: string;
}

export interface CalculatorState {
  display: string;
  previousResult: string;
  operation: Operation | null;
  operand1: string;
  operand2: string;
  waitingForOperand2: boolean;
  error: string | null;
}

export type CalculatorAction =
  | { type: 'INPUT_DIGIT'; digit: string }
  | { type: 'INPUT_DECIMAL' }
  | { type: 'INPUT_OPERATOR'; operation: Operation }
  | { type: 'INPUT_EQUALS' }
  | { type: 'INPUT_CLEAR' }
  | { type: 'INPUT_PERCENTAGE' }
  | { type: 'INPUT_SQRT' }
  | { type: 'SET_ERROR'; error: string }
  | { type: 'SET_RESULT'; result: string };
