<template>
  <TooltipProvider>
  <div class="flex min-h-screen bg-muted/30">
    <div
      v-if="mobileOpen"
      class="fixed inset-0 z-40 bg-black/40 backdrop-blur-[1px] lg:hidden"
      @click="mobileOpen = false"
    />

    <aside
      :class="
        cn(
          'fixed inset-y-0 left-0 z-50 flex w-60 flex-col border-r bg-sidebar text-sidebar-foreground transition-all duration-200 lg:static lg:z-auto',
          collapsed ? 'lg:w-[68px]' : 'lg:w-60',
          mobileOpen ? 'translate-x-0' : '-translate-x-full lg:translate-x-0'
        )
      "
    >
      <div
        class="flex h-14 shrink-0 items-center gap-2.5 border-b px-4"
        :class="collapsed && 'lg:justify-center lg:px-2'"
      >
        <div class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-primary text-primary-foreground">
          <Waypoints class="size-4" />
        </div>
        <div class="min-w-0 leading-tight" :class="collapsed && 'lg:hidden'">
          <div class="truncate text-sm font-semibold tracking-tight">NPS</div>
          <div class="truncate text-[11px] text-muted-foreground">
            {{ boot.isAdmin ? t('word-admin') : boot.username || t('word-client') }}
          </div>
        </div>
      </div>

      <div class="flex-1 overflow-y-auto p-2.5">
        <nav class="flex flex-col gap-0.5">
          <template v-for="item in primaryItems" :key="item.key">
            <Tooltip v-if="collapsed" :delay-duration="200">
              <TooltipTrigger as-child>
                <RouterLink
                  :to="item.to"
                  :class="
                    cn(
                      'flex h-9 w-full items-center justify-center rounded-md text-muted-foreground transition-colors hover:bg-sidebar-accent hover:text-sidebar-accent-foreground',
                      isActive(item) && 'bg-primary text-primary-foreground hover:bg-primary hover:text-primary-foreground'
                    )
                  "
                >
                  <component :is="item.icon" class="size-4" />
                </RouterLink>
              </TooltipTrigger>
              <TooltipContent side="right">{{ item.label }}</TooltipContent>
            </Tooltip>
            <RouterLink
              v-else
              :to="item.to"
              :class="
                cn(
                  'flex h-9 items-center gap-2.5 rounded-md px-2.5 text-[13px] font-medium text-muted-foreground transition-colors hover:bg-sidebar-accent hover:text-sidebar-accent-foreground',
                  isActive(item) && 'bg-primary text-primary-foreground shadow-xs hover:bg-primary hover:text-primary-foreground'
                )
              "
            >
              <component :is="item.icon" class="size-4 shrink-0" />
              <span class="truncate">{{ item.label }}</span>
            </RouterLink>
          </template>

          <Separator class="my-2" />

          <template v-for="item in secondaryItems" :key="item.key">
            <Tooltip v-if="collapsed" :delay-duration="200">
              <TooltipTrigger as-child>
                <RouterLink
                  :to="item.to"
                  :class="
                    cn(
                      'flex h-9 w-full items-center justify-center rounded-md text-muted-foreground transition-colors hover:bg-sidebar-accent hover:text-sidebar-accent-foreground',
                      isActive(item) && 'bg-primary text-primary-foreground hover:bg-primary hover:text-primary-foreground'
                    )
                  "
                >
                  <component :is="item.icon" class="size-4" />
                </RouterLink>
              </TooltipTrigger>
              <TooltipContent side="right">{{ item.label }}</TooltipContent>
            </Tooltip>
            <component
              :is="item.external ? 'a' : RouterLink"
              v-else
              :to="item.external ? undefined : item.to"
              :href="item.external ? item.href : undefined"
              :target="item.external ? '_blank' : undefined"
              :rel="item.external ? 'noopener noreferrer' : undefined"
              :class="
                cn(
                  'flex h-9 items-center gap-2.5 rounded-md px-2.5 text-[13px] font-medium text-muted-foreground transition-colors hover:bg-sidebar-accent hover:text-sidebar-accent-foreground',
                  isActive(item) && 'bg-primary text-primary-foreground shadow-xs hover:bg-primary hover:text-primary-foreground'
                )
              "
            >
              <component :is="item.icon" class="size-4 shrink-0" />
              <span class="truncate">{{ item.label }}</span>
            </component>
          </template>
        </nav>
      </div>

      <div class="border-t p-2.5" :class="collapsed && 'lg:px-2'">
        <div
          class="flex items-center gap-2.5 rounded-lg bg-background/70 px-2.5 py-2"
          :class="collapsed && 'lg:justify-center lg:px-0'"
        >
          <div class="flex size-8 shrink-0 items-center justify-center rounded-full bg-muted text-muted-foreground">
            <UserRound v-if="!boot.isAdmin" class="size-4" />
            <ShieldCheck v-else class="size-4" />
          </div>
          <div class="min-w-0 flex-1 leading-tight" :class="collapsed && 'lg:hidden'">
            <div class="truncate text-xs font-medium">
              {{ boot.isAdmin ? t('word-admin') : boot.username || t('word-client') }}
            </div>
            <div class="truncate text-[11px] text-muted-foreground">
              {{ boot.isAdmin ? t('word-system') : t('word-client') }} · v{{ boot.version }}
            </div>
          </div>
        </div>
      </div>
    </aside>

    <div class="flex min-w-0 flex-1 flex-col">
      <header
        class="sticky top-0 z-30 flex h-14 items-center gap-2 border-b bg-background/90 px-4 backdrop-blur supports-[backdrop-filter]:bg-background/80 md:px-6"
      >
        <Button variant="ghost" size="icon-sm" class="lg:hidden" @click="mobileOpen = true">
          <PanelLeft class="size-4" />
          <span class="sr-only">Menu</span>
        </Button>
        <Button variant="ghost" size="icon-sm" class="hidden lg:inline-flex" @click="toggleCollapsed">
          <PanelLeft class="size-4" />
          <span class="sr-only">Toggle sidebar</span>
        </Button>

        <div class="hidden min-w-0 flex-1 items-center gap-2 text-sm text-muted-foreground md:flex">
          <span class="truncate">{{ t('word-welcome') }}</span>
          <a
            href="https://github.com/yisier/nps"
            target="_blank"
            rel="noopener noreferrer"
            class="font-medium text-foreground hover:underline"
          >NPS</a>
        </div>
        <div class="flex-1 md:hidden" />

        <LanguageMenu />

        <a
          :href="apiUrl('/login/out')"
          :class="buttonVariants({ variant: 'ghost', size: 'sm' })"
          class="text-muted-foreground hover:text-destructive"
        >
          <LogOut class="size-3.5" />
          <span class="hidden sm:inline">{{ t('word-logout') }}</span>
        </a>
      </header>

      <main class="flex-1">
        <RouterView :key="route.fullPath" />
      </main>

      <footer
        class="flex flex-wrap items-center justify-between gap-2 border-t bg-background/60 px-4 py-4 text-xs text-muted-foreground md:px-6"
      >
        <div>
          <span class="font-medium text-foreground">{{ t('word-copyright') }}</span>
          NPS &copy; 2018-2020
        </div>
        <div>
          {{ t('word-readmore') }}
          <a
            href="https://yisier.github.io/nps/"
            target="_blank"
            rel="noopener noreferrer"
            class="font-medium text-foreground hover:underline"
          >{{ t('word-go') }}</a>
        </div>
      </footer>
    </div>
  </div>
  </TooltipProvider>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import {
  ArrowLeftRight,
  Briefcase,
  EyeOff,
  Globe,
  HelpCircle,
  LayoutDashboard,
  Layers,
  Lightbulb,
  LogOut,
  Monitor,
  PanelLeft,
  Replace,
  Server,
  Settings,
  ShieldCheck,
  Shuffle,
  UserRound,
  Waypoints,
  Repeat2,
} from 'lucide-vue-next'
import { Button, buttonVariants } from '@/components/ui/button'
import { Separator } from '@/components/ui/controls'
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from '@/components/ui/misc'
import LanguageMenu from '@/components/LanguageMenu.vue'
import { boot, apiUrl } from '@/lib/bootstrap'
import { t } from '@/lib/i18n'
import { cn } from '@/lib/utils'

const route = useRoute()
const mobileOpen = ref(false)
const collapsed = ref(false)

try {
  collapsed.value = window.localStorage.getItem('nps_sidebar_collapsed') === '1'
} catch (e) {
  // ignore storage errors
}

function toggleCollapsed() {
  collapsed.value = !collapsed.value
  try {
    window.localStorage.setItem('nps_sidebar_collapsed', collapsed.value ? '1' : '0')
  } catch (e) {
    // ignore storage errors
  }
}

watch(
  () => route.fullPath,
  () => {
    mobileOpen.value = false
  }
)

const primaryItems = computed(() => [
  { key: 'index', to: '/index', label: t('word-dashboard'), icon: LayoutDashboard, menu: 'index' },
  { key: 'client', to: '/clients', label: t('word-client'), icon: Monitor, menu: 'client' },
  { key: 'host', to: '/hosts', label: t('scheme-host'), icon: Globe, menu: 'host' },
  { key: 'tcp', to: '/tunnels/tcp', label: t('scheme-tcp'), icon: ArrowLeftRight, type: 'tcp' },
  { key: 'udp', to: '/tunnels/udp', label: t('scheme-udp'), icon: Shuffle, type: 'udp' },
  { key: 'http', to: '/tunnels/http', label: t('scheme-httpproxy'), icon: Server, type: 'http' },
  { key: 'socks5', to: '/tunnels/socks5', label: t('scheme-socks5'), icon: Layers, type: 'socks5' },
  { key: 'secret', to: '/tunnels/secret', label: t('scheme-secret'), icon: EyeOff, type: 'secret' },
  { key: 'p2p', to: '/tunnels/p2p', label: t('scheme-p2p'), icon: Repeat2, type: 'p2p' },
  { key: 'file', to: '/tunnels/file', label: t('scheme-file'), icon: Briefcase, type: 'file' },
])

const secondaryItems = computed(() => [
  { key: 'global', to: '/global', label: t('word-globalparam'), icon: Settings, menu: 'global' },
  { key: 'help', to: '/help', label: t('word-help'), icon: Lightbulb, external: true, href: 'https://yisier.github.io/nps/' },
])

function isActive(item) {
  if (item.external) return false
  if (item.menu === 'index') return route.path === '/index' || route.path === '/'
  if (item.menu === 'client') {
    return (
      route.path.startsWith('/clients') ||
      (route.name === 'tunnels' && route.params.type === 'all')
    )
  }
  if (item.menu === 'host') return route.path.startsWith('/hosts')
  if (item.type) return route.name === 'tunnels' && route.params.type === item.type
  return route.meta.menu === item.menu
}
</script>

<style scoped>
/* keep tooltip provider available without wrapping the whole template */
</style>
