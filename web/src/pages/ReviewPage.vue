<script setup lang="ts">
import { computed, ref } from 'vue'
import { Check, MessageSquareWarning, RotateCcw } from 'lucide-vue-next'
import StatusBadge from '../components/StatusBadge.vue'

const selected = ref(0)
const queue = [
  { glyph: '貞', source: '合集 6057 正', author: '林研', status: '争议', age: '18 分钟前' },
  { glyph: '雨', source: '英藏 124', author: '周珩', status: '待审', age: '42 分钟前' },
  { glyph: '翌', source: '铭图 0321', author: '陈澈', status: '待审', age: '今天 09:10' },
]
const current = computed(() => queue[selected.value])
</script>

<template>
  <section class="page">
    <div class="metric-strip"><div class="metric"><strong>12</strong><span>待审核</span></div><div class="metric"><strong>3</strong><span>存在争议</span></div><div class="metric"><strong>7</strong><span>今日已处理</span></div><div class="metric"><strong>1.8h</strong><span>平均处理时长</span></div></div>
    <div class="review-layout">
      <aside class="queue"><div class="queue-header"><strong>待审队列</strong><div class="subtle">按提交时间排序</div></div><article v-for="(item, index) in queue" :key="item.source" class="queue-item" :class="{ active: index === selected }" @click="selected = index"><h3>{{ item.glyph }} · {{ item.source }}</h3><p>{{ item.author }} 提交 · {{ item.age }}</p></article></aside>
      <div class="review-content">
        <div class="page-toolbar"><div><h2 class="section-title">{{ current.glyph }} · 释读审核</h2><span class="subtle">{{ current.source }} · 提交人 {{ current.author }}</span></div><StatusBadge :label="current.status" :tone="current.status === '争议' ? 'danger' : 'warning'" /></div>
        <div class="evidence-grid"><article class="evidence-column"><header>主张观点</header><div class="evidence-body"><strong class="reading-mark">貞</strong><p>释作“占问”，在同版卜辞中承担贞问谓语。</p><p class="subtle">引用：合集 6057 正，同版第 3、7 辞例</p></div></article><article class="evidence-column"><header>反证材料</header><div class="evidence-body"><strong class="reading-mark">鼎</strong><p>残笔下部仍可能保留鼎足，旧拓本轮廓比新扫描更清楚。</p><p class="subtle">引用：旧拓摹本 1936-14，图版 8</p></div></article></div>
        <h2 class="section-title review-section">评议记录</h2><div class="timeline"><div class="timeline-item"><h3>周珩 · 建议保留并列观点</h3><p>材料不足以排除旧释，先进入争议流程。</p></div><div class="timeline-item"><h3>林研 · 补充同版证据</h3><p>新增两条同版辞例和出处可靠性说明。</p></div></div>
        <div class="review-actions"><button class="button"><RotateCcw :size="16" />退回修改</button><button class="button danger"><MessageSquareWarning :size="16" />发起争议</button><button class="button primary"><Check :size="16" />通过并保留观点</button></div>
      </div>
    </div>
  </section>
</template>
