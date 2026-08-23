import type { CalculationRequest, CalculationResponse } from '../types'

const API_URL = import.meta.env.VITE_API_URL ?? ''

interface ErrorResponse {
  error?: {
    message?: string
  }
}

export async function calculate(
  request: CalculationRequest,
): Promise<CalculationResponse> {
  const response = await fetch(`${API_URL}/api/v1/calculate`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(request),
  })
  const body = (await response.json()) as CalculationResponse & ErrorResponse

  if (!response.ok) {
    throw new Error(body.error?.message ?? 'The calculation could not be completed')
  }

  return { result: body.result }
}
