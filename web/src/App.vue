<script setup lang="ts">
import { Archive, BookOpenText, ClipboardCheck, FolderKanban, GitCompareArrows, Search, Share2 } from 'lucide-vue-next'
import { useWorkspaceStore } from './stores/workspace'

const store = useWorkspaceStore()
</script>

<template>
  <div class="app-shell">
    <aside class="sidebar">
      <div class="brand"><span class="brand-mark">文</span><span><strong>古文字证据库</strong><small>离线研究工作台</small></span></div>
      <nav aria-label="主导航">
        <RouterLink to="/library" class="nav-link"><BookOpenText :size="18" aria-hidden="true" /><span>资料库</span></RouterLink>
        <RouterLink to="/annotations" class="nav-link"><Archive :size="18" aria-hidden="true" /><span>图像标注</span></RouterLink>
        <RouterLink to="/review" class="nav-link"><ClipboardCheck :size="18" aria-hidden="true" /><span>审核工作台</span><b v-if="store.pendingReviews">{{ store.pendingReviews }}</b></RouterLink>
        <RouterLink to="/compare" class="nav-link"><GitCompareArrows :size="18" aria-hidden="true" /><span>观点比较</span></RouterLink>
        <RouterLink to="/search" class="nav-link"><Search :size="18" aria-hidden="true" /><span>检索收藏</span></RouterLink>
        <RouterLink to="/exports" class="nav-link"><Share2 :size="18" aria-hidden="true" /><span>导出中心</span></RouterLink>
        <RouterLink to="/projects" class="nav-link"><FolderKanban :size="18" aria-hidden="true" /><span>研究项目</span><b v-if="store.dueTasks">{{ store.dueTasks }}</b></RouterLink>
      </nav>
      <div class="sidebar-foot"><span class="avatar">林</span><span><strong>林研</strong><small>研究者</small></span></div>
    </aside>
    <main class="workspace">
      <RouterView v-slot="{ Component, route }">
        <header class="topbar"><div><span class="crumb">{{ store.projectName }}</span><h1>{{ route.meta.title }}</h1></div><div class="sync-state"><i></i>本地数据已同步</div></header>
        <component :is="Component" />
      </RouterView>
    </main>
  </div>
</template>
