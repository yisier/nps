export function changeunit(limit) {
  const value = Number(limit) || 0
  let size
  if (value < 0.1 * 1024) {
    size = `${value.toFixed(2)}B`
  } else if (value < 0.1 * 1024 * 1024) {
    size = `${(value / 1024).toFixed(2)}KB`
  } else if (value < 0.1 * 1024 * 1024 * 1024) {
    size = `${(value / (1024 * 1024)).toFixed(2)}MB`
  } else {
    size = `${(value / (1024 * 1024 * 1024)).toFixed(2)}GB`
  }
  const index = size.indexOf('.')
  if (index >= 0 && size.substr(index + 1, 2) === '00') {
    return size.substring(0, index) + size.substr(index + 3, 2)
  }
  return size
}

export function encodeToBase64(str) {
  const utf8 = unescape(encodeURIComponent(`nps:${str}`))
  return btoa(utf8)
}

export async function copyText(text) {
  try {
    if (navigator.clipboard && window.isSecureContext) {
      await navigator.clipboard.writeText(text)
      return true
    }
  } catch (e) {
    // fall through to the legacy copy path
  }
  const textarea = document.createElement('textarea')
  textarea.value = text
  textarea.style.position = 'fixed'
  textarea.style.opacity = '0'
  document.body.appendChild(textarea)
  textarea.select()
  let ok = false
  try {
    ok = document.execCommand('copy')
  } catch (e) {
    ok = false
  }
  document.body.removeChild(textarea)
  return ok
}

export function joinLines(list) {
  if (!Array.isArray(list)) return list || ''
  return list.join('\r\n')
}

export function splitLines(text) {
  if (!text) return []
  return String(text).split(/\r?\n/).filter((line) => line.trim() !== '')
}
