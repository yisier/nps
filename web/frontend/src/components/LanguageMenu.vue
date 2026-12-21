<template>
  <DropdownMenu>
    <DropdownMenuTrigger as-child>
      <Button variant="outline" size="sm" class="h-8 gap-1.5 px-2.5 font-normal">
        <Globe class="size-3.5 opacity-70" />
        <span class="hidden sm:inline">{{ currentLabel }}</span>
        <ChevronDown class="size-3.5 opacity-50" />
      </Button>
    </DropdownMenuTrigger>
    <DropdownMenuContent align="end" class="min-w-36">
      <DropdownMenuItem
        v-for="item in options"
        :key="item.code"
        class="cursor-pointer gap-2"
        @select="choose(item.code)"
      >
        <img
          :src="flagUrl(item.code)"
          :alt="item.label"
          class="h-3 w-4 rounded-[2px] object-cover"
          @error="onFlagError"
        />
        <span class="flex-1">{{ item.label }}</span>
        <Check v-if="language === item.code" class="size-3.5" />
      </DropdownMenuItem>
    </DropdownMenuContent>
  </DropdownMenu>
</template>

<script setup>
import { computed } from 'vue'
import { Check, ChevronDown, Globe } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuTrigger,
  DropdownMenuContent,
  DropdownMenuItem,
} from '@/components/ui/dropdown-menu'
import { language, languageOptions, setLanguage } from '@/lib/i18n'
import { staticUrl } from '@/lib/bootstrap'

const options = languageOptions
const currentLabel = computed(() => options.value.find((item) => item.code === language.value)?.label || language.value)

function choose(code) {
  setLanguage(code)
}

function flagUrl(code) {
  return staticUrl(`/static/img/flag/${code}.png`)
}

function onFlagError(event) {
  event.target.style.display = 'none'
}
</script>
