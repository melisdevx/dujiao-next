import { expect, test } from 'vitest'
import { formatFeeRate } from './paymentChannelDisplay'

test('formats rates and fixed payment fees for display without changing the input', () => {
  const channel = { fee_rate: '1.50', fixed_fee: '0.75' }
  expect(formatFeeRate(channel)).toBe('1,50\u00a0% + 0,75')
  expect(channel).toEqual({ fee_rate: '1.50', fixed_fee: '0.75' })
  expect(formatFeeRate({ fee_rate: 0 })).toBe('0,00\u00a0%')
  expect(formatFeeRate({ fixed_fee: 2 })).toBe('2,00')
  expect(formatFeeRate({})).toBe('-')
})
