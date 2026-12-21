import { createRouter, createWebHashHistory } from 'vue-router'
import { boot } from '@/lib/bootstrap'
import { mapLegacyRoute } from '@/lib/legacy'
import AppShell from '@/components/AppShell.vue'
import LoginPage from '@/pages/LoginPage.vue'
import RegisterPage from '@/pages/RegisterPage.vue'
import DashboardPage from '@/pages/DashboardPage.vue'
import ClientListPage from '@/pages/ClientListPage.vue'
import ClientFormPage from '@/pages/ClientFormPage.vue'
import TunnelListPage from '@/pages/TunnelListPage.vue'
import TunnelFormPage from '@/pages/TunnelFormPage.vue'
import HostListPage from '@/pages/HostListPage.vue'
import HostFormPage from '@/pages/HostFormPage.vue'
import GlobalPage from '@/pages/GlobalPage.vue'
import HelpPage from '@/pages/HelpPage.vue'
import NotFoundPage from '@/pages/NotFoundPage.vue'

const routes = [
  {
    path: '/login',
    name: 'login',
    component: LoginPage,
    meta: { public: true, titleKey: 'title-login' },
  },
  {
    path: '/register',
    name: 'register',
    component: RegisterPage,
    meta: { public: true, titleKey: 'title-register' },
  },
  {
    path: '/',
    component: AppShell,
    children: [
      { path: '', redirect: '/index' },
      {
        path: 'index',
        name: 'index',
        component: DashboardPage,
        meta: { menu: 'index', titleKey: 'title-admin' },
      },
      {
        path: 'clients',
        name: 'clients',
        component: ClientListPage,
        meta: { menu: 'client', titleKey: 'page-clientlist' },
      },
      {
        path: 'clients/add',
        name: 'client-add',
        component: ClientFormPage,
        meta: { menu: 'client', titleKey: 'page-clientadd' },
      },
      {
        path: 'clients/:id/edit',
        name: 'client-edit',
        component: ClientFormPage,
        meta: { menu: 'client', titleKey: 'page-clientedit' },
      },
      {
        path: 'tunnels/add',
        name: 'tunnel-add',
        component: TunnelFormPage,
        meta: { titleKey: 'page-add' },
      },
      {
        path: 'tunnels/:id/edit',
        name: 'tunnel-edit',
        component: TunnelFormPage,
        meta: { titleKey: 'page-edit' },
      },
      {
        path: 'tunnels/:type',
        name: 'tunnels',
        component: TunnelListPage,
        meta: { titleKey: 'scheme-tcp' },
      },
      {
        path: 'hosts',
        name: 'hosts',
        component: HostListPage,
        meta: { menu: 'host', titleKey: 'page-hostlist' },
      },
      {
        path: 'hosts/add',
        name: 'host-add',
        component: HostFormPage,
        meta: { menu: 'host', titleKey: 'page-hostadd' },
      },
      {
        path: 'hosts/:id/edit',
        name: 'host-edit',
        component: HostFormPage,
        meta: { menu: 'host', titleKey: 'page-hostedit' },
      },
      {
        path: 'global',
        name: 'global',
        component: GlobalPage,
        meta: { menu: 'global', titleKey: 'word-globalparam' },
      },
      {
        path: 'help',
        name: 'help',
        component: HelpPage,
        meta: { menu: 'help', titleKey: 'word-help' },
      },
      {
        path: ':pathMatch(.*)*',
        name: 'not-found',
        component: NotFoundPage,
        meta: { titleKey: 'title-admin' },
      },
    ],
  },
]

// Resolve legacy server paths before the hash history captures the initial URL.
mapLegacyRoute()

const router = createRouter({
  history: createWebHashHistory(),
  routes,
  scrollBehavior() {
    return { top: 0 }
  },
})

router.beforeEach((to) => {
  const isPublic = to.matched.some((record) => record.meta.public)
  if (!boot.authenticated && !isPublic) {
    return { path: '/login' }
  }
  if (boot.authenticated && (to.path === '/login' || to.path === '/register')) {
    return { path: '/index' }
  }
  return true
})

export default router
