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

    <main class="mx-auto flex w-full max-w-5xl flex-1 items-center px-4 py-6 md:px-8">
      <div class="grid w-full overflow-hidden rounded-2xl border bg-card shadow-xl shadow-black/5 lg:grid-cols-2">
        <section class="relative hidden flex-col justify-center overflow-hidden bg-gradient-to-br from-zinc-950 via-zinc-900 to-zinc-800 p-10 text-zinc-50 lg:flex">
          <div class="pointer-events-none absolute -top-24 -right-16 size-64 rounded-full bg-white/5 blur-2xl" />
          <div class="pointer-events-none absolute -bottom-24 -left-16 size-64 rounded-full bg-white/5 blur-2xl" />
          <div class="relative">
            <div class="mb-4 flex size-10 items-center justify-center rounded-xl bg-white/10">
              <Waypoints class="size-5" />
            </div>
            <h1 class="mb-6 max-w-sm text-2xl leading-snug font-semibold tracking-tight text-white">
              {{ t('info-tagline') }}
            </h1>
            <ul class="space-y-2.5">
              <li
                v-for="index in 9"
                :key="index"
                class="flex items-start gap-2.5 text-[13px] leading-relaxed text-zinc-300"
              >
                <span class="mt-2 size-1.5 shrink-0 rounded-full bg-zinc-400" />
                <span>{{ t(`info-feature${index}`) }}</span>
              </li>
            </ul>
          </div>
        </section>

        <section class="flex items-center justify-center p-7 sm:p-10 md:p-12">
          <form class="w-full max-w-sm space-y-5" @submit.prevent="submit">
            <div class="space-y-1.5">
              <h2 class="text-xl font-semibold tracking-tight">{{ t('word-login') }}</h2>
              <p class="text-sm text-muted-foreground">NPS Admin</p>
            </div>

            <div class="space-y-4">
              <div class="space-y-1.5">
                <Label for="username">{{ t('word-username') }}</Label>
                <Input
                  id="username"
                  v-model="form.username"
                  name="username"
                  autocomplete="username"
                  :placeholder="t('word-username')"
                  required
                />
              </div>
              <div class="space-y-1.5">
                <Label for="password">{{ t('word-password') }}</Label>
                <Input
                  id="password"
                  v-model="form.password"
                  type="password"
                  name="password"
                  autocomplete="current-password"
                  :placeholder="t('word-password')"
                  required
                />
              </div>
              <div v-if="boot.openCaptcha" class="space-y-2">
                <Label for="captcha">{{ t('word-captcha') }}</Label>
                <div class="flex items-center gap-3">
                  <a v-if="captchaImage" href="javascript:void(0)" class="shrink-0 overflow-hidden rounded-md border" @click="refreshCaptcha">
                    <img :src="captchaImage" alt="captcha" class="h-10 w-auto" />
                  </a>
                  <Input
                    id="captcha"
                    v-model="form.captcha"
                    name="captcha"
                    autocomplete="off"
                    :placeholder="t('word-captcha')"
                    required
                  />
                </div>
              </div>
            </div>

            <Button type="submit" class="w-full" size="lg" :disabled="loading">
              <Loader2 v-if="loading" class="size-4 animate-spin" />
              {{ t('word-login') }}
            </Button>

            <template v-if="boot.allowUserRegister">
              <p class="text-center text-xs text-muted-foreground">{{ t('info-noaccount') }}</p>
              <a
                :href="apiUrl('/login/register')"
                :class="buttonVariants({ variant: 'outline' })"
                class="w-full"
              >{{ t('word-register') }}</a>
            </template>
          </form>
        </section>
      </div>
    </main>

    <footer class="flex flex-wrap items-center justify-between gap-2 px-5 pb-5 text-xs text-muted-foreground md:px-8">
      <div>
        <span class="font-medium text-foreground">{{ t('word-copyright') }}</span>
        NPS &copy; 2018-2020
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
import { boot, apiUrl } from '@/lib/bootstrap'
import { post } from '@/lib/api'
import { langreply, t } from '@/lib/i18n'

const form = reactive({
  username: '',
  password: '',
  captcha: '',
})
const loading = ref(false)
const captchaImage = ref(boot.captchaImageUrl || '')
const captchaId = ref(boot.captchaId || '')
const captchaFieldName = boot.captchaFieldName || 'captcha_id'

async function refreshCaptcha() {
  try {
    const res = await post('/login/captcha')
    if (res.status) {
      captchaId.value = res.captchaId || ''
      captchaImage.value = res.captchaImageUrl || ''
      form.captcha = ''
    }
  } catch (e) {
    // Keep the current captcha when refreshing fails; the next submit will
    // surface the verification error from the server.
  }
}

async function submit() {
  if (loading.value) return
  loading.value = true
  try {
    const payload = {
      username: form.username,
      password: form.password,
    }
    if (boot.openCaptcha) {
      payload.captcha = form.captcha
      payload[captchaFieldName] = captchaId.value
    }
    const res = await post('/login/verify', payload)
    if (res.status) {
      window.location.href = apiUrl('/index/index')
    } else {
      toast.error(langreply(res.msg) || 'login failed')
      if (boot.openCaptcha) await refreshCaptcha()
    }
  } catch (e) {
    toast.error(e.message || 'login failed')
  } finally {
    loading.value = false
  }
}
</script>
