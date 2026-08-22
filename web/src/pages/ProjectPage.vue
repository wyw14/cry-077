<script setup lang="ts">
import { CalendarClock, CheckCircle2, Circle, Clock3, Plus, UserRound } from 'lucide-vue-next'
import StatusBadge from '../components/StatusBadge.vue'

type Tone = 'neutral' | 'warning' | 'success' | 'danger'
const tasks: Array<{ title: string; assignee: string; due: string; state: string; tone: Tone }> = [
  { title: '复核合集 6057 的并列释读', assignee: '周珩', due: '今天 18:00', state: '进行中', tone: 'warning' },
  { title: '确认源图替换后的 6 个锚点', assignee: '林研', due: '明天 12:00', state: '待开始', tone: 'neutral' },
  { title: '整理英藏 124 的版权说明', assignee: '陈澈', due: '8 月 25 日', state: '已提交', tone: 'success' },
]
</script>

<template>
  <section class="page"><div class="project-banner"><div><span class="subtle">当前研究项目</span><h2>殷墟卜辞释读计划</h2><p>围绕武丁至帝乙时期甲骨材料，协作整理字形、释读与可追溯证据。</p></div><button class="button primary"><Plus :size="16" />分派任务</button></div><div class="metric-strip"><div class="metric"><strong>4</strong><span>项目成员</span></div><div class="metric"><strong>86</strong><span>字形条目</span></div><div class="metric"><strong>12</strong><span>待审标注</span></div><div class="metric"><strong>4</strong><span>临近截止</span></div></div><div class="project-grid"><section><div class="section-heading"><h2 class="section-title">任务分派</h2><span class="subtle">按截止时间排序</span></div><article v-for="task in tasks" :key="task.title" class="task-row"><component :is="task.state === '已提交' ? CheckCircle2 : task.state === '进行中' ? Clock3 : Circle" :size="18" /><div><strong>{{ task.title }}</strong><span><UserRound :size="13" />{{ task.assignee }}<CalendarClock :size="13" />{{ task.due }}</span></div><StatusBadge :label="task.state" :tone="task.tone" /></article></section><aside class="deadline-panel"><h2 class="section-title">截止提醒</h2><div class="calendar-day"><strong>22</strong><span>八月 · 周六</span></div><ul><li><b>18:00</b><span>并列释读复核到期</span></li><li><b>20:00</b><span>审核队列日报生成</span></li></ul><h2 class="section-title member-title">成员</h2><div class="member-stack"><span>林</span><span>周</span><span>陈</span><span>顾</span></div></aside></div></section>
</template>
