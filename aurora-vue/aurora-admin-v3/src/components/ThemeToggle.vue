<template>
  <div class="theme-toggle-wrapper">
    <el-tooltip
      :content="isDark ? '切换到浅色模式' : '切换到深色模式'"
      placement="bottom"
      effect="light"
    >
      <button
        class="theme-toggle-btn"
        :class="{ 'is-dark': isDark }"
        @click="toggleTheme"
        aria-label="切换主题"
      >
        <transition name="icon-fade" mode="out-in">
          <el-icon v-if="isDark" key="moon" :size="20"><Moon /></el-icon>
          <el-icon v-else key="sunny" :size="20"><Sunny /></el-icon>
        </transition>
      </button>
    </el-tooltip>
  </div>
</template>

<script setup>
import { ref, onMounted, onBeforeUnmount } from 'vue'
import { Moon, Sunny } from '@element-plus/icons-vue'

const emit = defineEmits(['theme-change'])

const isDark = ref(false)

const checkTheme = () => {
  const root = document.documentElement
  const savedDarkMode = localStorage.getItem('aurora-dark-mode')
  const followSystem = localStorage.getItem('aurora-theme-follow-system') !== 'false'

  if (followSystem) {
    const systemDark = window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches
    isDark.value = systemDark
  } else {
    isDark.value = savedDarkMode === 'true'
  }

  if (isDark.value) {
    root.setAttribute('data-theme', 'dark')
  } else {
    root.removeAttribute('data-theme')
  }
}

const toggleTheme = () => {
  const root = document.documentElement
  isDark.value = !isDark.value

  if (isDark.value) {
    root.setAttribute('data-theme', 'dark')
    localStorage.setItem('aurora-dark-mode', 'true')
  } else {
    root.removeAttribute('data-theme')
    localStorage.setItem('aurora-dark-mode', 'false')
  }

  localStorage.setItem('aurora-theme-follow-system', 'false')

  emit('theme-change', isDark.value)
}

const handleSystemThemeChange = (e) => {
  const followSystem = localStorage.getItem('aurora-theme-follow-system') !== 'false'
  if (followSystem) {
    isDark.value = e.matches
    const root = document.documentElement
    if (isDark.value) {
      root.setAttribute('data-theme', 'dark')
    } else {
      root.removeAttribute('data-theme')
    }
  }
}

onMounted(() => {
  checkTheme()
  if (window.matchMedia) {
    const mediaQuery = window.matchMedia('(prefers-color-scheme: dark)')
    mediaQuery.addEventListener('change', handleSystemThemeChange)
  }
})

onBeforeUnmount(() => {
  if (window.matchMedia) {
    const mediaQuery = window.matchMedia('(prefers-color-scheme: dark)')
    mediaQuery.removeEventListener('change', handleSystemThemeChange)
  }
})
</script>

<style scoped>
.theme-toggle-wrapper {
  display: inline-flex;
  align-items: center;
}

.theme-toggle-btn {
  width: 40px;
  height: 40px;
  border-radius: 10px;
  border: none;
  background: var(--el-fill-color-light, #f5f7fa);
  color: var(--el-text-color-secondary, #606266);
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 20px;
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  position: relative;
  overflow: hidden;
}

.theme-toggle-btn:hover {
  background: rgba(64, 158, 255, 0.1);
  color: var(--el-color-primary, #409eff);
  transform: scale(1.05);
}

.theme-toggle-btn.is-dark {
  background: linear-gradient(135deg, var(--primary) 0%, var(--primary-hover) 100%);
  color: #fff;
}

.theme-toggle-btn.is-dark:hover {
  background: linear-gradient(135deg, var(--primary-hover) 0%, var(--primary) 100%);
  box-shadow: 0 4px 12px rgba(59, 130, 246, 0.4);
}

.theme-toggle-btn i {
  transition: transform 0.3s ease;
}

.theme-toggle-btn:hover i {
  transform: rotate(15deg);
}

.icon-fade-enter-active,
.icon-fade-leave-active {
  transition: all 0.2s ease;
}

.icon-fade-enter {
  opacity: 0;
  transform: scale(0.5) rotate(-45deg);
}

.icon-fade-leave-to {
  opacity: 0;
  transform: scale(0.5) rotate(45deg);
}

@media (max-width: 768px) {
  .theme-toggle-btn {
    width: 36px;
    height: 36px;
    font-size: 18px;
  }
}
</style>
