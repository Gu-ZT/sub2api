import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { DshTheme } from '@dsh-plugin/dsh-ui-components-vue'

function readDocumentDark(): boolean {
  if (typeof document === 'undefined') return false
  return document.documentElement.classList.contains('dark')
}

function syncArcoThemeAttr(dark: boolean): void {
  if (typeof document === 'undefined' || !document.body) return
  if (dark) {
    document.body.setAttribute('arco-theme', 'dark')
  } else {
    document.body.removeAttribute('arco-theme')
  }
}

export function useDshThemeSync() {
  const { locale } = useI18n()
  const isDark = ref<boolean>(readDocumentDark())
  let observer: MutationObserver | null = null

  const updateFromDom = () => {
    const dark = readDocumentDark()
    isDark.value = dark
    syncArcoThemeAttr(dark)
  }

  onMounted(() => {
    updateFromDom()
    if (typeof MutationObserver !== 'undefined' && typeof document !== 'undefined') {
      observer = new MutationObserver(updateFromDom)
      observer.observe(document.documentElement, {
        attributes: true,
        attributeFilter: ['class']
      })
    }
  })

  onUnmounted(() => {
    observer?.disconnect()
    observer = null
  })

  const dshTheme = computed<DshTheme>(() => (isDark.value ? 'dark' : 'light'))

  const dshLocale = computed(() => {
    const raw = String(locale.value || 'zh-CN').toLowerCase()
    if (raw.startsWith('zh')) return 'zh-CN'
    if (raw.startsWith('ja')) return 'ja-JP'
    return 'en-US'
  })

  function setDark(dark: boolean) {
    if (typeof document === 'undefined') return
    document.documentElement.classList.toggle('dark', dark)
    localStorage.setItem('theme', dark ? 'dark' : 'light')
    updateFromDom()
  }

  function toggleDark() {
    setDark(!isDark.value)
  }

  return {
    isDark,
    dshTheme,
    dshLocale,
    setDark,
    toggleDark
  }
}
