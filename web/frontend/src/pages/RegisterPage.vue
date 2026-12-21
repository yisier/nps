<template>
  <div class="flex min-h-screen flex-col bg-muted/30">
    <header class="flex items-center justify-between px-5 py-4 md:px-8">
      <a :href="apiUrl('/login/index')" class="flex items-center gap-2 text-foreground no-underline">
        <span class="flex size-8 items-center justify-center rounded-lg bg-primary text-primary-foreground">
          <Waypoints class="size-4" />
        </span>
        <span class="text-lg font-semibold tracking-tight">NPS</span>
      </a>
      <LanguageMenu />
    </header>

    <main class="flex flex-1 items-center justify-center px-4 py-6">
      <form class="w-full max-w-md space-y-5 rounded-2xl border bg-card p-7 shadow-xl shadow-black/5 sm:p-8" @submit.prevent="submit">
        <div class="space-y-1.5 text-center">
          <h1 class="text-2xl font-bold tracking-tight">NPS</h1>
          <h2 class="text-base font-semibold">{{ t('info-register') }}</h2>
          <p class="text-sm text-muted-foreground">{{ t('info-createaccount') }}</p>
        </div>

        <div class="space-y-4">
          <div class="space-y-1.5">
            <Label for="reg-username">{{ t('word-username') }}</Label>
            <Input
              id="reg-username"
              v-model="form.username"
              name="username"
              autocomplete="username"
              :placeholder="t('word-username')"
              required
            />
          </div>
          <div class="space-y-1.5">
            <Label for="reg-password">{{ t('word-password') }}</Label>
            <Input
              id="reg-password"
              v-model="form.password"
              type="password"
              name="password"
              autocomplete="new-password"
              :placeholder="t('word-password')"
              required
            />
          </div>
        </div>

        <Button type="submit" class="w-full" size="lg" :disabled="loading">
          <Loader2 v-if="loading" class="size-4 animate-spin" />
          {{ t('word-register') }}
        </Button>

        <p class="text-center text-xs text-muted-foreground">{{ t('info-haveaccount') }}</p>
        <a
          :href="apiUrl('/login/index')"
          :class="buttonVariants({ variant: 'outline' })"
          class="w-full"
        >{{ t('word-login') }}</a>
      </form>
    </main>

    <footer class="flex flex-wrap items-center justify-between gap-2 px-5 pb-5 text-xs text-muted-foreground md:px-8">
      <div>
        <span class="font-medium text-foreground">{{ t('word-copyright') }}</span>
        NPS &copy; 2018-2019
      </div>
      <div>
        {{ t('word-readmore') }}
        <a href="https://yisier.github.io/nps/" target="_blank" rel="noopener noreferrer" class="font-medium text-foreground hover:underline">{{ t('word-go') }}</a>
      </div>
    </footer>
  </div>
</template>

<script setup>
import { reactive, ref } from 'vue'
import { toast } from 'vue-sonner'
import { Loader2, Waypoints } from 'lucide-vue-next'
import { Button, buttonVariants } from '@/components/ui/button'
import { Input, Label } from '@/components/ui/form'
import LanguageMenu from '@/components/LanguageMenu.vue'
import { apiUrl } from '@/lib/bootstrap'
import { post } from '@/lib/api'
import { langreply, t } from '@/lib/i18n'

const form = reactive({ username: '', password: '' })
const loading = ref(false)

async function submit() {
  if (loading.value) return
  loading.value = true
  try {
    const res = await post('/login/register', {
      username: form.username,
      password: form.password,
    })
    toast.message(langreply(res.msg) || '')
    if (res.status) {
      window.location.href = apiUrl('/login/index')
    }
  } catch (e) {
    toast.error(e.message || 'register failed')
  } finally {
    loading.value = false
  }
}
</script>
