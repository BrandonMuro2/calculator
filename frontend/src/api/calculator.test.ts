import { afterEach, describe, expect, it, vi } from 'vitest'
import { calculate } from './calculator'

describe('calculate API client', () => {
  afterEach(() => vi.unstubAllGlobals())

  it('sends a JSON request and returns its result', async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: async () => ({ result: 15 }),
    })
    vi.stubGlobal('fetch', fetchMock)

    await expect(calculate({ operation: 'multiply', operandA: 3, operandB: 5 })).resolves.toEqual({ result: 15 })
    expect(fetchMock).toHaveBeenCalledWith(
      '/api/v1/calculate',
      expect.objectContaining({ method: 'POST', body: JSON.stringify({ operation: 'multiply', operandA: 3, operandB: 5 }) }),
    )
  })

  it('turns an API error response into an Error', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue({
      ok: false,
      json: async () => ({ error: { message: 'cannot divide by zero' } }),
    }))

    await expect(calculate({ operation: 'divide', operandA: 3, operandB: 0 })).rejects.toThrow('cannot divide by zero')
  })
})
