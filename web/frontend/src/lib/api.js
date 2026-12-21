import { apiUrl, boot } from './bootstrap'

export class ApiError extends Error {
  constructor(message, status = 0, data = null) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.data = data
  }
}

export class AuthError extends ApiError {
  constructor() {
    super('unauthorized', 401)
    this.name = 'AuthError'
  }
}

function toBody(data) {
  const params = new URLSearchParams()
  if (!data) return params
  if (data instanceof URLSearchParams) return data
  if (typeof FormData !== 'undefined' && data instanceof FormData) return data
  for (const [key, value] of Object.entries(data)) {
    if (value === undefined || value === null) continue
    if (Array.isArray(value)) {
      value.forEach((item) => params.append(key, item))
    } else {
      params.append(key, value)
    }
  }
  return params
}

async function request(path, options = {}) {
  const { method = 'POST', data, query, headers = {}, raw = false } = options
  let target = apiUrl(path)
  if (query) {
    const qs = new URLSearchParams()
    for (const [key, value] of Object.entries(query)) {
      if (value === undefined || value === null || value === '') continue
      qs.append(key, value)
    }
    const text = qs.toString()
    if (text) target += `${target.includes('?') ? '&' : '?'}${text}`
  }

  const init = {
    method,
    credentials: 'same-origin',
    headers: { ...headers },
  }

  if (method !== 'GET' && method !== 'HEAD') {
    const body = toBody(data)
    if (typeof FormData !== 'undefined' && body instanceof FormData) {
      init.body = body
    } else {
      init.body = body.toString()
      init.headers['Content-Type'] = 'application/x-www-form-urlencoded; charset=UTF-8'
    }
  }

  let res
  try {
    res = await fetch(target, init)
  } catch (e) {
    throw new ApiError(e.message || 'network error', 0)
  }

  const contentType = res.headers.get('content-type') || ''
  const isJson = contentType.includes('application/json')
  const redirectToLogin = () => {
    const loginPath = apiUrl('/login/index')
    if (!window.location.pathname.endsWith('/login/index')) {
      window.location.href = loginPath
    }
    return new AuthError()
  }
  if (res.redirected && /\/login\/index(?:[?#]|$)/.test(res.url)) {
    throw redirectToLogin()
  }
  if (!isJson) {
    const text = await res.text()
    // A redirect to the login shell or other HTML means the session expired.
    if (/<!doctype html|<html/i.test(text) && !raw) {
      throw redirectToLogin()
    }
    if (!res.ok) throw new ApiError(`HTTP ${res.status}`, res.status)
    return raw ? text : {}
  }

  const json = await res.json()
  if (!res.ok) {
    throw new ApiError(json?.msg || `HTTP ${res.status}`, res.status, json)
  }
  return json
}

export function get(path, options = {}) {
  return request(path, { ...options, method: 'GET' })
}

export function post(path, data, options = {}) {
  return request(path, { ...options, method: 'POST', data })
}

export async function postAction(path, data, options = {}) {
  const res = await post(path, data, options)
  return res
}

export async function fetchDashboard() {
  const res = await get('/index/getdashboard')
  return res.data || {}
}

export async function fetchGlobal() {
  const res = await get('/global/get')
  return res.data || {}
}

export async function fetchClients(params) {
  return post('/client/list', params)
}

export async function fetchTunnels(params) {
  return post('/index/gettunnel', params)
}

export async function fetchHosts(params, clientId) {
  return post('/index/hostlist', params, {
    query: { client_id: clientId ? String(clientId) : '' },
  })
}

export async function fetchTunnel(id) {
  return get('/index/getonetunnel', { query: { id } })
}

export async function fetchClient(id) {
  return post('/client/getclient', { id })
}

export async function fetchHost(id) {
  return post('/index/gethost', { id })
}

export async function checkUpdate() {
  return get('/index/checkupdate')
}

export function basePrefix() {
  return boot.webBaseUrl || ''
}
