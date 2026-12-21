<template>
  <div class="page-container">
    <Card class="gap-0 py-0">
      <CardHeader class="border-b px-5 py-4">
        <CardTitle>{{ title }}</CardTitle>
      </CardHeader>
      <CardContent class="p-4 sm:p-5">
        <DataTable
          v-model:selected="selectedIds"
          v-model:expanded="expandedIds"
          v-model:search="search"
          :rows="rows"
          :total="total"
          :loading="loading"
          :columns="columns"
          :page="page"
          :page-size="pageSize"
          :page-sizes="pageSizes"
          :sort-by="sortBy"
          :sort-order="sortOrder"
          selectable
          expandable
          row-key="Id"
          @update:page="onPageChange"
          @update:page-size="onPageSizeChange"
          @update:search="onSearch"
          @sort="onSort"
          @refresh="load"
        >
          <template #toolbar>
            <RouterLink
              :to="addLink"
              :class="buttonVariants({ variant: 'default', size: 'sm' })"
              class="h-9"
            >
              <Plus class="size-3.5" />
              {{ t('word-add') }}
            </RouterLink>
            <Button variant="destructive" size="sm" class="h-9" :disabled="loading" @click="askBatchDelete">
              <Trash2 class="size-3.5" />
              {{ t('word-batchdelete') }}
            </Button>
          </template>

          <template #cell-ClientId="{ row }">
            {{ row.Client?.Id }}-{{ row.Client?.Remark }}
          </template>

          <template #cell-VerifyKey="{ row }">
            <span class="font-mono text-xs">{{ row.Client?.VerifyKey || '' }}</span>
          </template>

          <template #cell-Mode="{ row }">
            <Badge variant="secondary">{{ modeLabel(row.Mode) }}</Badge>
          </template>

          <template #cell-address="{ row }">
            <a
              :href="`http://${boot.ip}:${row.Port}`"
              target="_blank"
              rel="noopener noreferrer"
              class="font-medium text-blue-600 hover:underline"
            >{{ boot.ip }}:{{ row.Port }}</a>
          </template>

          <template #cell-Target="{ row }">
            {{ row.Target?.TargetStr || '' }}
          </template>

          <template #cell-Status="{ row }">
            <Badge :variant="row.Status ? 'success' : 'muted'">
              {{ row.Status ? t('word-open') : t('word-close') }}
            </Badge>
          </template>

          <template #cell-RunStatus="{ row }">
            <Badge :variant="row.RunStatus ? 'success' : 'muted'">
              {{ row.RunStatus ? t('word-open') : t('word-close') }}
            </Badge>
          </template>

          <template #cell-IsConnect="{ row }">
            <Badge :variant="row.Client?.IsConnect ? 'success' : 'muted'">
              {{ row.Client?.IsConnect ? t('word-online') : t('word-offline') }}
            </Badge>
          </template>

          <template #cell-option="{ row }">
            <div class="flex items-center justify-center gap-1">
              <Button
                v-if="row.Status"
                variant="outline"
                size="icon-sm"
                class="size-7 text-amber-600 hover:bg-amber-50 hover:text-amber-700"
                :title="t('confirm.stop')"
                @click="askAction('stop', row)"
              >
                <Pause class="size-3.5" />
              </Button>
              <Button
                v-else
                variant="outline"
                size="icon-sm"
                class="size-7 text-blue-600 hover:bg-blue-50 hover:text-blue-700"
                :title="t('confirm.start')"
                @click="askAction('start', row)"
              >
                <Play class="size-3.5" />
              </Button>
              <Button
                variant="outline"
                size="icon-sm"
                class="size-7 text-destructive hover:bg-red-50 hover:text-destructive"
                :title="t('confirm.delete')"
                @click="askAction('delete', row)"
              >
                <Trash2 class="size-3.5" />
              </Button>
              <RouterLink
                :to="`/tunnels/${row.Id}/edit`"
                :class="buttonVariants({ variant: 'outline', size: 'icon-sm' })"
                class="size-7 text-emerald-600 hover:bg-emerald-50 hover:text-emerald-700"
                :title="t('page-edit')"
              >
                <Pencil class="size-3.5" />
              </RouterLink>
              <Button
                variant="outline"
                size="icon-sm"
                class="size-7 text-blue-600 hover:bg-blue-50 hover:text-blue-700"
                :title="t('confirm.copy')"
                @click="askAction('copy', row)"
              >
                <Copy class="size-3.5" />
              </Button>
            </div>
          </template>

          <template #expanded="{ row }">
            <div class="space-y-3">
              <div class="detail-grid">
                <div class="detail-item">
                  <b>{{ t('word-exportflow') }}</b>: {{ changeunit(row.Flow?.ExportFlow || 0) }}
                </div>
                <div class="detail-item">
                  <b>{{ t('word-inletflow') }}</b>: {{ changeunit(row.Flow?.InletFlow || 0) }}
                </div>
                <div class="detail-item">
                  <b>{{ t('word-crypt') }}</b>: {{ boolText(row.Client?.Cnf?.Crypt) }}
                </div>
                <div class="detail-item">
                  <b>{{ t('word-compress') }}</b>: {{ boolText(row.Client?.Cnf?.Compress) }}
                </div>
                <div class="detail-item">
                  <b>{{ t('word-basicusername') }}</b>: {{ row.Client?.Cnf?.U || '-' }}
                </div>
                <div class="detail-item">
                  <b>{{ t('word-basicpassword') }}</b>: {{ row.Client?.Cnf?.P || '-' }}
                </div>
                <div class="detail-item">
                  <b>{{ t('word-protoversion') }}</b>: {{ row.ProtoVersion || '-' }}
                </div>
              </div>

              <div v-if="commandsFor(row).length" class="space-y-2">
                <div v-for="cmd in commandsFor(row)" :key="cmd.label" class="command-row">
                  <b class="text-xs font-medium">{{ cmd.label }}:</b>
                  <code>{{ cmd.text }}</code>
                  <Button variant="outline" size="xs" @click="copyValue(cmd.text)">
                    <Copy class="size-3" />{{ t('word-copy') }}
                  </Button>
                </div>
              </div>
            </div>
          </template>
        </DataTable>
      </CardContent>
    </Card>

    <ConfirmDialog
      v-model:open="confirm.open"
      :title="confirm.title"
      :description="confirm.description"
      :confirm-text="confirm.confirmText"
      :destructive="confirm.destructive"
      :loading="confirm.loading"
      @confirm="runConfirm"
      @cancel="confirm.open = false"
    />
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { toast } from 'vue-sonner'
import { Copy, Pause, Pencil, Play, Plus, Trash2 } from 'lucide-vue-next'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Button, buttonVariants } from '@/components/ui/button'
import DataTable from '@/components/DataTable.vue'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import { boot } from '@/lib/bootstrap'
import { fetchTunnels, post } from '@/lib/api'
import { changeunit, copyText } from '@/lib/format'
import { confirmText, langreply, t } from '@/lib/i18n'

const PAGE_SIZES = [20, 50, 100, 200]
const STORAGE_KEY = 'nps_page_size'
const TYPE_TO_API = {
  tcp: 'tcp',
  udp: 'udp',
  http: 'httpProxy',
  socks5: 'socks5',
  secret: 'secret',
  p2p: 'p2p',
  file: 'file',
  all: '',
}
const TYPE_TITLES = {
  tcp: 'page-listtcp',
  udp: 'page-listudp',
  http: 'page-listhttpproxy',
  socks5: 'page-listsocks5',
  secret: 'page-listsecret',
  p2p: 'page-listp2p',
  file: 'page-listfileserver',
}

const route = useRoute()
const rows = ref([])
const total = ref(0)
const loading = ref(false)
const page = ref(1)
const pageSize = ref(readPageSize())
const search = ref('')
const sortBy = ref('')
const sortOrder = ref('')
const selectedIds = ref([])
const expandedIds = ref([])
const pageSizes = PAGE_SIZES

const routeType = computed(() => String(route.params.type || 'tcp'))
const apiType = computed(() => TYPE_TO_API[routeType.value] ?? routeType.value)
const clientId = computed(() => {
  const value = Number(route.query.client_id || 0)
  return Number.isFinite(value) ? value : 0
})

const title = computed(() => {
  if (routeType.value === 'all') {
    return `${t('page-listclientid')} ${clientId.value || ''}`.trim()
  }
  const key = TYPE_TITLES[routeType.value]
  return key ? t(key) : t('scheme-' + routeType.value)
})

const addLink = computed(() => ({
  path: '/tunnels/add',
  query: {
    type: routeType.value === 'all' ? 'tcp' : routeType.value,
    ...(clientId.value ? { client_id: String(clientId.value) } : {}),
  },
}))

const columns = computed(() => [
  { key: 'Id', label: t('word-id'), sortable: true },
  { key: 'ClientId', label: t('word-clientid'), sortable: true },
  { key: 'Remark', label: t('word-remark'), sortable: true },
  { key: 'VerifyKey', label: t('word-verifykey'), sortable: true },
  { key: 'Mode', label: t('word-scheme'), sortable: true },
  { key: 'Port', label: t('word-port'), sortable: true },
  { key: 'address', label: t('word-accessaddress') },
  { key: 'Target', label: t('word-target'), sortable: true },
  { key: 'Password', label: t('word-identificationkey'), sortable: true },
  { key: 'Status', label: t('word-status'), sortable: true, class: 'text-center' },
  { key: 'RunStatus', label: t('word-runstatus'), sortable: true, class: 'text-center' },
  { key: 'IsConnect', label: t('word-clientstatus'), sortable: true, class: 'text-center' },
  { key: 'option', label: t('word-option'), class: 'text-center' },
])

const confirm = reactive({
  open: false,
  title: '',
  description: '',
  confirmText: '',
  destructive: false,
  loading: false,
  action: '',
  row: null,
  batch: false,
})

function readPageSize() {
  try {
    const saved = parseInt(window.localStorage.getItem(STORAGE_KEY) || '', 10)
    return PAGE_SIZES.includes(saved) ? saved : PAGE_SIZES[0]
  } catch (e) {
    return PAGE_SIZES[0]
  }
}

function savePageSize(size) {
  try {
    window.localStorage.setItem(STORAGE_KEY, String(size))
  } catch (e) {
    // ignore
  }
}

function modeLabel(mode) {
  const key = `scheme-${String(mode || '').toLowerCase()}`
  const label = t(key)
  return label === key ? mode : label
}

function boolText(value) {
  return value ? t('word-true') : t('word-false')
}

async function load() {
  loading.value = true
  try {
    const res = await fetchTunnels({
      offset: (page.value - 1) * pageSize.value,
      limit: pageSize.value,
      type: apiType.value,
      client_id: clientId.value,
      search: search.value,
      sort: sortBy.value,
      order: sortOrder.value,
    })
    rows.value = Array.isArray(res.rows) ? res.rows : []
    total.value = Number(res.total) || 0
    const visible = new Set(rows.value.map((row) => row.Id))
    selectedIds.value = selectedIds.value.filter((id) => visible.has(id))
    expandedIds.value = expandedIds.value.filter((id) => visible.has(id))
  } catch (e) {
    toast.error(langreply(e.message || 'load failed'))
  } finally {
    loading.value = false
  }
}

function onPageChange(value) {
  page.value = value
  load()
}

function onPageSizeChange(value) {
  pageSize.value = value
  page.value = 1
  savePageSize(value)
  load()
}

function onSearch(value) {
  search.value = value
  page.value = 1
  load()
}

function onSort({ field, order }) {
  sortBy.value = field
  sortOrder.value = order
  page.value = 1
  load()
}

function askAction(action, row) {
  confirm.open = true
  confirm.action = action
  confirm.row = row
  confirm.batch = false
  confirm.destructive = action === 'delete'
  confirm.loading = false
  confirm.title = confirmText(action)
  confirm.description = `ID: ${row.Id}${row.Remark ? ` · ${row.Remark}` : ''}`
  confirm.confirmText = action === 'delete' ? t('word-delete') : t('word-confirm')
}

function askBatchDelete() {
  if (!selectedIds.value.length) {
    toast.warning(confirmText('noselected'))
    return
  }
  confirm.open = true
  confirm.action = 'delete'
  confirm.row = null
  confirm.batch = true
  confirm.destructive = true
  confirm.loading = false
  confirm.title = confirmText('delete')
  confirm.description = `${selectedIds.value.length} ${t('word-items')}`
  confirm.confirmText = t('word-delete')
}

const endpoints = {
  start: '/index/start',
  stop: '/index/stop',
  delete: '/index/del',
  copy: '/index/copy',
}

async function runConfirm() {
  if (confirm.loading) return
  confirm.loading = true
  try {
    if (confirm.batch) {
      const ids = [...selectedIds.value]
      for (const id of ids) {
        await post('/index/del', { id })
      }
      selectedIds.value = []
      confirm.open = false
      toast.success(t('confirm.delete'))
      await load()
    } else {
      const res = await post(endpoints[confirm.action], { id: confirm.row.Id })
      if (res.status === 1) {
        toast.success(langreply(res.msg))
        confirm.open = false
        await load()
      } else {
        toast.error(langreply(res.msg))
      }
    }
  } catch (e) {
    toast.error(langreply(e.message || 'operation failed'))
  } finally {
    confirm.loading = false
  }
}

function commandsFor(row) {
  const cmd = []
  if (row.Mode !== 'p2p' && row.Mode !== 'secret') return cmd
  const verify = row.Client?.VerifyKey || ''
  const base = `${boot.win} -server=${boot.ip}:${boot.tunnelPort}`
  const tlsBase = `${boot.win} -server=${boot.ip}:${boot.tlsPort}`
  const suffix = ` -vkey=${verify} -type=${boot.bridgeType} -password=${row.Password}`
  if (row.Mode === 'p2p') {
    const target = row.Target?.TargetStr || ''
    cmd.push({
      label: t('word-commandaccessp2p'),
      text: `${base}${suffix} -target=${target}`,
    })
    cmd.push({
      label: t('word-commandaccessp2ps'),
      text: `${base}${suffix} -local_type=p2ps`,
    })
    cmd.push({
      label: t('word-commandaccessp2pt'),
      text: `${base}${suffix} -local_type=p2pt`,
    })
    if (boot.tlsEnable) {
      cmd.push({
        label: t('word-commandaccessp2p-tls'),
        text: `${tlsBase}${suffix} -target=${target} -tls_enable=true`,
      })
      cmd.push({
        label: t('word-commandaccessp2ps-tls'),
        text: `${tlsBase}${suffix} -local_type=p2ps -tls_enable=true`,
      })
      cmd.push({
        label: t('word-commandaccessp2pt-tls'),
        text: `${tlsBase}${suffix} -local_type=p2pt -tls_enable=true`,
      })
    }
  } else {
    cmd.push({
      label: t('word-commandaccess'),
      text: `${base}${suffix} -local_type=secret`,
    })
    if (boot.tlsEnable) {
      cmd.push({
        label: t('word-commandaccess-tls'),
        text: `${tlsBase}${suffix} -local_type=secret -tls_enable=true`,
      })
    }
  }
  return cmd
}

async function copyValue(value) {
  const ok = await copyText(value)
  if (ok) toast.success(t('word-copied'))
  else toast.error(t('word-copyfailed'))
}

watch(
  () => [route.params.type, route.query.client_id],
  () => {
    page.value = 1
    search.value = ''
    sortBy.value = ''
    sortOrder.value = ''
    selectedIds.value = []
    expandedIds.value = []
    load()
  }
)

onMounted(load)
</script>
