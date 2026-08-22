import { beforeEach, describe, expect, it } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { useWorkspaceStore } from './workspace'

describe('workspace store', () => {
  beforeEach(() => setActivePinia(createPinia()))

  it('selects glyphs and changes only the requested favorite', () => {
    const store = useWorkspaceStore()
    const originalOther = store.glyphs[1].favorite
    store.selectGlyph('gly_demo_003')
    store.toggleFavorite('gly_demo_001')
    expect(store.activeGlyph?.canonical).toBe('翌')
    expect(store.glyphs[0].favorite).toBe(false)
    expect(store.glyphs[1].favorite).toBe(originalOther)
  })
})
