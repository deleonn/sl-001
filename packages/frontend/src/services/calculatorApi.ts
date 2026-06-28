import type { CalculateRequest, CalculateResponse, ErrorResponse } from '../types/calculator'

const API_BASE = '/api/v1'

async function request<T>(url: string, options?: RequestInit): Promise<T> {
  const response = await fetch(url, {
    headers: { 'Content-Type': 'application/json', ...options?.headers },
    ...options,
  })

  if (!response.ok) {
    const error: ErrorResponse = await response.json().catch(() => ({
      error: 'Unknown error',
      code: 'UNKNOWN',
    }))
    throw Object.assign(new Error('Request failed'), { responseError: error.error, responseCode: error.code })
  }

  return response.json() as Promise<T>
}

export async function calculate(req: CalculateRequest): Promise<CalculateResponse> {
  const body: CalculateRequest & { precision?: number } = {
    ...req,
    precision: req.precision ?? 2,
  }

  return request<CalculateResponse>(`${API_BASE}/calculate`, {
    method: 'POST',
    body: JSON.stringify(body),
  })
}

export async function healthCheck(): Promise<boolean> {
  try {
    const response = await fetch(`${API_BASE}/health`)
    return response.ok
  } catch {
    return false
  }
}
