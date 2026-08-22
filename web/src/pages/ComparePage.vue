<script setup lang="ts">
import { ArrowRight, GitCompareArrows } from 'lucide-vue-next'
import StatusBadge from '../components/StatusBadge.vue'

type Tone = 'neutral' | 'warning' | 'success' | 'danger'
const viewpoints: Array<{ reading: string; author: string; uncertainty: string; tone: Tone; claim: string; evidence: string[] }> = [
  { reading: '貞', author: '林研', uncertainty: '较确定', tone: 'success', claim: '释作占问，字形与同版辞例一致。', evidence: ['合集 6057 正 · 同版辞例', '花东 37 · 平行字形'] },
  { reading: '鼎', author: '周珩', uncertainty: '存疑', tone: 'warning', claim: '残笔下部近鼎足，旧释仍不能排除。', evidence: ['旧拓摹本 1936-14', '英藏 124 · 反证字形'] },
]
</script>

<template>
  <section class="page">
    <div class="page-toolbar"><div class="toolbar-group"><select class="select"><option>貞 · 合集 6057 正</option><option>雨 · 英藏 124</option></select><select class="select"><option>当前版本 vs v3</option><option>v3 vs v2</option></select></div><button class="button"><GitCompareArrows :size="16" />切换对比</button></div>
    <div class="comparison-grid"><article v-for="viewpoint in viewpoints" :key="viewpoint.reading" class="viewpoint"><header><div><span class="reading-mark">{{ viewpoint.reading }}</span><strong>{{ viewpoint.author }}的观点</strong></div><StatusBadge :label="viewpoint.uncertainty" :tone="viewpoint.tone" /></header><p>{{ viewpoint.claim }}</p><h3>引用证据</h3><ul><li v-for="item in viewpoint.evidence" :key="item">{{ item }}</li></ul></article></div>
    <div class="decision-band"><div><strong>最终裁决</strong><p>主释采用“貞”，同时保留“鼎”作为并列观点，两组证据均可在检索和导出中查看。</p></div><ArrowRight :size="20" /><StatusBadge label="已裁决" tone="success" /></div>
    <div class="history-table"><h2 class="section-title">版本变化</h2><table class="data-table"><thead><tr><th>版本</th><th>状态</th><th>变化</th><th>操作者</th><th>时间</th></tr></thead><tbody><tr><td>v4</td><td>争议</td><td>补充反证材料，恢复并列观点</td><td>周珩</td><td>今天 10:36</td></tr><tr><td>v3</td><td>待审</td><td>新增“貞”释同版证据</td><td>林研</td><td>昨天 16:20</td></tr></tbody></table></div>
  </section>
</template>
