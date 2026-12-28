export const boot = window.__NPS_BOOTSTRAP__ || {
  webBaseUrl: '',
  version: '',
  authenticated: false,
  isAdmin: false,
  username: '',
  bridgeType: 'tcp',
  tlsEnable: false,
  tunnelPort: '',
  tlsPort: '',
  bridgePortText: '',
  win: './npc',
  ip: '',
  httpProxyPort: '',
  httpsProxyPort: '',
  allowFlowLimit: true,
  allowRateLimit: true,
  allowConnectionNumLimit: true,
  allowTunnelNumLimit: true,
  allowMultiIp: true,
  allowLocalProxy: false,
  allowUserLogin: true,
  allowUserRegister: false,
  allowUserChangeUsername: true,
  systemInfoDisplay: true,
  openCaptcha: false,
}

export const baseUrl = (boot.webBaseUrl || '').replace(/\/+$/, '')

export function apiUrl(path) {
  if (!path) return baseUrl || '/'
  if (/^https?:\/\//i.test(path)) return path
  return `${baseUrl}${path.startsWith('/') ? path : `/${path}`}`
}

export function staticUrl(path) {
  return apiUrl(path.startsWith('/') ? path : `/${path}`)
}
