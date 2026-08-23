import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import App from './App'
import { calculate } from './api/calculator'

vi.mock('./api/calculator', () => ({ calculate: vi.fn() }))

const mockedCalculate = vi.mocked(calculate)

describe('App', () => {
  beforeEach(() => mockedCalculate.mockReset())

  it('starts with a zero display', () => {
    render(<App />)
    expect(screen.getByLabelText('Display')).toHaveTextContent('0')
  })

  it('performs a binary calculation through the API', async () => {
    mockedCalculate.mockResolvedValue({ result: 12 })
    const user = userEvent.setup()
    render(<App />)

    await user.click(screen.getByRole('button', { name: '7' }))
    await user.click(screen.getByRole('button', { name: 'Add' }))
    await user.click(screen.getByRole('button', { name: '5' }))
    await user.click(screen.getByRole('button', { name: 'Equals' }))

    expect(mockedCalculate).toHaveBeenCalledWith({ operation: 'add', operandA: 7, operandB: 5 })
    expect(await screen.findByLabelText('Display')).toHaveTextContent('12')
  })

  it('performs square root with one operand', async () => {
    mockedCalculate.mockResolvedValue({ result: 9 })
    const user = userEvent.setup()
    render(<App />)

    await user.click(screen.getByRole('button', { name: '8' }))
    await user.click(screen.getByRole('button', { name: '1' }))
    await user.click(screen.getByRole('button', { name: 'Square root' }))

    expect(mockedCalculate).toHaveBeenCalledWith({ operation: 'sqrt', operandA: 81 })
    expect(await screen.findByLabelText('Display')).toHaveTextContent('9')
  })

  it('supports entering a negative decimal with the subtract key', async () => {
    const user = userEvent.setup()
    render(<App />)

    await user.click(screen.getByRole('button', { name: 'Subtract or negative' }))
    await user.click(screen.getByRole('button', { name: '2' }))
    await user.click(screen.getByRole('button', { name: 'Decimal point' }))
    await user.click(screen.getByRole('button', { name: '5' }))

    expect(screen.getByLabelText('Display')).toHaveTextContent('-2.5')
  })

  it('clears the current calculation', async () => {
    const user = userEvent.setup()
    render(<App />)

    await user.click(screen.getByRole('button', { name: '9' }))
    await user.click(screen.getByRole('button', { name: 'Multiply' }))
    await user.click(screen.getByRole('button', { name: 'AC' }))

    expect(screen.getByLabelText('Display')).toHaveTextContent('0')
    expect(screen.getByText('Ready')).toBeInTheDocument()
  })

  it('does not submit an incomplete operation', async () => {
    const user = userEvent.setup()
    render(<App />)

    await user.click(screen.getByRole('button', { name: '4' }))
    await user.click(screen.getByRole('button', { name: 'Divide' }))
    await user.click(screen.getByRole('button', { name: 'Equals' }))

    expect(mockedCalculate).not.toHaveBeenCalled()
  })
})
