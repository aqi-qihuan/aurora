/**
 * 强调色同步工具：将主题设置中的强调色同步到全局品牌变量与 Element Plus 主色变量。
 * 仅操作 CSS 自定义属性，不改变主题存储结构与交互流程。
 */

const ACCENT_VARS = [
  '--color-primary',
  '--color-primary-light',
  '--color-primary-dark',
  '--primary',
  '--primary-hover',
  '--primary-light',
  '--primary-glow',
  '--border-glow',
  '--border-focus',
  '--el-color-primary'
] as const

function parseHex(color: string): [number, number, number] | null {
  let hex = color.trim().replace('#', '')
  if (/^[0-9a-fA-F]{3}$/.test(hex)) {
    hex = hex.split('').map(c => c + c).join('')
  }
  if (!/^[0-9a-fA-F]{6}$/.test(hex)) return null
  const num = parseInt(hex, 16)
  return [(num >> 16) & 0xff, (num >> 8) & 0xff, num & 0xff]
}

function toHex(r: number, g: number, b: number): string {
  return '#' + ((1 << 24) | (r << 16) | (g << 8) | b).toString(16).slice(1)
}

export function adjustColor(color: string, amount: number): string {
  const rgb = parseHex(color)
  if (!rgb) return color
  const [r, g, b] = rgb.map(v => Math.min(255, Math.max(0, v + amount)))
  return toHex(r, g, b)
}

export function applyAccentColor(color: string, root: HTMLElement = document.documentElement): void {
  const rgb = parseHex(color)
  if (!rgb) return
  const [r, g, b] = rgb
  const isDark = root.getAttribute('data-theme') === 'dark'

  root.style.setProperty('--color-primary', color)
  root.style.setProperty('--color-primary-light', adjustColor(color, 20))
  root.style.setProperty('--color-primary-dark', adjustColor(color, -20))
  root.style.setProperty('--primary', color)
  root.style.setProperty('--primary-hover', adjustColor(color, isDark ? 18 : -18))
  root.style.setProperty('--primary-light', `rgba(${r}, ${g}, ${b}, ${isDark ? 0.12 : 0.08})`)
  root.style.setProperty('--primary-glow', `rgba(${r}, ${g}, ${b}, ${isDark ? 0.25 : 0.15})`)
  root.style.setProperty('--border-glow', `rgba(${r}, ${g}, ${b}, ${isDark ? 0.4 : 0.3})`)
  root.style.setProperty('--border-focus', color)
  root.style.setProperty('--el-color-primary', color)
}

export function resetAccentColor(root: HTMLElement = document.documentElement): void {
  ACCENT_VARS.forEach(name => root.style.removeProperty(name))
}
