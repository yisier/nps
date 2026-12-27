<template>
  <div class="page-container">
    <Card class="gap-0 py-0">
      <CardContent class="flex flex-col gap-4 p-5 sm:flex-row sm:items-center sm:justify-between">
        <div class="min-w-0 space-y-1">
          <h1 class="text-lg font-semibold tracking-tight">{{ t('word-globalparam') }}</h1>
          <p class="text-sm text-muted-foreground">{{ t('info-globalparamsdesc') }}</p>
        </div>
        <Button :disabled="saving || loading" class="min-w-28 shrink-0" @click="save">
          <Loader2 v-if="saving" class="size-4 animate-spin" />
          <CheckCircle2 v-else class="size-4" />
          {{ t('word-save') }}
        </Button>
      </CardContent>
    </Card>

    <div class="grid grid-cols-1 items-start gap-4 lg:grid-cols-2">
      <div class="space-y-4">
        <Card class="gap-0 py-0">
          <CardHeader class="border-b px-5 py-4">
            <CardTitle class="flex items-center gap-2">
              <Server class="size-4 text-muted-foreground" />
              {{ t('word-basicsettings') }}
            </CardTitle>
          </CardHeader>
          <CardContent class="px-5 py-2">
            <div class="space-y-2 border-b py-4">
              <Label for="serverUrl">{{ t('word-serverurl') }}</Label>
              <Input id="serverUrl" v-model="form.serverUrl" :placeholder="t('info-servertips')" />
              <p class="text-xs text-muted-foreground">{{ t('info-servertips') }}</p>
            </div>
            <div class="space-y-2 border-b py-4">
              <Label for="allowPorts">{{ t('word-allowports') }}</Label>
              <Input id="allowPorts" v-model="form.allowPorts" :placeholder="t('info-allowportstips')" />
              <p class="text-xs text-muted-foreground">{{ t('info-allowportstips') }}</p>
            </div>
            <div class="flex items-start justify-between gap-4 py-3.5">
              <div>
                <div class="text-sm font-medium">{{ t('word-showhttpport') }}</div>
                <div class="mt-0.5 text-xs text-muted-foreground">{{ t('info-showhttptips') }}</div>
              </div>
              <Switch v-model="form.showHttpProxyPort" />
            </div>
          </CardContent>
        </Card>

        <Card class="gap-0 py-0">
          <CardHeader class="border-b px-5 py-4">
            <CardTitle class="flex items-center gap-2">
              <ShieldCheck class="size-4 text-muted-foreground" />
              {{ t('word-securitysettings') }}
            </CardTitle>
          </CardHeader>
          <CardContent class="px-5 py-2">
            <div class="space-y-2 border-b py-4">
              <Label for="globalBlackIpList">{{ t('word-globalblackiplist') }}</Label>
              <Textarea
                id="globalBlackIpList"
                v-model="form.globalBlackIpList"
                rows="6"
                :placeholder="t('info-suchasblackiplist')"
              />
              <p class="text-xs text-muted-foreground">{{ t('info-descblackiplist') }}</p>
            </div>
            <div class="flex items-start justify-between gap-4 py-3.5">
              <div>
                <div class="text-sm font-medium">{{ t('word-iplimit') }}</div>
                <div class="mt-0.5 text-xs text-muted-foreground">{{ t('info-iplimittips') }}</div>
              </div>
              <Switch v-model="form.ipLimit" />
            </div>
          </CardContent>
        </Card>

        <Card class="gap-0 py-0">
          <CardHeader class="flex flex-row items-center justify-between border-b px-5 py-4">
            <CardTitle class="flex items-center gap-2">
              <LockKeyhole class="size-4 text-muted-foreground" />
              {{ t('word-certlist') }}
            </CardTitle>
            <Button variant="outline" size="sm" type="button" @click="addCertPair">
              <Plus class="size-4" />
              {{ t('word-certadd') }}
            </Button>
          </CardHeader>
          <CardContent class="px-5 py-2">
            <p class="pt-4 text-xs text-muted-foreground">{{ t('info-certlisttips') }}</p>
            <div v-if="!form.certList.length" class="py-6 text-center text-sm text-muted-foreground">
              {{ t('word-norecords') }}
            </div>
            <div
              v-for="(pair, index) in form.certList"
              :key="index"
              class="space-y-2 border-b py-4 last:border-b-0"
            >
              <div class="flex items-center justify-between gap-2">
                <Label :for="`cert_remark_${index}`">{{ t('word-remark') }}</Label>
                <Button variant="ghost" size="icon-sm" type="button" @click="removeCertPair(index)">
                  <Trash2 class="size-4 text-destructive" />
                </Button>
              </div>
              <Input
                :id="`cert_remark_${index}`"
                v-model="pair.remark"
                :placeholder="t('info-certremarkplaceholder')"
              />
              <Textarea
                v-model="pair.cert"
                rows="3"
                :placeholder="t('info-cert-placeholder')"
              />
              <Textarea
                v-model="pair.key"
                rows="3"
                :placeholder="t('info-key-placeholder')"
              />
              <p class="text-xs text-muted-foreground">{{ t('info-certpairorder') }}</p>
            </div>
          </CardContent>
        </Card>
      </div>

      <div class="space-y-4">
        <Card class="gap-0 py-0">
          <CardHeader class="border-b px-5 py-4">
            <CardTitle class="flex items-center gap-2">
              <Laptop class="size-4 text-muted-foreground" />
              {{ t('word-clientsettings') }}
            </CardTitle>
          </CardHeader>
          <CardContent class="px-5 py-0">
            <div
              v-for="item in clientSwitches"
              :key="item.key"
              class="flex items-start justify-between gap-4 border-b py-3.5 last:border-b-0"
            >
              <div>
                <div class="text-sm font-medium">{{ t(item.titleKey) }}</div>
                <div class="mt-0.5 text-xs text-muted-foreground">{{ t(item.descKey) }}</div>
              </div>
              <Switch v-model="form[item.key]" />
            </div>
          </CardContent>
        </Card>

        <Card class="gap-0 py-0">
          <CardHeader class="border-b px-5 py-4">
            <CardTitle class="flex items-center gap-2">
              <UserLock class="size-4 text-muted-foreground" />
              {{ t('word-loginsettings') }}
            </CardTitle>
          </CardHeader>
          <CardContent class="px-5 py-0">
            <div
              v-for="item in loginSwitches"
              :key="item.key"
              class="flex items-start justify-between gap-4 border-b py-3.5 last:border-b-0"
            >
              <div>
                <div class="text-sm font-medium">{{ t(item.titleKey) }}</div>
                <div class="mt-0.5 text-xs text-muted-foreground">{{ t(item.descKey) }}</div>
              </div>
              <Switch v-model="form[item.key]" />
            </div>
          </CardContent>
        </Card>

        <Card class="gap-0 py-0">
          <CardHeader class="border-b px-5 py-4">
            <CardTitle class="flex items-center gap-2">
              <LineChart class="size-4 text-muted-foreground" />
              {{ t('word-displaysettings') }}
            </CardTitle>
          </CardHeader>
          <CardContent class="px-5 py-0">
            <div
              v-for="item in displaySwitches"
              :key="item.key"
              class="flex items-start justify-between gap-4 border-b py-3.5 last:border-b-0"
            >
              <div>
                <div class="text-sm font-medium">{{ t(item.titleKey) }}</div>
                <div class="mt-0.5 text-xs text-muted-foreground">{{ t(item.descKey) }}</div>
              </div>
              <Switch v-model="form[item.key]" />
            </div>
          </CardContent>
        </Card>
      </div>
    </div>
  </div>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import { toast } from 'vue-sonner'
import {
  CheckCircle2,
  Laptop,
  LineChart,
  Loader2,
  LockKeyhole,
  Plus,
  Server,
  ShieldCheck,
  Trash2,
  UserLock,
} from 'lucide-vue-next'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import { Input, Label, Textarea } from '@/components/ui/form'
import { Switch } from '@/components/ui/controls'
import { fetchGlobal, post } from '@/lib/api'
import { langreply, t } from '@/lib/i18n'

const defaultForm = () => ({
  serverUrl: '',
  allowPorts: '',
  globalBlackIpList: '',
  showHttpProxyPort: true,
  ipLimit: false,
  allowFlowLimit: true,
  allowRateLimit: true,
  allowConnectionNumLimit: true,
  allowTunnelNumLimit: true,
  allowMultiIp: true,
  allowLocalProxy: false,
  allowUserLogin: true,
  allowUserRegister: false,
  allowUserChangeUsername: true,
  openCaptcha: false,
  systemInfoDisplay: true,
  httpAddOriginHeader: true,
  certList: [],
})

const form = reactive(defaultForm())
const loading = ref(false)
const saving = ref(false)

const clientSwitches = [
  { key: 'allowFlowLimit', titleKey: 'word-allowflowlimit', descKey: 'info-allowflowlimittips' },
  { key: 'allowRateLimit', titleKey: 'word-allowratelimit', descKey: 'info-allowratelimittips' },
  { key: 'allowConnectionNumLimit', titleKey: 'word-allowconnlimit', descKey: 'info-allowconnlimittips' },
  { key: 'allowTunnelNumLimit', titleKey: 'word-allowtunnellimit', descKey: 'info-allowtunnellimittips' },
  { key: 'allowMultiIp', titleKey: 'word-allowmultiip', descKey: 'info-allowmultiipstips' },
  { key: 'allowLocalProxy', titleKey: 'word-allowlocalproxy', descKey: 'info-allowlocalproxytips' },
]

const loginSwitches = [
  { key: 'allowUserLogin', titleKey: 'word-allowuserlogin', descKey: 'info-allowuserlogintips' },
  { key: 'allowUserRegister', titleKey: 'word-allowuserregister', descKey: 'info-allowuserregistertips' },
  { key: 'allowUserChangeUsername', titleKey: 'word-allowuserchangeusername', descKey: 'info-allowuserchangeusernametips' },
  { key: 'openCaptcha', titleKey: 'word-captcha', descKey: 'info-captchatips' },
]

const displaySwitches = [
  { key: 'systemInfoDisplay', titleKey: 'word-systeminfo', descKey: 'info-systeminfotips' },
  { key: 'httpAddOriginHeader', titleKey: 'word-addoriginheader', descKey: 'info-addoriginheadertips' },
]

async function load() {
  loading.value = true
  try {
    const data = await fetchGlobal()
    Object.assign(form, defaultForm())
    for (const key of Object.keys(form)) {
      if (key === 'certList') continue
      if (data[key] !== undefined && data[key] !== null) {
        form[key] = typeof form[key] === 'boolean' ? Boolean(data[key]) : String(data[key])
      }
    }
    form.certList = Array.isArray(data.certList)
      ? data.certList.map((pair) => ({
          remark: pair.Remark || '',
          cert: pair.Cert || '',
          key: pair.Key || '',
        }))
      : []
  } catch (e) {
    toast.error(langreply(e.message || 'load failed'))
  } finally {
    loading.value = false
  }
}

function addCertPair() {
  form.certList.push({ remark: '', cert: '', key: '' })
}

function removeCertPair(index) {
  form.certList.splice(index, 1)
}

async function save() {
  if (saving.value) return
  saving.value = true
  try {
    const certList = form.certList
      .map((pair) => ({
        Remark: (pair.remark || '').trim(),
        Cert: (pair.cert || '').trim(),
        Key: (pair.key || '').trim(),
      }))
      .filter((pair) => pair.Cert || pair.Key)
    if (certList.some((pair) => !pair.Cert || !pair.Key)) {
      toast.error(t('info-certmustpair'))
      return
    }
    const payload = {
      serverUrl: form.serverUrl,
      allowPorts: form.allowPorts,
      globalBlackIpList: form.globalBlackIpList,
      certList: JSON.stringify(certList),
    }
    const booleans = [
      'showHttpProxyPort',
      'ipLimit',
      'allowFlowLimit',
      'allowRateLimit',
      'allowConnectionNumLimit',
      'allowTunnelNumLimit',
      'allowMultiIp',
      'allowLocalProxy',
      'allowUserLogin',
      'allowUserRegister',
      'allowUserChangeUsername',
      'openCaptcha',
      'systemInfoDisplay',
      'httpAddOriginHeader',
    ]
    for (const key of booleans) payload[key] = form[key] ? '1' : '0'
    const res = await post('/global/save', payload)
    if (res.status === 1) {
      toast.success(langreply(res.msg))
      await load()
    } else {
      toast.error(langreply(res.msg))
    }
  } catch (e) {
    toast.error(langreply(e.message || 'save failed'))
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>
