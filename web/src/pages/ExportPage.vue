<script setup lang="ts">
import { ref } from 'vue'
import { Download, FileJson, ShieldCheck } from 'lucide-vue-next'
import StatusBadge from '../components/StatusBadge.vue'

const fields = ref(['字形', '字系', '年代', '出处', '释读', '证据', '版权说明'])
const allFields = ['字形', '字系', '年代', '出处', '释读', '证据', '存疑等级', '审核状态', '版权说明']
</script>

<template>
  <section class="page">
    <div class="export-layout"><div class="export-builder"><div class="builder-head"><FileJson :size="19" /><div><strong>新建受控导出</strong><span>只生成本地文件，敏感字段按权限脱敏</span></div></div><div class="form-grid"><div class="form-row"><label>资料范围</label><select class="select"><option>当前项目 · 4 条字形</option><option>我的收藏 · 核心释读</option></select></div><div class="form-row"><label>文件格式</label><div class="segmented"><button class="active">CSV</button><button>JSON</button></div></div><div class="form-row"><label>导出字段</label><div class="field-options"><label v-for="field in allFields" :key="field"><input v-model="fields" type="checkbox" :value="field" />{{ field }}</label></div></div><div class="form-row"><label>研究用途说明</label><textarea class="textarea">用于项目组内部的字形释读对照与阶段性成果复核。</textarea></div><label class="check-control"><input type="checkbox" />包含受限附件元数据（需策展人权限）</label><button class="button primary"><Download :size="16" />创建导出任务</button></div></div><aside class="export-history"><h2 class="section-title">最近导出</h2><article><div><strong>oracle-readings-0822.csv</strong><span>4 条记录 · 7 个字段</span></div><StatusBadge label="可下载" tone="success" /></article><article><div><strong>review-evidence-0820.json</strong><span>12 条记录 · 已于昨日过期</span></div><StatusBadge label="已过期" tone="neutral" /></article><div class="control-note"><ShieldCheck :size="18" /><p>导出会写入审计日志并附带版权说明，到期文件由本地清理任务移除。</p></div></aside></div>
  </section>
</template>
