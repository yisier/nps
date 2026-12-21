<template>
  <div class="page-container">
    <Card class="gap-0 py-0">
      <CardHeader class="border-b px-5 py-4">
        <CardTitle>{{ t('page-clientlist') }}</CardTitle>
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
          :selectable="boot.isAdmin"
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
              v-if="boot.isAdmin"
              to="/clients/add"
              :class="buttonVariants({ variant: 'default', size: 'sm' })"
              class="h-9"
            >
              <Plus class="size-3.5" />
              {{ t('word-add') }}
            </RouterLink>
            <Button
              v-if="boot.isAdmin"
              variant="destructive"
              size="sm"
              class="h-9"
              :disabled="loading"
              @click="askBatchDelete"
            >
              <Trash2 class="size-3.5" />
              {{ t('word-batchdelete') }}
            </Button>
          </template>

          <template #cell-VerifyKey="{ row }">
            <span class="font-mono text-xs">{{ row.NoStore ? t('word-publicvkey') : row.VerifyKey }}</span>
          </template>

          <template #cell-InletFlow="{ row }">
            {{ changeunit(row.Flow?.InletFlow || 0) }}
          </template>

          <template #cell-ExportFlow="{ row }">
            {{ changeunit(row.Flow?.ExportFlow || 0) }}
          </template>

          <template #cell-NowRate="{ row }">
            {{ changeunit(row.Rate?.NowRate || 0) }}/S
          </template>

          <template #cell-Status="{ row }">
            <Badge :variant="row.Status ? 'success' : 'muted'">
              {{ row.Status ? t('word-open') : t('word-close') }}
            </Badge>
          </template>

          <template #cell-IsConnect="{ row }">
            <Badge :variant="row.IsConnect ? 'success' : 'muted'">
              {{ row.IsConnect ? t('word-online') : t('word-offline') }}
            </Badge>
          </template>

          <template #cell-option="{ row }">
            <div class="flex items-center justify-center gap-1">
              <template v-if="boot.isAdmin">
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
              </template>
              <RouterLink
                :to="`/clients/${row.Id}/edit`"
                :class="buttonVariants({ variant: 'outline', size: 'icon-sm' })"
                class="size-7 text-emerald-600 hover:bg-emerald-50 hover:text-emerald-700"
                :title="t('page-edit')"
              >
                <Pencil class="size-3.5" />
              </RouterLink>
            </div>
          </template>

          <template #cell-show="{ row }">
            <div class="flex items-center justify-center gap-1.5">
              <RouterLink
                :to="{ path: '/tunnels/all', query: { client_id: row.Id } }"
                :class="buttonVariants({ variant: 'outline', size: 'xs' })"
                class="text-blue-600"
              >{{ t('word-tunnel') }}</RouterLink>
              <RouterLink
                :to="{ path: '/hosts', query: { client_id: row.Id } }"
                :class="buttonVariants({ variant: 'outline', size: 'xs' })"
                class="text-emerald-600"
              >{{ t('word-host') }}</RouterLink>
            </div>
          </template>

          <template #expanded="{ row }">
            <div class="space-y-4">
              <div class="detail-grid">
                <div class="detail-item">
                  <b>{{ t('word-maxconnections') }}</b>: {{ row.MaxConn ?? 0 }}
                  &emsp;<b>{{ t('word-curconnections') }}</b>: {{ row.NowConn ?? 0 }}
                </div>
                <div class="detail-item">
                  <b>{{ t('word-flowlimit') }}</b>: {{ row.Flow?.FlowLimit ?? 0 }}m
                  &emsp;<b>{{ t('word-ratelimit') }}</b>: {{ row.RateLimit ?? 0 }}KB/s
                </div>
                <div class="detail-item">
                  <b>{{ t('word-maxtunnels') }}</b>: {{ row.MaxTunnelNum ?? 0 }}
                </div>
                <div class="detail-item">
                  <b>{{ t('word-webusername') }}</b>: {{ row.WebUserName || '-' }}
                  &emsp;<b>{{ t('word-webpassword') }}</b>: {{ row.WebPassword || '-' }}
                </div>
                <div class="detail-item">
                  <b>{{ t('word-basicusername') }}</b>: {{ row.Cnf?.U || '-' }}
                  &emsp;<b>{{ t('word-basicpassword') }}</b>: {{ row.Cnf?.P || '-' }}
                </div>
                <div class="detail-item">
                  <b>{{ t('word-connectbyconfig') }}</b>: {{ row.ConfigConnAllow ? t('word-true') : t('word-false') }}
                </div>
                <div class="detail-item">
                  <b>{{ t('word-ipwhite') }}</b>: {{ row.IpWhite ? t('word-true') : t('word-false') }}
                  &emsp;<b>{{ t('word-ipwhitepass') }}</b>: {{ row.IpWhitePass || '-' }}
                </div>
                <div class="detail-item">
                  <b>{{ t('word-ipwhitelist') }}</b>: {{ (row.IpWhiteList || []).join(', ') || '-' }}
                </div>
                <div class="detail-item">
                  <b>{{ t('word-blackip') }}</b>: {{ (row.BlackIpList || []).join(', ') || '-' }}
                </div>
                <div class="detail-item">
                  <b>{{ t('word-createtime') }}</b>: {{ row.CreateTime || '-' }}
                </div>
                <div class="detail-item">
                  <b>{{ t('word-lastonlinetime') }}</b>: {{ row.LastOnlineTime || '-' }}
                </div>
                <div class="detail-item">
                  <b>{{ t('word-expiretime') }}</b>: {{ row.ExpireTime || t('info-unrestricted') }}
                </div>
              </div>

              <div class="space-y-2">
                <div class="command-row">
                  <b class="text-xs font-medium">{{ t('word-quicklycommand') }}:</b>
                  <code>{{ quickCommand(row, false) }}</code>
                  <Button variant="outline" size="xs" @click="copyValue(quickCommand(row, false))">
                    <Copy class="size-3" />{{ t('word-copy') }}
                  </Button>
                </div>
                <div class="command-row">
                  <b class="text-xs font-medium">{{ t('word-tlsquicklycommand') }}:</b>
                  <code>{{ quickCommand(row, true) }}</code>
                  <Button variant="outline" size="xs" @click="copyValue(quickCommand(row, true))">
                    <Copy class="size-3" />{{ t('word-copy') }}
                  </Button>
                </div>
                <div class="command-row">
                  <b class="text-xs font-medium">{{ t('word-commandclient') }}:</b>
                  <code>{{ clientCommand(row, false) }}</code>
                  <Button variant="outline" size="xs" @click="copyValue(clientCommand(row, false))">
                    <Copy class="size-3" />{{ t('word-copy') }}
                  </Button>
                </div>
                <div class="command-row">
                  <b class="text-xs font-medium">{{ t('word-commandclient-tls') }}:</b>
                  <code>{{ clientCommand(row, true) }}</code>
                  <Button variant="outline" size="xs" @click="copyValue(clientCommand(row, true))">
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
import { computed, onMounted, reactive, ref } from 'vue'
import { toast } from 'vue-sonner'
import { Copy, Pause, Pencil, Play, Plus, Trash2 } from 'lucide-vue-next'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Button, buttonVariants } from '@/components/ui/button'
import DataTable from '@/components/DataTable.vue'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import { boot } from '@/lib/bootstrap'
import { fetchClients, post } from '@/lib/api'
import { changeunit, copyText, encodeToBase64 } from '@/lib/format'
import { confirmText, langreply, t } from '@/lib/i18n'

const PAGE_SIZES = [20, 50, 100, 200]
const STORAGE_KEY = 'nps_page_size'

const rows = ref([])
const total = ref(0)
const loading = ref(false)
const page = ref(1)
const pageSize = ref(readPageSize())
const search = ref('')
const sortBy = ref('Id')
const sortOrder = ref('desc')
const selectedIds = ref([])
const expandedIds = ref([])

const pageSizes = PAGE_SIZES

const columns = computed(() => [
  { key: 'Id', label: t('word-id'), sortable: true },
  { key: 'Remark', label: t('word-remark'), sortable: true },
  { key: 'Version', label: t('word-version'), sortable: true },
  { key: 'VerifyKey', label: t('word-verifykey'), sortable: true },
  { key: 'Addr', label: t('word-address'), sortable: true },
  { key: 'LocalAddr', label: t('word-localaddr'), sortable: true },
  { key: 'InletFlow', label: t('word-inletflow'), sortable: true },
  { key: 'ExportFlow', label: t('word-exportflow'), sortable: true },
  { key: 'NowRate', label: t('word-speed'), sortable: true },
  { key: 'Status', label: t('word-status'), sortable: true },
  { key: 'IsConnect', label: t('word-connect'), sortable: true },
  { key: 'option', label: t('word-option'), class: 'text-center' },
  { key: 'show', label: t('word-show'), class: 'text-center' },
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
    // ignore storage errors
  }
}

async function load() {
  loading.value = true
  try {
    const res = await fetchClients({
      offset: (page.value - 1) * pageSize.value,
      limit: pageSize.value,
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
  confirm.description = row.Remark ? `${t('word-remark')}: ${row.Remark}` : `ID: ${row.Id}`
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

async function runConfirm() {
  if (confirm.loading) return
  confirm.loading = true
  try {
    if (confirm.batch) {
      const ids = [...selectedIds.value]
      for (const id of ids) {
        await post('/client/del', { id })
      }
      selectedIds.value = []
      confirm.open = false
      toast.success(t('confirm.delete'))
      await load()
    } else if (confirm.action === 'start' || confirm.action === 'stop') {
      const res = await post('/client/changestatus', {
        id: confirm.row.Id,
        status: confirm.action === 'start' ? 1 : 0,
      })
      if (res.status === 1) {
        toast.success(langreply(res.msg))
        confirm.open = false
        await load()
      } else {
        toast.error(langreply(res.msg))
      }
    } else if (confirm.action === 'delete') {
      const res = await post('/client/del', { id: confirm.row.Id })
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

function quickCommand(row, tls) {
  const port = tls ? boot.tlsPort : boot.tunnelPort
  return encodeToBase64(`${row.Remark}|${boot.ip}:${port}|${row.VerifyKey}|${tls ? 'true' : 'false'}`)
}

function clientCommand(row, tls) {
  const server = `${boot.ip}:${tls ? boot.tlsPort : boot.tunnelPort}`
  if (tls) {
    return `${boot.win} -server=${server} -vkey=${row.VerifyKey} -tls_enable=true`
  }
  return `${boot.win} -server=${server} -vkey=${row.VerifyKey} -type=${boot.bridgeType}`
}

async function copyValue(value) {
  const ok = await copyText(value)
  if (ok) toast.success(t('word-copied'))
  else toast.error(t('word-copyfailed'))
}

onMounted(load)
</script>
