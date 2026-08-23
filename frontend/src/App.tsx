import { useState } from 'react'
import { calculate } from './api/calculator'
import type { Operation } from './types'
import './App.css'

const symbols: Partial<Record<Operation, string>> = {
  add: '+',
  subtract: '−',
  multiply: '×',
  divide: '÷',
  power: '^',
  percentage: '%',
}

function formatResult(value: number): string {
  return Number(value.toPrecision(12)).toString()
}

function App() {
  const [display, setDisplay] = useState('0')
  const [storedOperand, setStoredOperand] = useState<number | null>(null)
  const [pendingOperation, setPendingOperation] = useState<Operation | null>(null)
  const [waitingForOperand, setWaitingForOperand] = useState(false)
  const [expression, setExpression] = useState('Ready')
  const [isLoading, setIsLoading] = useState(false)
  const [hasError, setHasError] = useState(false)

  function inputDigit(digit: string) {
    if (hasError || waitingForOperand || display === '0') {
      setDisplay(digit)
      setWaitingForOperand(false)
      setHasError(false)
      return
    }
    if (display.replace('-', '').replace('.', '').length < 12) setDisplay(display + digit)
  }

  function inputDecimal() {
    if (hasError || waitingForOperand) {
      setDisplay('0.')
      setWaitingForOperand(false)
      setHasError(false)
    } else if (!display.includes('.')) {
      setDisplay(display + '.')
    }
  }

  function clear() {
    setDisplay('0')
    setStoredOperand(null)
    setPendingOperation(null)
    setWaitingForOperand(false)
    setExpression('Ready')
    setHasError(false)
  }

  function chooseOperation(operation: Operation) {
    const value = Number(display)
    setStoredOperand(value)
    setPendingOperation(operation)
    setWaitingForOperand(true)
    setExpression(`${formatResult(value)} ${symbols[operation]}`)
    setHasError(false)
  }

  function handleSubtract() {
    if ((storedOperand === null && display === '0') || (pendingOperation !== null && waitingForOperand)) {
      setDisplay('-')
      setWaitingForOperand(false)
      setHasError(false)
      return
    }
    chooseOperation('subtract')
  }

  function showError(message: string) {
    setDisplay(message)
    setExpression('Error')
    setHasError(true)
  }

  function runCalculation(operation: Operation, operandA: number, operandB?: number) {
    setIsLoading(true)
    void calculate({ operation, operandA, ...(operandB !== undefined && { operandB }) })
      .then(({ result }) => {
        setDisplay(formatResult(result))
        setStoredOperand(result)
        setPendingOperation(null)
        setWaitingForOperand(true)
        setHasError(false)
      })
      .catch((error: unknown) => showError(error instanceof Error ? error.message : 'Calculation failed'))
      .finally(() => setIsLoading(false))
  }

  function equals() {
    if (storedOperand === null || pendingOperation === null || waitingForOperand) return
    const secondOperand = Number(display)
    setExpression(`${formatResult(storedOperand)} ${symbols[pendingOperation]} ${formatResult(secondOperand)} =`)
    runCalculation(pendingOperation, storedOperand, secondOperand)
  }

  function squareRoot() {
    const value = Number(display)
    setExpression(`√${formatResult(value)}`)
    runCalculation('sqrt', value)
  }

  return (
    <main className="calculator-page">
      <section className="calculator" aria-label="Calculator">
        <header className="brand-row">
          <span>CALC</span>
          <small>API EDITION</small>
        </header>

        <div className={`display ${hasError ? 'display--error' : ''}`} aria-live="polite">
          <span>{expression}</span>
          <output aria-label="Display">{isLoading ? '…' : display}</output>
        </div>

        <div className="keypad">
          <button className="key key--utility key--wide" onClick={clear}>AC</button>
          <button className="key key--advanced" onClick={() => chooseOperation('percentage')} aria-label="Percentage of">%</button>
          <button className="key key--operator" onClick={() => chooseOperation('divide')} aria-label="Divide">÷</button>

          <button className="key" onClick={() => inputDigit('7')}>7</button>
          <button className="key" onClick={() => inputDigit('8')}>8</button>
          <button className="key" onClick={() => inputDigit('9')}>9</button>
          <button className="key key--operator" onClick={() => chooseOperation('multiply')} aria-label="Multiply">×</button>

          <button className="key" onClick={() => inputDigit('4')}>4</button>
          <button className="key" onClick={() => inputDigit('5')}>5</button>
          <button className="key" onClick={() => inputDigit('6')}>6</button>
          <button className="key key--operator" onClick={handleSubtract} aria-label="Subtract or negative">−</button>

          <button className="key" onClick={() => inputDigit('1')}>1</button>
          <button className="key" onClick={() => inputDigit('2')}>2</button>
          <button className="key" onClick={() => inputDigit('3')}>3</button>
          <button className="key key--operator" onClick={() => chooseOperation('add')} aria-label="Add">+</button>

          <button className="key key--advanced" onClick={squareRoot} aria-label="Square root">√</button>
          <button className="key" onClick={() => inputDigit('0')}>0</button>
          <button className="key" onClick={inputDecimal} aria-label="Decimal point">.</button>
          <button className="key key--equals" onClick={equals} disabled={isLoading} aria-label="Equals">=</button>

          <button className="key key--power" onClick={() => chooseOperation('power')} aria-label="Raise to power">^</button>
        </div>

        <footer>Powered by a Go REST API</footer>
      </section>
    </main>
  )
}

export default App
