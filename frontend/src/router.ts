import { createRouter, createWebHistory } from 'vue-router'

export const router = createRouter({
  history: createWebHistory(),
  scrollBehavior: (_to, _from, saved) => saved ?? { top: 0 },
  routes: [
    { path: '/', component: () => import('./pages/HomePage.vue') },
    { path: '/settings', component: () => import('./pages/SettingsPage.vue') },
    { path: '/folders/:id', component: () => import('./pages/FolderPage.vue') },
    { path: '/folders/:id/datasources', component: () => import('./pages/DataSourcesPage.vue') },
    { path: '/folders/:id/quick-quiz', component: () => import('./pages/QuizBuilderPage.vue'), props: { saved: false } },
    { path: '/folders/:id/create-quiz', component: () => import('./pages/QuizBuilderPage.vue'), props: { saved: true } },
    { path: '/folders/:id/report', component: () => import('./pages/ReportPage.vue') },
    { path: '/attempts/:id', component: () => import('./pages/QuizSessionPage.vue') },
    { path: '/attempts/:id/results', component: () => import('./pages/ResultsPage.vue') },
    { path: '/:pathMatch(.*)*', redirect: '/' },
  ],
})
