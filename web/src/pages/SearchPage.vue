<script setup lang="ts">
import { computed, ref } from 'vue'
import { FolderPlus, Search, Star } from 'lucide-vue-next'
import StatusBadge from '../components/StatusBadge.vue'
import { useWorkspaceStore } from '../stores/workspace'

const store = useWorkspaceStore()
const query = ref('')
const onlyFavorites = ref(false)
const era = ref('全部年代')
const results = computed(() => store.glyphs.filter((glyph) => (!query.value || `${glyph.canonical}${glyph.source}`.includes(query.value)) && (!onlyFavorites.value || glyph.favorite) && (era.value === '全部年代' || glyph.era === era.value)))
</script>

<template>
  <section class="page search-page">
    <div class="filter-band"><div class="search-wrap"><Search :size="17" /><input v-model="query" class="field search-field" placeholder="输入字形、释读、出处或架号" /></div><select v-model="era" class="select"><option>全部年代</option><option>武丁时期</option><option>西周早期</option><option>帝乙时期</option></select><label class="check-control"><input v-model="onlyFavorites" type="checkbox" />只看收藏</label><button class="button primary">检索</button></div>
    <div class="search-layout"><aside class="facet-panel"><h2>筛选维度</h2><label><span>字系</span><select class="select"><option>全部</option><option>甲骨文</option><option>金文</option></select></label><label><span>来源可靠性</span><select class="select"><option>全部</option><option>高</option><option>中</option><option>低</option></select></label><label><span>标注状态</span><select class="select"><option>全部</option><option>已通过</option><option>争议</option><option>待审</option></select></label><button class="button"><FolderPlus :size="16" />新建收藏夹</button></aside><div class="result-list"><div class="result-summary"><strong>{{ results.length }} 条结果</strong><span class="subtle">按更新时间降序</span></div><article v-for="glyph in results" :key="glyph.id" class="search-result"><span class="glyph-symbol">{{ glyph.canonical }}</span><div><h3>{{ glyph.canonical }} <small>{{ glyph.script }} · {{ glyph.era }}</small></h3><p>{{ glyph.source }}；包含 2 个释读观点与 5 项引用证据。</p><StatusBadge :label="glyph.status" :tone="glyph.status === '通过' ? 'success' : glyph.status === '争议' ? 'danger' : 'warning'" /></div><button class="icon-button" :class="{ active: glyph.favorite }" title="切换收藏" @click="store.toggleFavorite(glyph.id)"><Star :size="16" :fill="glyph.favorite ? 'currentColor' : 'none'" /></button></article></div></div>
  </section>
</template>
