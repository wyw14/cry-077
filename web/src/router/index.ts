import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'

const researchRoutes: RouteRecordRaw[] = [
  { path: '/', name: 'home', redirect: { name: 'library' } },
  {
    path: '/library',
    name: 'library',
    component: () => import('../pages/LibraryPage.vue'),
    meta: { title: '资料库' },
  },
  {
    path: '/annotations',
    name: 'annotations',
    component: () => import('../pages/AnnotationPage.vue'),
    meta: { title: '图像标注' },
  },
  {
    path: '/review',
    name: 'review',
    component: () => import('../pages/ReviewPage.vue'),
    meta: { title: '审核工作台' },
  },
  {
    path: '/compare',
    name: 'compare',
    component: () => import('../pages/ComparePage.vue'),
    meta: { title: '观点比较' },
  },
  {
    path: '/search',
    name: 'search',
    component: () => import('../pages/SearchPage.vue'),
    meta: { title: '检索收藏' },
  },
  {
    path: '/exports',
    name: 'exports',
    component: () => import('../pages/ExportPage.vue'),
    meta: { title: '导出中心' },
  },
  {
    path: '/projects',
    name: 'projects',
    component: () => import('../pages/ProjectPage.vue'),
    meta: { title: '研究项目' },
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes: researchRoutes,
  scrollBehavior: () => ({ left: 0, top: 0 }),
})

router.afterEach((route) => {
  const title = typeof route.meta.title === 'string' ? route.meta.title : '古文字证据库'
  document.title = `${title} | 古文字证据库`
})

export default router
