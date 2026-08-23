export type Operation =
  | 'add'
  | 'subtract'
  | 'multiply'
  | 'divide'
  | 'power'
  | 'sqrt'
  | 'percentage'

export interface CalculationRequest {
  operation: Operation
  operandA: number
  operandB?: number
}

export interface CalculationResponse {
  result: number
}

