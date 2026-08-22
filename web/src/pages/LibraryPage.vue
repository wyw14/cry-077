<script setup lang="ts">
import { computed, ref } from 'vue'
import { Filter, Plus, Search, Star } from 'lucide-vue-next'
import StatusBadge from '../components/StatusBadge.vue'
import { useWorkspaceStore } from '../stores/workspace'

const store = useWorkspaceStore()
const query = ref('')
const script = ref('全部字系')
const rows = computed(() => store.glyphs.filter((glyph) => {
  const match = glyph.canonical.includes(query.value) || glyph.source.includes(query.value)
  return match && (script.value === '全部字系' || glyph.script === script.value)
}))
const tone = (status: string) => status === '通过' ? 'success' : status === '争议' ? 'danger' : status === '待审' ? 'warning' : 'neutral'
</script>

<template>
  <section class="page">
    <div class="page-toolbar">
      <div class="toolbar-group">
        <div class="search-wrap"><Search :size="17" /><input v-model="query" class="field search-field" placeholder="检索字形、出处或释读" /></div>
        <select v-model="script" class="select"><option>全部字系</option><option>甲骨文</option><option>金文</option></select>
        <button class="button"><Filter :size="16" />筛选</button>
      </div>
      <button class="button primary"><Plus :size="16" />新建字形</button>
    </div>
    <div class="table-scroll">
      <table class="data-table">
        <thead><tr><th>字形</th><th>字系 / 年代</th><th>出处</th><th>可靠性</th><th>标注状态</th><th aria-label="收藏"></th></tr></thead>
        <tbody>
          <tr v-for="glyph in rows" :key="glyph.id" :class="{ selected: glyph.id === store.activeGlyphId }" @click="store.selectGlyph(glyph.id)">
            <td><div class="glyph-cell"><span class="glyph-symbol">{{ glyph.canonical }}</span><div><strong>{{ glyph.canonical }}</strong><div class="subtle">{{ glyph.id }}</div></div></div></td>
            <td>{{ glyph.script }}<div class="subtle">{{ glyph.era }}</div></td>
            <td>{{ glyph.source }}</td>
            <td><StatusBadge :label="glyph.reliability === 'high' ? '高' : glyph.reliability === 'medium' ? '中' : '低'" :tone="glyph.reliability === 'low' ? 'warning' : 'neutral'" /></td>
            <td><StatusBadge :label="glyph.status" :tone="tone(glyph.status)" /></td>
            <td><button class="icon-button" :class="{ active: glyph.favorite }" title="切换收藏" @click.stop="store.toggleFavorite(glyph.id)"><Star :size="16" :fill="glyph.favorite ? 'currentColor' : 'none'" /></button></td>
          </tr>
        </tbody>
      </table>
    </div>
  </section>
</template>

