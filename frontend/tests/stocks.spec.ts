import { beforeEach, describe, expect, it, vi } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'

vi.mock('../src/services/api', () => ({
  listStocks: vi.fn(async () => [{ id: '1', symbol: 'AAA', name: 'Alpha', price: 10, source: 'karenai' }]),
  refreshStocks: vi.fn(async () => undefined)
}))

import { useStocks } from '../src/stores/stocks'
import { listStocks, refreshStocks } from '../src/services/api'

describe('stocks store', () => {
  beforeEach(() => { setActivePinia(createPinia()) })

  it('loads items', async () => {
    const store = useStocks()
    await store.load('')
    expect(listStocks).toHaveBeenCalled()
    expect(store.items.length).toBe(1)
  })

  it('refresh then reloads', async () => {
    const store = useStocks()
    await store.refresh()
    expect(refreshStocks).toHaveBeenCalled()
    expect(listStocks).toHaveBeenCalled()
  })
})