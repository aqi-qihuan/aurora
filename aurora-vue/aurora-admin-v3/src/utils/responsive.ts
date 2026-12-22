import { ref, onBeforeUnmount } from 'vue'

/**
 * 响应式媒体查询 Hook
 * 返回一个 ref，表示当前视口是否匹配给定媒体查询
 */
export function useMediaQuery(query: string) {
  const matches = ref(false)

  if (typeof window === 'undefined' || !window.matchMedia) {
    return matches
  }

  const mql = window.matchMedia(query)
  matches.value = mql.matches

  const handler = (e: MediaQueryListEvent) => {
    matches.value = e.matches
  }

  if (mql.addEventListener) {
    mql.addEventListener('change', handler)
  } else if ((mql as any).addListener) {
    ;(mql as any).addListener(handler)
  }

  onBeforeUnmount(() => {
    if (mql.removeEventListener) {
      mql.removeEventListener('change', handler)
    } else if ((mql as any).removeListener) {
      ;(mql as any).removeListener(handler)
    }
  })

  return matches
}

/**
 * 是否为移动端（与 CSS 断点 768px 保持一致）
 */
export function useIsMobile() {
  return useMediaQuery('(max-width: 768px)')
}
