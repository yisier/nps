<template>
  <div class="page-container">
    <Card class="mx-auto max-w-lg gap-0 py-0">
      <CardContent class="flex flex-col items-center gap-4 p-10 text-center">
        <div class="flex size-12 items-center justify-center rounded-full bg-muted text-muted-foreground">
          <FileQuestion class="size-5" />
        </div>
        <div class="space-y-1">
          <h1 class="text-xl font-semibold">404</h1>
          <p class="text-sm text-muted-foreground">{{ t('word-norecords') }}</p>
        </div>
        <Button @click="router.push('/index')">
          <ArrowLeft class="size-4" />
          {{ t('word-dashboard') }}
        </Button>
      </CardContent>
    </Card>
  </div>
</template>

<script setup>
import { useRouter } from 'vue-router'
import { ArrowLeft, FileQuestion } from 'lucide-vue-next'
import { Card, CardContent } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import { t } from '@/lib/i18n'

const router = useRouter()
</script>
