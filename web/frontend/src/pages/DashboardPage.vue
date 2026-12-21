<template>
  <div class="page-container">
    <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
      <Card v-for="stat in stats" :key="stat.label" class="gap-0 py-4">
        <CardContent class="flex items-center justify-between gap-3 px-4">
          <div class="min-w-0">
            <div class="text-xs font-medium text-muted-foreground">{{ stat.label }}</div>
            <div class="mt-1.5 truncate text-2xl font-semibold tracking-tight">{{ stat.value }}</div>
          </div>
          <div class="flex size-9 shrink-0 items-center justify-center rounded-lg bg-muted text-muted-foreground">
            <component :is="stat.icon" class="size-4" />
          </div>
        </CardContent>
      </Card>
    </div>

    <div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
      <Card class="gap-0 py-0">
        <CardHeader class="border-b px-5 py-4">
          <CardTitle>{{ t('word-configurationinformation') }}</CardTitle>
        </CardHeader>
        <CardContent class="px-5 py-2">
          <div v-for="item in configRows" :key="item.label" class="config-row">
            <span class="config-label">{{ item.label }}</span>
            <span class="config-value">{{ item.value }}</span>
          </div>
          <div class="config-row">
            <span class="config-label">{{ t('word-serverversion') }}</span>
            <span class="flex items-center gap-2">
              <span class="font-medium">{{ data.version || boot.version || '-' }}</span>
              <a
                v-if="updateState === 'available'"
                href="https://cnb.cool/yisier1/nps/-/releases/latest"
                target="_blank"
                rel="noopener noreferrer"
                class="no-underline"
              >
                <Badge variant="warning">{{ t('word-newversionavailable') }} {{ latestVersion }}</Badge>
              </a>
              <Badge v-else-if="updateState === 'latest'" variant="success">{{ t('word-alreadylatest') }}</Badge>
              <Badge v-else-if="updateState === 'failed'" variant="muted" :title="updateMessage">{{ t('word-updatecheckfailed') }}</Badge>
            </span>
          </div>
        </CardContent>
      </Card>

      <Card class="gap-0 py-0">
        <CardHeader class="border-b px-5 py-4">
          <CardTitle>{{ t('word-systeminformation') }}</CardTitle>
        </CardHeader>
        <CardContent class="px-5 py-2">
          <div class="config-row">
            <span class="config-label">{{ t('word-cpu') }}</span>
            <span class="config-value">{{ cpuText }}</span>
          </div>
          <ProgressBar :value="Number(data.cpu) || 0" />
          <div class="config-row">
            <span class="config-label">{{ t('word-memory') }}</span>
            <span class="config-value">{{ memoryText }}</span>
          </div>
          <ProgressBar :value="Number(data.virtual_mem) || 0" />
          <div class="config-row">
            <span class="config-label">{{ t('word-load') }}</span>
            <span class="config-value">{{ loadText }}</span>
          </div>
          <div class="config-row">
            <span class="config-label">{{ t('word-tcpconnections_established') }}</span>
            <span class="config-value">{{ displayValue(data.TCP ?? data.tcp) }}</span>
          </div>
          <div class="config-row">
            <span class="config-label">{{ t('word-udpconnections_established') }}</span>
            <span class="config-value">{{ displayValue(data.UDP ?? data.udp) }}</span>
          </div>
          <div class="config-row">
            <span class="config-label">{{ t('word-outbandwidth') }}</span>
            <span class="config-value">{{ changeunit(data.io_send || 0) }}/s</span>
          </div>
          <div class="config-row">
            <span class="config-label">{{ t('word-inbandwidth') }}</span>
            <span class="config-value">{{ changeunit(data.io_recv || 0) }}/s</span>
          </div>
        </CardContent>
      </Card>
    </div>

    <template v-if="boot.systemInfoDisplay">
      <div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
        <ChartCard :title="t('word-load')" :option="loadOption" />
        <ChartCard :title="t('word-cpu')" :option="cpuOption" />
        <ChartCard :title="t('word-memory')" :option="memoryOption" />
        <ChartCard :title="t('word-connections_established')" :option="connectionsOption" />
      </div>
      <ChartCard :title="t('word-bandwidth')" :option="bandwidthOption" />
      <div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
        <ChartCard :title="t('word-trafficstatistics')" :option="flowOption" :height="320" />
        <ChartCard :title="t('word-type')" :option="countsOption" :height="320" />
      </div>
    </template>
  </div>
</template>

<script setup>
import { computed, defineComponent, h, onMounted, ref } from 'vue'
import { toast } from 'vue-sonner'
import {
  Activity,
  Globe2,
  MonitorCheck,
  Network,
} from 'lucide-vue-next'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import EChart from '@/components/EChart.vue'
import { boot } from '@/lib/bootstrap'
import { checkUpdate, fetchDashboard } from '@/lib/api'
import { changeunit } from '@/lib/format'
import { langreply, language, t } from '@/lib/i18n'

const data = ref({})
const loading = ref(true)
const updateState = ref('')
const latestVersion = ref('')
const updateMessage = ref('')

const ProgressBar = defineComponent({
  name: 'ProgressBar',
  props: { value: { type: Number, default: 0 } },
  setup(props) {
    return () =>
      h('div', { class: 'my-2 h-1.5 w-full overflow-hidden rounded-full bg-muted' }, [
        h('div', {
          class: 'h-full rounded-full bg-primary transition-all',
          style: { width: `${Math.max(0, Math.min(100, props.value))}%` },
        }),
      ])
  },
})

const ChartCard = defineComponent({
  name: 'ChartCard',
  props: { title: String, option: Object, height: { type: Number, default: 260 } },
  setup(props) {
    return () =>
      h(Card, { class: 'gap-0 py-0' }, () => [
        h(CardHeader, { class: 'border-b px-5 py-4' }, () => h(CardTitle, null, () => props.title)),
        h(CardContent, { class: 'px-4 py-4' }, () =>
          h(EChart, { option: props.option, height: props.height })
        ),
      ])
  },
})

const stats = computed(() => [
  {
    label: t('word-connectionport'),
    value: boot.bridgePortText || '-',
    icon: Network,
  },
  {
    label: t('word-totalclients'),
    value: displayValue(data.value.clientCount),
    icon: Globe2,
  },
  {
    label: t('word-onlineclients'),
    value: displayValue(data.value.clientOnlineCount),
    icon: MonitorCheck,
  },
  {
    label: t('word-tcpconnections'),
    value: displayValue(data.value.tcpCount),
    icon: Activity,
  },
])

const configRows = computed(() => {
  const d = data.value
  return [
    { label: t('word-bridgingmode'), value: d.bridgeType || '-' },
    { label: t('word-httpport'), value: displayValue(d.httpProxyPort) || '-' },
    { label: t('word-httpsport'), value: displayValue(d.httpsProxyPort) || '-' },
    {
      label: t('word-iprestriction'),
      value: String(d.ipLimit) === 'true' ? t('word-yes') : t('word-no'),
    },
    { label: t('word-trafficdatapersistence'), value: displayValue(d.flowStoreInterval) || '-' },
    { label: t('word-loglevel'), value: displayValue(d.logLevel) || '-' },
    { label: t('word-p2pport'), value: displayValue(d.p2pPort) || '-' },
    { label: t('word-serveriP'), value: displayValue(d.serverIp) || '-' },
  ]
})

const cpuText = computed(() => `${Number(data.value.cpu) || 0}%`)
const memoryText = computed(() => `${Number(data.value.virtual_mem) || 0}%`)
const loadText = computed(() => {
  const raw = data.value.load
  if (!raw) return '-'
  try {
    const parsed = JSON.parse(raw)
    if (Array.isArray(parsed)) return parsed.join('  ')
    if (parsed && typeof parsed === 'object') {
      const keys = ['load1', 'load5', 'load15']
      if (keys.some((key) => parsed[key] !== undefined)) {
        return keys
          .map((key) => (parsed[key] !== undefined ? Number(parsed[key]).toFixed(2) : '-'))
          .join('  ')
      }
      return Object.values(parsed).map((value) => Number(value).toFixed(2)).join('  ')
    }
  } catch (e) {
    // fall through to plain string
  }
  return String(raw).split(/\s+/).filter(Boolean).join('  ') || '-'
})

function displayValue(value) {
  if (value === null || value === undefined || value === '') return ''
  return String(value)
}

const palette = ['#18181b', '#3b82f6', '#10b981', '#f59e0b', '#8b5cf6', '#ef4444', '#06b6d4']
const tooltipStyle = {
  backgroundColor: '#ffffff',
  borderColor: '#e4e4e7',
  borderWidth: 1,
  textStyle: { color: '#18181b', fontSize: 12 },
  extraCssText: 'box-shadow: 0 8px 24px rgba(0,0,0,.08); border-radius: 8px;',
}

function sysValues(field) {
  const d = data.value || {}
  const list = []
  for (let i = 1; i <= 10; i++) {
    const entry = d[`sys${i}`]
    list.push(entry && entry[field] !== undefined ? Number(entry[field]) : 0)
  }
  return list
}

function sysTimes() {
  const d = data.value || {}
  const list = []
  for (let i = 1; i <= 10; i++) {
    const entry = d[`sys${i}`]
    list.push(entry?.time || '')
  }
  return list
}

function lineBase() {
  return {
    color: palette,
    tooltip: { trigger: 'axis', ...tooltipStyle },
    grid: { left: '2%', right: '3%', top: '8%', bottom: '4%', containLabel: true },
    xAxis: {
      type: 'category',
      boundaryGap: false,
      data: sysTimes(),
      axisLine: { lineStyle: { color: '#e4e4e7' } },
      axisTick: { show: false },
      axisLabel: { color: '#71717a', fontSize: 11 },
    },
    yAxis: {
      type: 'value',
      axisLine: { show: false },
      axisTick: { show: false },
      axisLabel: { color: '#71717a', fontSize: 11 },
      splitLine: { lineStyle: { color: '#f4f4f5' } },
    },
  }
}

function lineSeries(name, values, extra = {}) {
  return {
    name,
    type: 'line',
    smooth: true,
    symbol: 'none',
    lineStyle: { width: 2 },
    areaStyle: { opacity: 0.06 },
    data: values,
    ...extra,
  }
}

const loadOption = computed(() => {
  const names = [1, 5, 15].map((n) => `${t('word-load')} ${n}`)
  return {
    ...lineBase(),
    series: [
      lineSeries(names[0], sysValues('load1')),
      lineSeries(names[1], sysValues('load5')),
      lineSeries(names[2], sysValues('load15')),
    ],
  }
})

const cpuOption = computed(() => ({
  ...lineBase(),
  series: [lineSeries(t('word-cpu'), sysValues('cpu'))],
}))

const memoryOption = computed(() => ({
  ...lineBase(),
  series: [
    lineSeries(t('word-virtualmemory'), sysValues('virtual_mem')),
    lineSeries(t('word-swapmemory'), sysValues('swap_mem')),
  ],
}))

const connectionsOption = computed(() => ({
  ...lineBase(),
  series: [
    lineSeries('TCP', sysValues('tcp')),
    lineSeries('UDP', sysValues('udp')),
  ],
}))

const bandwidthOption = computed(() => ({
  ...lineBase(),
  series: [
    lineSeries(t('word-inbandwidth'), sysValues('io_recv')),
    lineSeries(t('word-outbandwidth'), sysValues('io_send')),
  ],
}))

function pieOption(titleItems) {
  return {
    color: palette,
    tooltip: { trigger: 'item', ...tooltipStyle },
    legend: {
      bottom: 0,
      icon: 'circle',
      itemWidth: 8,
      itemHeight: 8,
      textStyle: { color: '#71717a', fontSize: 11 },
    },
    series: [
      {
        type: 'pie',
        radius: ['42%', '68%'],
        center: ['50%', '44%'],
        itemStyle: { borderRadius: 4, borderColor: '#fff', borderWidth: 2 },
        label: { show: false },
        emphasis: { scale: true, scaleSize: 4 },
        data: titleItems,
      },
    ],
  }
}

const flowOption = computed(() =>
  pieOption([
    { name: t('word-inletflow'), value: Number(data.value.inletFlowCount) || 0 },
    { name: t('word-exportflow'), value: Number(data.value.exportFlowCount) || 0 },
  ])
)

const countsOption = computed(() => {
  const d = data.value
  return pieOption([
    { name: t('scheme-host'), value: Number(d.hostCount) || 0 },
    { name: t('scheme-tcp'), value: Number(d.tcpC) || 0 },
    { name: t('scheme-udp'), value: Number(d.udpCount) || 0 },
    { name: t('scheme-httpproxy'), value: Number(d.httpProxyCount) || 0 },
    { name: t('scheme-socks5'), value: Number(d.socks5Count) || 0 },
    { name: t('scheme-secret'), value: Number(d.secretCount) || 0 },
    { name: t('scheme-p2p'), value: Number(d.p2pCount) || 0 },
  ])
})

async function loadData() {
  loading.value = true
  try {
    data.value = await fetchDashboard()
  } catch (e) {
    toast.error(langreply(e.message || 'load failed'))
  } finally {
    loading.value = false
  }
}

async function runUpdateCheck() {
  try {
    const res = await checkUpdate()
    if (res.status === 1 && res.has_update) {
      updateState.value = 'available'
      latestVersion.value = res.latest_version || ''
    } else if (res.status === 1) {
      updateState.value = 'latest'
    } else {
      updateState.value = 'failed'
      updateMessage.value = res.msg || ''
    }
  } catch (e) {
    updateState.value = 'failed'
    updateMessage.value = e.message || ''
  }
}

onMounted(() => {
  loadData()
  runUpdateCheck()
})
</script>
