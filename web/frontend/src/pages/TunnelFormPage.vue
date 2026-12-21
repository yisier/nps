<template>
  <div class="mx-auto w-full max-w-5xl space-y-3 p-3 md:p-4">
    <div class="flex items-center gap-2.5">
      <RouterLink
        :to="backTo"
        :class="buttonVariants({ variant: 'outline', size: 'icon-sm' })"
        class="size-8 shrink-0"
      >
        <ArrowLeft class="size-3.5" />
      </RouterLink>
      <h1 class="text-base font-semibold tracking-tight md:text-lg">
        {{ isEdit ? t('page-edit') : t('page-add') }}
      </h1>
    </div>

    <form class="form-compact space-y-3" @submit.prevent="submit">
      <FormCard :icon="IdCard" :title="t('word-formbasic')">
        <div class="space-y-4">
          <div class="grid grid-cols-1 gap-x-4 gap-y-3 sm:grid-cols-2">
            <FormField :label="t('word-scheme')" for-id="type">
              <Select v-model="form.type">
                <SelectTrigger id="type"><SelectValue /></SelectTrigger>
                <SelectContent>
                  <SelectItem v-for="mode in modeOptions" :key="mode" :value="mode">
                    {{ schemeLabel(mode) }}
                  </SelectItem>
                </SelectContent>
              </Select>
            </FormField>

            <FormField :label="t('word-clientid')" for-id="client_id" required>
              <Select v-model="form.client_id">
                <SelectTrigger id="client_id">
                  <SelectValue :placeholder="t('word-select')" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem v-for="client in clients" :key="client.Id" :value="String(client.Id)">
                    {{ client.Id }}-{{ client.Remark }}
                  </SelectItem>
                </SelectContent>
              </Select>
            </FormField>

            <FormField :label="t('word-remark')" for-id="remark" class="sm:col-span-2">
              <Input id="remark" v-model="form.remark" name="remark" :placeholder="t('info-unrestricted')" />
            </FormField>
          </div>

          <div
            v-if="useCase"
            class="rounded-lg border bg-muted/40 px-3 py-2 text-[11px] leading-snug text-muted-foreground"
          >
            <span class="font-medium text-foreground">{{ t('word-usecase') }}:</span>
            {{ useCase }}
          </div>
        </div>
      </FormCard>

      <FormCard :icon="Plug" :title="t('word-formconnection')">
        <div class="grid grid-cols-1 gap-x-4 gap-y-3 sm:grid-cols-2">
          <FormField v-if="show('server_ip')" :label="t('word-serverip')" for-id="server_ip">
            <Input id="server_ip" v-model="form.server_ip" name="server_ip" :placeholder="t('info-suchasip')" />
          </FormField>

          <FormField
            v-if="show('port')"
            :label="t('word-serverport')"
            for-id="port"
          >
            <Input id="port" v-model="form.port" name="port" :placeholder="t('info-suchasport')" />
          </FormField>

          <FormField v-if="show('local_proxy')" :label="t('word-proxytolocal')" for-id="local_proxy">
            <Select v-model="form.local_proxy">
              <SelectTrigger id="local_proxy"><SelectValue /></SelectTrigger>
              <SelectContent>
                <SelectItem value="0">{{ t('word-no') }}</SelectItem>
                <SelectItem value="1">{{ t('word-yes') }}</SelectItem>
              </SelectContent>
            </Select>
          </FormField>

          <FormField
            v-if="show('proto_version')"
            label="Proxy Protocol Version"
            for-id="proto_version"
            :hint="t('info-proxyprotocol-tip')"
          >
            <Select v-model="form.proto_version">
              <SelectTrigger id="proto_version"><SelectValue /></SelectTrigger>
              <SelectContent>
                <SelectItem value="none">{{ t('info-proxyprotocol-off') }}</SelectItem>
                <SelectItem value="V1">V1</SelectItem>
                <SelectItem value="V2">V2</SelectItem>
              </SelectContent>
            </Select>
          </FormField>

          <FormField
            v-if="show('target')"
            :label="t('word-target')"
            for-id="target"
            required
            :hint="t('info-targettunnel')"
            class="sm:col-span-2"
          >
            <Textarea
              id="target"
              v-model="form.target"
              name="target"
              rows="3"
              :placeholder="t('info-suchasiplist')"
            />
          </FormField>

          <FormField
            v-if="show('local_path')"
            :label="t('word-localpath')"
            for-id="local_path"
            required
            class="sm:col-span-2"
          >
            <Input id="local_path" v-model="form.local_path" name="local_path" :placeholder="t('info-suchaslocalpath')" />
          </FormField>

          <FormField v-if="show('strip_pre')" :label="t('word-stripprefix')" for-id="strip_pre">
            <Input id="strip_pre" v-model="form.strip_pre" name="strip_pre" :placeholder="t('info-suchasstripprefix')" />
          </FormField>

          <FormField
            v-if="show('password')"
            :label="t('word-identificationkey')"
            for-id="password"
            required
            :hint="t('info-identificationkey')"
          >
            <Input id="password" v-model="form.password" name="password" :placeholder="t('word-identificationkey')" />
          </FormField>
        </div>
      </FormCard>

      <FormActions
        :cancel-to="backTo"
        :submit-text="isEdit ? t('word-save') : t('word-add')"
        :loading="saving || loading"
        :icon="Save"
      />
    </form>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { toast } from 'vue-sonner'
import { ArrowLeft, IdCard, Plug, Save } from 'lucide-vue-next'
import { buttonVariants } from '@/components/ui/button'
import { Input, Textarea } from '@/components/ui/form'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import FormCard from '@/components/FormCard.vue'
import FormField from '@/components/FormField.vue'
import FormActions from '@/components/FormActions.vue'
import { boot } from '@/lib/bootstrap'
import { fetchClients, fetchTunnel, post } from '@/lib/api'
import { langreply, t } from '@/lib/i18n'

const BASE_MODES = ['tcp', 'udp', 'httpProxy', 'socks5', 'secret', 'p2p']
const MODE_FIELDS = {
  tcp: ['client_id', 'port', 'target', 'local_proxy', 'proto_version', 'server_ip'],
  udp: ['client_id', 'port', 'target', 'local_proxy', 'server_ip'],
  socks5: ['client_id', 'port', 'server_ip'],
  httpProxy: ['client_id', 'port', 'server_ip'],
  secret: ['client_id', 'target', 'password', 'server_ip'],
  p2p: ['client_id', 'target', 'password', 'server_ip'],
  file: ['client_id', 'port', 'local_path', 'strip_pre', 'server_ip'],
}
const ROUTE_FOR_MODE = {
  tcp: 'tcp',
  udp: 'udp',
  httpProxy: 'http',
  socks5: 'socks5',
  secret: 'secret',
  p2p: 'p2p',
  file: 'file',
}

const route = useRoute()
const router = useRouter()

const isEdit = computed(() => route.name === 'tunnel-edit')
const tunnelId = computed(() => route.params.id)

const form = reactive({
  id: '',
  type: 'tcp',
  client_id: '',
  remark: '',
  server_ip: '0.0.0.0',
  port: '',
  local_proxy: '0',
  target: '',
  local_path: '',
  strip_pre: '',
  password: '',
  proto_version: 'none',
})

const clients = ref([])
const loading = ref(false)
const saving = ref(false)

const modeOptions = computed(() => {
  const list = [...BASE_MODES]
  if (form.type === 'file' || route.query.type === 'file') list.push('file')
  return list
})

const useCase = computed(() => {
  const key = `info-case${form.type.toLowerCase()}`
  const text = t(key)
  return text === key ? '' : text
})

const backTo = computed(() => {
  if (!isEdit.value && route.query.client_id) {
    return { path: '/tunnels/all', query: { client_id: String(route.query.client_id) } }
  }
  return { path: `/tunnels/${ROUTE_FOR_MODE[form.type] || 'tcp'}` }
})

function show(field) {
  const fields = MODE_FIELDS[form.type] || []
  if (!fields.includes(field)) return false
  if (field === 'server_ip' && !boot.allowMultiIp) return false
  if (field === 'local_proxy' && !boot.allowLocalProxy) return false
  return true
}

function schemeLabel(mode) {
  const key = `scheme-${String(mode).toLowerCase()}`
  const label = t(key)
  return label === key ? mode : label
}

async function loadClients() {
  try {
    const res = await fetchClients({ order: 'asc', offset: 0, limit: 999 })
    clients.value = Array.isArray(res.rows) ? res.rows : []
    if (!isEdit.value) {
      const queryClient = route.query.client_id ? String(route.query.client_id) : ''
      if (queryClient && clients.value.some((c) => String(c.Id) === queryClient)) {
        form.client_id = queryClient
      } else if (!form.client_id && clients.value.length) {
        form.client_id = String(clients.value[0].Id)
      }
    }
  } catch (e) {
    toast.error(langreply(e.message || 'load failed'))
  }
}

async function loadTunnel() {
  loading.value = true
  try {
    const res = await fetchTunnel(tunnelId.value)
    if (!res || res.code !== 1 || !res.data) {
      toast.error(t('word-norecords'))
      return
    }
    const tunnel = res.data
    form.id = tunnel.Id
    form.type = tunnel.Mode || 'tcp'
    form.client_id = String(tunnel.Client?.Id || '')
    form.remark = tunnel.Remark || ''
    form.server_ip = tunnel.ServerIp || '0.0.0.0'
    form.port = tunnel.Port ? String(tunnel.Port) : ''
    form.local_proxy = tunnel.Target?.LocalProxy ? '1' : '0'
    form.target = tunnel.Target?.TargetStr || ''
    form.local_path = tunnel.LocalPath || ''
    form.strip_pre = tunnel.StripPre || ''
    form.password = tunnel.Password || ''
    form.proto_version = tunnel.ProtoVersion || 'none'
  } catch (e) {
    toast.error(langreply(e.message || 'load failed'))
  } finally {
    loading.value = false
  }
}

function validate() {
  if (show('client_id') && !form.client_id) return false
  if (show('target') && !form.target.trim()) return false
  if (show('password') && !form.password.trim()) return false
  if (show('local_path') && !form.local_path.trim()) return false
  return true
}

async function submit() {
  if (saving.value) return
  if (!validate()) {
    toast.warning(t('info-requiredfields'))
    return
  }
  saving.value = true
  try {
    const payload = {
      type: form.type,
      client_id: form.client_id,
      remark: form.remark,
      port: form.port,
      target: form.target,
      local_path: form.local_path,
      strip_pre: form.strip_pre,
      password: form.password,
      proto_version: form.proto_version === 'none' ? '' : form.proto_version,
    }
    if (boot.allowMultiIp) payload.server_ip = form.server_ip
    if (boot.allowLocalProxy) payload.local_proxy = form.local_proxy
    if (isEdit.value) payload.id = tunnelId.value
    const res = await post(isEdit.value ? '/index/edit' : '/index/add', payload)
    if (res.status === 1) {
      toast.success(langreply(res.msg))
      router.push(backTo.value)
    } else {
      toast.error(langreply(res.msg))
    }
  } catch (e) {
    toast.error(langreply(e.message || 'save failed'))
  } finally {
    saving.value = false
  }
}

onMounted(async () => {
  if (isEdit.value) {
    await loadTunnel()
    await loadClients()
  } else {
    const queryType = route.query.type ? String(route.query.type) : ''
    if (queryType && (BASE_MODES.includes(queryType) || queryType === 'file')) {
      form.type = queryType
    }
    if (route.query.client_id) form.client_id = String(route.query.client_id)
    await loadClients()
  }
})
</script>
