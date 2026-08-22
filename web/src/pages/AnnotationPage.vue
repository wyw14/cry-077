<script setup lang="ts">
import { computed, ref } from 'vue'
import { Minus, Plus, RotateCcw, Save } from 'lucide-vue-next'
import StatusBadge from '../components/StatusBadge.vue'
import { useWorkspaceStore } from '../stores/workspace'
const store = useWorkspaceStore()
const zoom = ref(1.25)
const zoomLabel = computed(() => `${Math.round(zoom.value * 100)}%`)
const changeZoom = (delta: number) => { zoom.value = Math.min(2, Math.max(.75, zoom.value + delta)) }
</script>

<template>
  <section class="page">
    <div class="page-toolbar"><div class="toolbar-group"><StatusBadge label="锚点已确认" tone="success" /><span class="subtle">{{ store.activeGlyph?.source }}</span></div><div class="toolbar-group"><button class="button"><Save :size="16" />保存草稿</button><button class="button primary">提交审核</button></div></div>
    <div class="split-view">
      <div class="image-stage">
        <div class="stage-toolbar"><strong>{{ store.activeGlyph?.canonical }} · 局部标注</strong><div class="toolbar-group"><button class="icon-button" title="缩小" @click="changeZoom(-.25)"><Minus :size="16" /></button><span class="subtle zoom-label">{{ zoomLabel }}</span><button class="icon-button" title="放大" @click="changeZoom(.25)"><Plus :size="16" /></button><button class="icon-button" title="重置视图" @click="zoom = 1"><RotateCcw :size="16" /></button></div></div>
        <div class="source-image"><img src="/demo-glyph.jpg" alt="甲骨实物局部图像" :style="{ transform: `scale(${zoom})` }" /><div class="anchor-box"><span>字形主体 · 已确认</span></div></div>
      </div>
      <div class="detail-pane">
        <h2 class="section-title">标注内容</h2>
        <div class="form-grid">
          <div class="form-row"><label>标注类型</label><select class="select"><option>释读</option><option>字形</option><option>释义</option><option>出处</option></select></div>
          <div class="form-row"><label>释义候选</label><div class="candidate-list"><article class="candidate"><strong>貞</strong><p>释作“占问”，此处为贞人行占的动词。</p><footer>存疑等级：较确定 · 3 项证据</footer></article><article class="candidate"><strong>鼎</strong><p>保留旧释，字形下部与同期“鼎”形近。</p><footer>存疑等级：存疑 · 2 项证据</footer></article></div></div>
          <div class="form-row"><label>引用证据</label><select class="select"><option>合集 6057 正 · 同版辞例</option><option>英藏 124 · 平行字形</option></select></div>
          <div class="form-row"><label>研究备注</label><textarea class="textarea">锚点覆盖残笔右缘，需与旧拓本对看。两个释读均保留，等待专家评议。</textarea></div>
        </div>
      </div>
    </div>
  </section>
</template>
