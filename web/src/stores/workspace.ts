import { defineStore } from 'pinia'

export type GlyphRow = {
  id: string
  canonical: string
  script: string
  era: string
  source: string
  reliability: 'high' | 'medium' | 'low'
  status: string
  favorite: boolean
}

export const useWorkspaceStore = defineStore('workspace', {
  state: () => ({
    projectName: '殷墟卜辞释读计划',
    activeGlyphId: 'gly_demo_001',
    glyphs: [
      { id: 'gly_demo_001', canonical: '貞', script: '甲骨文', era: '武丁时期', source: '合集 6057 正', reliability: 'high', status: '争议', favorite: true },
      { id: 'gly_demo_002', canonical: '雨', script: '甲骨文', era: '武丁时期', source: '英藏 124', reliability: 'medium', status: '待审', favorite: false },
      { id: 'gly_demo_003', canonical: '翌', script: '金文', era: '西周早期', source: '铭图 0321', reliability: 'high', status: '通过', favorite: true },
      { id: 'gly_demo_004', canonical: '尞', script: '甲骨文', era: '帝乙时期', source: '屯南 2146', reliability: 'low', status: '草稿', favorite: false },
    ] as GlyphRow[],
    pendingReviews: 12,
    dueTasks: 4,
  }),
  getters: {
    activeGlyph(state): GlyphRow | undefined {
      return state.glyphs.find((glyph) => glyph.id === state.activeGlyphId)
    },
  },
  actions: {
    selectGlyph(id: string) { this.activeGlyphId = id },
    toggleFavorite(id: string) {
      const glyph = this.glyphs.find((item) => item.id === id)
      if (glyph) glyph.favorite = !glyph.favorite
    },
  },
})

