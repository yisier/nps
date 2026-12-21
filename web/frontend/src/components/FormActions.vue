<template>
  <div class="flex items-center justify-end gap-2 pb-1">
    <RouterLink
      :to="cancelTo"
      :class="buttonVariants({ variant: 'outline', size: 'sm' })"
      class="min-w-16"
    >
      {{ t('word-cancel') }}
    </RouterLink>
    <Button type="submit" size="sm" :disabled="loading" class="min-w-24">
      <Loader2 v-if="loading" class="size-3.5 animate-spin" />
      <component :is="icon" v-else-if="icon" class="size-3.5" />
      {{ submitText }}
    </Button>
  </div>
</template>

<script setup>
import { Loader2 } from 'lucide-vue-next'
import { Button, buttonVariants } from '@/components/ui/button'
import { t } from '@/lib/i18n'

defineProps({
  cancelTo: { type: [String, Object], required: true },
  submitText: { type: String, default: '' },
  loading: { type: Boolean, default: false },
  icon: { type: [Object, Function], default: null },
})
</script>
