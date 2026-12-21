import { baseUrl } from './bootstrap'

export function mapLegacyRoute() {
  const currentHash = window.location.hash || ''
  if (currentHash && currentHash !== '#' && currentHash !== '#/') {
    return currentHash
  }

  const rawPath = window.location.pathname || '/'
  let path = rawPath
  if (baseUrl && path.startsWith(baseUrl)) {
    path = path.slice(baseUrl.length) || '/'
  }
  if (!path.startsWith('/')) path = `/${path}`
  path = path.replace(/\/+$/, '') || '/'
  const search = new URLSearchParams(window.location.search || '')

  let target = '/index'
  if (path === '/login' || path === '/login/index') {
    target = '/login'
  } else if (path === '/login/register') {
    target = '/register'
  } else if (path === '/' || path === '/index' || path === '/index/index') {
    target = '/index'
  } else if (path === '/client/list') {
    target = '/clients'
  } else if (path === '/client/add') {
    target = '/clients/add'
  } else if (path === '/client/edit') {
    const id = search.get('id')
    target = id ? `/clients/${encodeURIComponent(id)}/edit` : '/clients'
  } else if (path.startsWith('/index/')) {
    const action = path.slice('/index/'.length).toLowerCase()
    const tunnelMap = {
      tcp: 'tcp',
      udp: 'udp',
      http: 'http',
      socks5: 'socks5',
      secret: 'secret',
      p2p: 'p2p',
      file: 'file',
    }
    if (action === 'help') {
      target = '/help'
    } else if (action === 'hostlist') {
      target = '/hosts'
      const clientId = search.get('client_id')
      if (clientId) search.set('client_id', clientId)
      else search.delete('client_id')
    } else if (action === 'host' || action === 'hostlist') {
      target = '/hosts'
    } else if (action === 'add') {
      target = '/tunnels/add'
      const typeParam = search.get('type')
      if (typeParam) search.set('type', typeParam)
      const clientId = search.get('client_id')
      if (clientId) search.set('client_id', clientId)
    } else if (action === 'edit') {
      const id = search.get('id')
      target = id ? `/tunnels/${encodeURIComponent(id)}/edit` : '/index'
    } else if (action === 'addhost') {
      target = '/hosts/add'
      const clientId = search.get('client_id')
      if (clientId) search.set('client_id', clientId)
    } else if (action === 'edithost') {
      const id = search.get('id')
      target = id ? `/hosts/${encodeURIComponent(id)}/edit` : '/hosts'
    } else if (action === 'all') {
      target = '/tunnels/all'
      const clientId = search.get('client_id')
      if (clientId) search.set('client_id', clientId)
    } else if (tunnelMap[action]) {
      target = `/tunnels/${tunnelMap[action]}`
    } else {
      target = '/index'
    }
  } else if (path === '/global' || path === '/global/index') {
    target = '/global'
  }

  // Keep only query parameters relevant to the mapped page.
  if (target !== '/hosts/all') {
    if (target === '/hosts' || target === '/hosts/add' || target === '/tunnels/all' || target === '/tunnels/add') {
      if (!search.has('client_id')) search.delete('client_id')
    } else if (target === '/tunnels/add') {
      // type & client_id only
    } else {
      search.forEach((_, key) => {
        if (key !== 'type' && key !== 'client_id') search.delete(key)
      })
      if (target !== '/tunnels/add' && target !== '/tunnels/all' && target !== '/hosts' && target !== '/hosts/add') {
        search.forEach((_, key) => search.delete(key))
      }
    }
  }
  const query = search.toString()
  const hash = `#${target}${query ? `?${query}` : ''}`
  window.history.replaceState(null, '', `${window.location.pathname}${hash}`)
  return hash
}
