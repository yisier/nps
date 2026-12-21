<template>
  <RouterView />
  <Toaster position="top-right" rich-colors close-button />
</template>

<script setup>
import { watchEffect } from 'vue'
import { useRoute } from 'vue-router'
import { Toaster } from 'vue-sonner'
import { language, t } from '@/lib/i18n'

const route = useRoute()

watchEffect(() => {
  const key = route.meta.titleKey || (route.path === '/login' ? 'title-login' : route.path === '/register' ? 'title-register' : 'title-admin')
  document.title = t(key)
  document.documentElement.lang = language.value
})
</script>
