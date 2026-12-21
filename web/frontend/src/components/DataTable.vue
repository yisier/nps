<template>
  <div class="space-y-4">
    <div class="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
      <div class="flex flex-wrap items-center gap-2">
        <slot name="toolbar" />
      </div>

      <div class="flex flex-wrap items-center gap-2">
        <DropdownMenu v-if="showColumns">
          <DropdownMenuTrigger as-child>
            <Button variant="outline" size="sm" class="h-9 gap-1.5">
              <Columns3 class="size-3.5" />
              <span class="hidden sm:inline">{{ t('word-columns') }}</span>
              <ChevronDown class="size-3.5 opacity-50" />
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end" class="max-h-80 w-48 overflow-y-auto">
            <DropdownMenuLabel>{{ t('word-columns') }}</DropdownMenuLabel>
            <DropdownMenuSeparator />
            <DropdownMenuCheckboxItem
              v-for="column in columns"
              :key="column.key"
              :model-value="!hiddenKeys.includes(column.key)"
              @update:model-value="toggleColumn(column.key, $event)"
            >
              {{ column.label }}
            </DropdownMenuCheckboxItem>
          </DropdownMenuContent>
        </DropdownMenu>

        <Button v-if="showRefresh" variant="outline" size="icon" class="size-9" :disabled="loading" :title="t('word-refresh')" @click="$emit('refresh')">
          <RefreshCw :class="cn('size-3.5', loading && 'animate-spin')" />
        </Button>

        <div v-if="searchable" class="relative w-full sm:w-60">
          <Search class="pointer-events-none absolute top-1/2 left-2.5 size-3.5 -translate-y-1/2 text-muted-foreground" />
          <Input
            v-model="searchModel"
            class="h-9 pr-8 pl-8"
            :placeholder="t('word-search')"
            @input="onSearchInput"
          />
          <button
            v-if="searchModel"
            type="button"
            class="absolute top-1/2 right-2 -translate-y-1/2 rounded-sm p-0.5 text-muted-foreground hover:text-foreground"
            :aria-label="t('word-reset')"
            @click="clearSearch"
          >
            <X class="size-3.5" />
          </button>
        </div>
      </div>
    </div>

    <div class="relative rounded-lg border bg-card">
      <div v-if="loading && rows.length" class="absolute inset-0 z-10 flex items-center justify-center rounded-lg bg-background/60 backdrop-blur-[1px]">
        <Loader2 class="size-5 animate-spin text-muted-foreground" />
      </div>
      <Table>
        <TableHeader>
          <TableRow class="hover:bg-transparent">
            <TableHead v-if="expandable" class="w-10" />
            <TableHead v-if="selectable" class="w-10">
              <Checkbox
                :model-value="allSelected"
                :disabled="!rows.length"
                aria-label="Select all"
                @update:model-value="toggleAll"
              />
            </TableHead>
            <TableHead
              v-for="column in visibleColumns"
              :key="column.key"
              :class="column.headClass"
              :style="column.width ? { width: column.width } : undefined"
            >
              <button
                v-if="column.sortable"
                type="button"
                class="inline-flex items-center gap-1 text-xs font-medium text-muted-foreground transition-colors hover:text-foreground"
                @click="toggleSort(column)"
              >
                {{ column.label }}
                <ArrowUp v-if="sortBy === (column.sortKey || column.key) && sortOrder === 'asc'" class="size-3" />
                <ArrowDown v-else-if="sortBy === (column.sortKey || column.key) && sortOrder === 'desc'" class="size-3" />
                <ArrowUpDown v-else class="size-3 opacity-60" />
              </button>
              <span v-else>{{ column.label }}</span>
            </TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <template v-if="loading && !rows.length">
            <TableRow v-for="n in 3" :key="`sk-${n}`" class="hover:bg-transparent">
              <TableCell v-if="expandable" />
              <TableCell v-if="selectable" />
              <TableCell v-for="column in visibleColumns" :key="column.key">
                <Skeleton class="h-4 w-full max-w-28" />
              </TableCell>
            </TableRow>
          </template>
          <template v-else-if="rows.length">
            <template v-for="row in rows" :key="row[rowKey]">
              <TableRow :data-state="isSelected(row) ? 'selected' : undefined">
                <TableCell v-if="expandable" class="w-10 pr-0">
                  <Button variant="ghost" size="icon-sm" class="size-7" @click="toggleExpand(row)">
                    <ChevronRight :class="cn('size-3.5 transition-transform', isExpanded(row) && 'rotate-90')" />
                  </Button>
                </TableCell>
                <TableCell v-if="selectable" class="w-10">
                  <Checkbox
                    :model-value="isSelected(row)"
                    aria-label="Select row"
                    @update:model-value="toggleRow(row, $event)"
                  />
                </TableCell>
                <TableCell
                  v-for="column in visibleColumns"
                  :key="column.key"
                  :class="column.class"
                >
                  <slot :name="`cell-${column.key}`" :row="row" :value="row[column.key]">
                    {{ formatDefault(row[column.key]) }}
                  </slot>
                </TableCell>
              </TableRow>
              <TableRow v-if="isExpanded(row)" class="hover:bg-transparent">
                <TableCell :colspan="colspan" class="bg-muted/30 p-0 whitespace-normal">
                  <div class="px-4 py-3.5 sm:px-6">
                    <slot name="expanded" :row="row" />
                  </div>
                </TableCell>
              </TableRow>
            </template>
          </template>
          <TableRow v-else class="hover:bg-transparent">
            <TableCell :colspan="colspan" class="py-12 text-center text-sm text-muted-foreground">
              {{ t('word-norecords') }}
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
    </div>

    <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
      <div class="flex flex-wrap items-center gap-x-3 gap-y-2 text-xs text-muted-foreground">
        <span>{{ showingText }}</span>
        <div class="flex items-center gap-1.5">
          <span>{{ t('word-perpage') }}</span>
          <Select :model-value="String(pageSize)" @update:model-value="onPageSizeChange">
            <SelectTrigger class="h-8 w-[72px] px-2.5 text-xs">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem v-for="size in pageSizes" :key="size" :value="String(size)">
                {{ size }}
              </SelectItem>
            </SelectContent>
          </Select>
          <span>{{ t('word-items') }}</span>
        </div>
      </div>

      <div v-if="totalPages > 1" class="flex items-center gap-1">
        <Button
          variant="outline"
          size="icon-sm"
          :disabled="page <= 1 || loading"
          :title="t('word-prev')"
          @click="goPage(page - 1)"
        >
          <ChevronLeft class="size-3.5" />
        </Button>
        <template v-for="(item, idx) in pageItems" :key="`${item}-${idx}`">
          <span v-if="item === '...'" class="px-1 text-xs text-muted-foreground">…</span>
          <Button
            v-else
            :variant="item === page ? 'default' : 'outline'"
            size="icon-sm"
            class="text-xs"
            :disabled="loading"
            @click="goPage(item)"
          >
            {{ item }}
          </Button>
        </template>
        <Button
          variant="outline"
          size="icon-sm"
          :disabled="page >= totalPages || loading"
          :title="t('word-next')"
          @click="goPage(page + 1)"
        >
          <ChevronRight class="size-3.5" />
        </Button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, ref, watch, onBeforeUnmount } from 'vue'
import {
  ArrowDown,
  ArrowUp,
  ArrowUpDown,
  ChevronDown,
  ChevronLeft,
  ChevronRight,
  Columns3,
  Loader2,
  RefreshCw,
  Search,
  X,
} from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/form'
import { Checkbox } from '@/components/ui/controls'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import {
  DropdownMenu,
  DropdownMenuCheckboxItem,
  DropdownMenuContent,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { Skeleton } from '@/components/ui/misc'
import { t } from '@/lib/i18n'
import { cn } from '@/lib/utils'

const props = defineProps({
  rows: { type: Array, default: () => [] },
  total: { type: Number, default: 0 },
  loading: { type: Boolean, default: false },
  columns: { type: Array, required: true },
  rowKey: { type: String, default: 'Id' },
  selectable: { type: Boolean, default: false },
  selected: { type: Array, default: () => [] },
  expandable: { type: Boolean, default: false },
  expanded: { type: Array, default: () => [] },
  searchable: { type: Boolean, default: true },
  search: { type: String, default: '' },
  showColumns: { type: Boolean, default: true },
  showRefresh: { type: Boolean, default: true },
  page: { type: Number, default: 1 },
  pageSize: { type: Number, default: 20 },
  pageSizes: { type: Array, default: () => [20, 50, 100, 200] },
  sortBy: { type: String, default: '' },
  sortOrder: { type: String, default: '' },
})

const emit = defineEmits([
  'update:selected',
  'update:expanded',
  'update:search',
  'update:page',
  'update:pageSize',
  'sort',
  'refresh',
  'expand',
])

const hiddenKeys = ref([])
const searchModel = ref(props.search)
let searchTimer = null

watch(
  () => props.search,
  (value) => {
    if (value !== searchModel.value) searchModel.value = value
  }
)

const visibleColumns = computed(() =>
  props.columns.filter((column) => !hiddenKeys.value.includes(column.key))
)

const colspan = computed(
  () =>
    visibleColumns.value.length +
    (props.selectable ? 1 : 0) +
    (props.expandable ? 1 : 0)
)

const totalPages = computed(() => Math.max(1, Math.ceil((props.total || 0) / (props.pageSize || 20))))

const showingText = computed(() => {
  const total = props.total || 0
  const from = total === 0 ? 0 : Math.min(total, (props.page - 1) * props.pageSize + 1)
  const to = total === 0 ? 0 : Math.min(total, props.page * props.pageSize)
  return t('word-showing')
    .replace('{from}', String(from))
    .replace('{to}', String(to))
    .replace('{total}', String(total))
})

const pageItems = computed(() => {
  const pages = totalPages.value
  const current = props.page
  if (pages <= 7) return Array.from({ length: pages }, (_, i) => i + 1)
  const items = [1]
  if (current > 4) items.push('...')
  const start = Math.max(2, current - 1)
  const end = Math.min(pages - 1, current + 1)
  for (let i = start; i <= end; i++) items.push(i)
  if (current < pages - 3) items.push('...')
  items.push(pages)
  return items
})

const selectedSet = computed(() => new Set(props.selected))
const allSelected = computed(
  () => props.rows.length > 0 && props.rows.every((row) => selectedSet.value.has(row[props.rowKey]))
)

function isSelected(row) {
  return selectedSet.value.has(row[props.rowKey])
}

function toggleRow(row, checked) {
  const key = row[props.rowKey]
  const next = new Set(props.selected)
  if (checked) next.add(key)
  else next.delete(key)
  emit('update:selected', Array.from(next))
}

function toggleAll(checked) {
  if (checked) emit('update:selected', props.rows.map((row) => row[props.rowKey]))
  else emit('update:selected', [])
}

function isExpanded(row) {
  return props.expanded.includes(row[props.rowKey])
}

function toggleExpand(row) {
  const key = row[props.rowKey]
  const next = new Set(props.expanded)
  if (next.has(key)) next.delete(key)
  else next.add(key)
  emit('update:expanded', Array.from(next))
  emit('expand', row)
}

function toggleColumn(key, visible) {
  if (visible) {
    hiddenKeys.value = hiddenKeys.value.filter((item) => item !== key)
    return
  }
  const remaining = props.columns.length - hiddenKeys.value.length - 1
  if (remaining < 1) return
  if (!hiddenKeys.value.includes(key)) hiddenKeys.value = [...hiddenKeys.value, key]
}

function toggleSort(column) {
  const field = column.sortKey || column.key
  let order = 'asc'
  if (props.sortBy === field) {
    order = props.sortOrder === 'asc' ? 'desc' : 'asc'
  }
  emit('sort', { field, order })
}

function onSearchInput() {
  if (searchTimer) clearTimeout(searchTimer)
  searchTimer = setTimeout(() => emit('update:search', searchModel.value), 300)
}

function clearSearch() {
  searchModel.value = ''
  if (searchTimer) clearTimeout(searchTimer)
  emit('update:search', '')
}

function onPageSizeChange(value) {
  emit('update:pageSize', Number(value))
}

function goPage(page) {
  if (page < 1 || page > totalPages.value || page === props.page) return
  emit('update:page', page)
}

function formatDefault(value) {
  if (value === null || value === undefined) return ''
  return String(value)
}

onBeforeUnmount(() => {
  if (searchTimer) clearTimeout(searchTimer)
})
</script>
