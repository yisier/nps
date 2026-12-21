import { ref, computed } from 'vue'
import { staticUrl } from './bootstrap'

const current = ref('en-US')
const content = ref({})
const menu = ref({ 'zh-CN': '简体中文', 'en-US': 'English' })
const defaultLang = ref('en-US')
const loaded = ref(false)

function normalizeLang(lang) {
  if (!lang) return null
  const lower = String(lang).toLowerCase()
  const primary = lower.split('-')[0]
  let fallback = null
  for (const key of Object.keys(menu.value)) {
    const k = key.toLowerCase()
    if (k === lower) return key
    if (fallback == null && k.split('-')[0] === primary) fallback = key
  }
  return fallback
}

function getCookie(name) {
  if (!document.cookie) return null
  const start = document.cookie.indexOf(`${name}=`)
  if (start === -1) return null
  let end = document.cookie.indexOf(';', start)
  if (end === -1) end = document.cookie.length
  return unescape(document.cookie.substring(start + name.length + 1, end))
}

function setCookie(name, value) {
  const expires = new Date(Date.now() + 36500 * 86400000).toUTCString()
  const base = (window.__NPS_BOOTSTRAP__?.webBaseUrl || '').replace(/\/+$/, '')
  document.cookie = `${name}=${escape(value)}; expires=${expires}; path=${base || '/'}`
}

function nodeValue(node) {
  const elementChildren = Array.from(node.children || [])
  if (!elementChildren.length) return (node.textContent || '').trim()
  const obj = {}
  for (const child of elementChildren) {
    const key = child.getAttribute('id') || child.tagName
    const value = nodeValue(child)
    if (obj[key] === undefined) {
      obj[key] = value
    } else if (Array.isArray(obj[key])) {
      obj[key].push(value)
    } else {
      obj[key] = [obj[key], value]
    }
  }
  return obj
}

function parseXml(xmlText) {
  const doc = new DOMParser().parseFromString(xmlText, 'application/xml')
  const root = doc.documentElement
  const parsed = {}
  for (const child of Array.from(root.children || [])) {
    const key = child.getAttribute('id') || child.tagName
    const value = nodeValue(child)
    if (parsed[key] === undefined) parsed[key] = value
    else if (Array.isArray(parsed[key])) parsed[key].push(value)
    else parsed[key] = [parsed[key], value]
  }
  return parsed
}

export async function loadLanguages() {
  if (loaded.value) return
  try {
    const res = await fetch(staticUrl(`/static/page/languages.xml?v=${encodeURIComponent(window.__NPS_BOOTSTRAP__?.version || '')}`))
    const text = await res.text()
    const parsed = parseXml(text)
    content.value = parsed
    if (parsed.languages && typeof parsed.languages === 'object') {
      menu.value = parsed.languages
    }
    const def = typeof parsed.default === 'string' ? parsed.default : 'en-US'
    defaultLang.value = def
    const saved = normalizeLang(getCookie('lang'))
    const nav = normalizeLang(navigator.language || navigator.browserLanguage)
    current.value = saved || nav || def
  } catch (e) {
    // If the translation file cannot be loaded keep fallback keys.
  } finally {
    loaded.value = true
  }
}

function pickString(entry) {
  if (entry == null) return null
  if (typeof entry === 'string') return entry
  if (Array.isArray(entry)) {
    if (!entry.length) return null
    const picked = entry[Math.floor(Math.random() * entry.length)]
    return pickString(picked)
  }
  if (typeof entry === 'object') {
    return entry[current.value] || entry[defaultLang.value] || null
  }
  return null
}

export function t(key, fallback = '') {
  if (!key) return fallback
  const entry = content.value[String(key).toLowerCase()]
  const value = pickString(entry)
  if (value != null) return value
  return fallback || key
}

export function langreply(raw) {
  const reply = content.value.reply
  if (!reply || !raw) return raw
  const key = String(raw).replace(/[\s,\.\?]*/g, '').toLowerCase()
  const entry = reply[key]
  if (entry === undefined) return raw
  return pickString(entry) || raw
}

export function confirmText(action) {
  const confirm = content.value.confirm
  const entry = confirm && confirm[action]
  const value = pickString(entry)
  if (value) return value
  if (action === 'noselected') return 'Please select items to delete!'
  return `Are you sure you want to ${action} it?`
}

export function setLanguage(lang) {
  current.value = lang
  setCookie('lang', lang)
}

export function languageReady() {
  return loaded.value
}

export const language = current
export const languagesMenu = menu
export const i18nReady = loaded
export const languageOptions = computed(() =>
  Object.entries(menu.value || {}).map(([code, label]) => ({ code, label }))
)
