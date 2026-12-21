<template>
  <div class="min-w-0 space-y-1.5" :class="spanClass">
    <Label :for="forId" class="gap-1 text-xs leading-none font-medium text-foreground">
      <span>{{ label }}</span>
      <span v-if="required" class="text-destructive">*</span>
    </Label>
    <slot />
    <p v-if="hint" class="text-[11px] leading-snug text-muted-foreground">{{ hint }}</p>
  </div>
</template>

<script setup>
import { Label } from '@/components/ui/form'

defineProps({
  label: { type: String, default: '' },
  forId: { type: String, default: undefined },
  required: { type: Boolean, default: false },
  hint: { type: String, default: '' },
  spanClass: { type: String, default: '' },
})
</script>
