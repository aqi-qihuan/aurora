<template>
  <div>
    <div class="nav-bar">
      <div class="left-menu">
        <div class="hambuger-container" role="button" tabindex="0" :aria-label="appStore.collapse ? '展开侧边栏' : '折叠侧边栏'" @click="trigger" @keydown.enter="trigger" @keydown.space.prevent="trigger">
          <el-icon :size="20">
            <component :is="appStore.collapse ? 'Expand' : 'Fold'" />
          </el-icon>
        </div>
        <el-breadcrumb separator="/">
          <el-breadcrumb-item v-for="item of breadcrumbs" :key="item.path">
            <span v-if="item.redirect">{{ item.name }}</span>
            <router-link v-else :to="item.path">{{ item.name }}</router-link>
          </el-breadcrumb-item>
        </el-breadcrumb>
      </div>
      <div class="right-menu">
        <div class="screen-full" role="button" tabindex="0" aria-label="全屏切换" title="全屏" @click="fullScreen" @keydown.enter="fullScreen" @keydown.space.prevent="fullScreen">
          <el-icon :size="18"><FullScreen /></el-icon>
        </div>
        <div class="theme-toggle" role="button" tabindex="0" aria-label="主题设置" title="主题设置" @click="showThemeSettings" @keydown.enter="showThemeSettings" @keydown.space.prevent="showThemeSettings">
          <el-icon :size="18"><Operation /></el-icon>
        </div>
        <el-dropdown @command="handleCommand">
          <div class="user-dropdown">
            <el-avatar :size="36" :src="userStore.userInfo?.avatar" />
            <span class="user-name">{{ userStore.userInfo?.nickname || 'Admin' }}</span>
            <el-icon :size="12"><CaretBottom /></el-icon>
          </div>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item command="setting">
                <el-icon><User /></el-icon>
                <span>个人中心</span>
              </el-dropdown-item>
              <el-dropdown-item command="logout" divided>
                <el-icon><SwitchButton /></el-icon>
                <span>退出登录</span>
              </el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </div>
    </div>
    <div class="tabs-view-container">
      <div class="tabs-wrapper" ref="tabsWrapper">
        <span 
          :class="isActive(item)" 
          v-for="item of appStore.tabList" 
          :key="item.path" 
          @click="goTo(item)">
          {{ item.name }}
          <el-icon
            v-if="item.path != '/home'"
            class="el-icon-close"
            :aria-label="'关闭 ' + item.name + ' 标签页'"
            @click.stop="removeTab(item)">
            <Close />
          </el-icon>
        </span>
      </div>
      <div class="tabs-close-item" @click="closeAllTab">全部关闭</div>
    </div>
    <ThemeSettings ref="themeSettingsRef" v-model:visible="themeSettingsVisible" />
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onBeforeUnmount, nextTick, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import {
  Fold, Expand, FullScreen, Operation, CaretBottom,
  User, SwitchButton, Close
} from '@element-plus/icons-vue'
import { useUserStore } from '@/stores/user'
import { useAppStore } from '@/stores/app'
import ThemeSettings from '@/components/ThemeSettings.vue'
import request from '@/utils/request'

const emit = defineEmits(['toggle-mobile-sidebar'])

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()
const appStore = useAppStore()

const themeSettingsVisible = ref(false)
const themeSettingsRef = ref(null)
const fullscreen = ref(false)
const tabsWrapper = ref(null)

// 将当前激活的标签滚动到标签栏可视区中间（移动端屏幕较窄时避免一直左滑找当前页）
const scrollActiveTabIntoView = () => {
  const wrap = tabsWrapper.value
  if (!wrap) return
  const active = wrap.querySelector('.tabs-view-item-active')
  if (!active) return
  const wrapRect = wrap.getBoundingClientRect()
  const activeRect = active.getBoundingClientRect()
  const target =
    wrap.scrollLeft +
    (activeRect.left - wrapRect.left) -
    (wrap.clientWidth - activeRect.width) / 2
  wrap.scrollTo({ left: Math.max(0, target), behavior: 'smooth' })
}

// 面包屑导航
const breadcrumbs = computed(() => {
  let matched = route.matched.filter((item) => item.name)
  const first = matched[0]
  if (first && first.name !== '首页') {
    matched = [{ path: '/home', name: '首页' }].concat(matched)
  }
  return matched
})

// 监听路由变化，添加标签并自动定位当前标签
watch(
  () => route.path,
  async (newPath) => {
    if (newPath && newPath !== '/login') {
      appStore.saveTab(route)
    }
    await nextTick()
    scrollActiveTabIntoView()
  },
  { immediate: true }
)

const goTo = (tab) => {
  router.push({ path: tab.path })
}

const removeTab = (tab) => {
  // 如果关闭的是当前页面，需要先跳转再移除
  if (tab.path === route.path) {
    const tabList = appStore.tabList
    const currentIndex = tabList.findIndex(t => t.path === tab.path)
    
    // 移除标签
    appStore.removeTab(tab)
    
    // 获取更新后的列表
    const newTabList = appStore.tabList
    
    // 如果还有标签，跳转到前一个或后一个
    if (newTabList.length > 0) {
      // 优先跳转到前一个标签
      const targetIndex = Math.min(currentIndex, newTabList.length - 1)
      const targetTab = newTabList[Math.max(0, targetIndex - 1)]
      router.push({ path: targetTab.path })
    } else {
      // 如果没有标签了，跳转到首页
      router.push({ path: '/home' })
    }
  } else {
    // 关闭的不是当前页面，直接移除
    appStore.removeTab(tab)
  }
}

const trigger = () => {
  // 检测是否为移动端（与 CSS 的 max-width: 768px 保持一致）
  if (window.innerWidth <= 768) {
    // 移动端触发侧边栏切换事件
    emit('toggle-mobile-sidebar')
  } else {
    // 桌面端切换折叠状态
    appStore.toggleCollapse()
  }
}

const handleCommand = (command) => {
  if (command == 'setting') {
    router.push({ path: '/setting' })
  }
  if (command == 'logout') {
    request.post('/users/logout').then(({ data }) => {
      userStore.logout()
      appStore.resetTab()
      router.push({ path: '/login' })
    }).catch(() => {})
  }
}

const closeAllTab = () => {
  appStore.resetTab()
  router.push({ path: '/home' })
}

const fullScreen = () => {
  let element = document.documentElement
  if (fullscreen.value) {
    if (document.exitFullscreen) {
      document.exitFullscreen()
    } else if (document.webkitCancelFullScreen) {
      document.webkitCancelFullScreen()
    } else if (document.mozCancelFullScreen) {
      document.mozCancelFullScreen()
    } else if (document.msExitFullscreen) {
      document.msExitFullscreen()
    }
  } else {
    if (element.requestFullscreen) {
      element.requestFullscreen()
    } else if (element.webkitRequestFullScreen) {
      element.webkitRequestFullScreen()
    } else if (element.mozRequestFullScreen) {
      element.mozRequestFullScreen()
    } else if (element.msRequestFullscreen) {
      element.msRequestFullscreen()
    }
  }
  fullscreen.value = !fullscreen.value
}

const showThemeSettings = () => {
  themeSettingsVisible.value = true
  nextTick(() => {
    if (themeSettingsRef.value && themeSettingsRef.value.open) {
      themeSettingsRef.value.open()
    }
  })
}

const isActive = (tab) => {
  return tab.path == route.path ? 'tabs-view-item-active' : 'tabs-view-item'
}
</script>

<style scoped>
/* ===== 导航栏与标签栏（统一克制的科技感） ===== */
.nav-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 20px;
  height: 56px;
  background: var(--bg-base);
  border-bottom: 1px solid var(--border-light);
  box-shadow: none;
  transition: background-color 0.25s ease, border-color 0.25s ease;
}

.left-menu {
  display: flex;
  align-items: center;
  gap: 16px;
  flex: 1;
  min-width: 0;
}

.hambuger-container {
  font-size: 18px;
  cursor: pointer;
  color: var(--text-secondary);
  transition: background-color 0.2s ease, color 0.2s ease;
  width: 36px;
  height: 36px;
  padding: 0;
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.hambuger-container:hover {
  background-color: var(--primary-light);
  color: var(--primary);
}

.el-breadcrumb {
  flex: 1;
  min-width: 0;
}

:deep(.el-breadcrumb__inner),
:deep(.el-breadcrumb__separator) {
  color: var(--text-secondary);
  font-weight: 400;
  font-size: 13px;
}

:deep(.el-breadcrumb__item:last-child .el-breadcrumb__inner),
:deep(.el-breadcrumb__item:last-child .el-breadcrumb__inner a) {
  color: var(--text-primary);
  font-weight: 500;
}

:deep(.el-breadcrumb__inner a),
:deep(.el-breadcrumb__inner.is-link) {
  color: var(--text-secondary);
  transition: color 0.2s ease;
}

:deep(.el-breadcrumb__inner a:hover),
:deep(.el-breadcrumb__inner.is-link:hover) {
  color: var(--primary);
}

.right-menu {
  display: flex;
  align-items: center;
  gap: 8px;
}

.screen-full,
.theme-toggle {
  width: 36px;
  height: 36px;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  color: var(--text-secondary);
  border-radius: 8px;
  transition: background-color 0.2s ease, color 0.2s ease;
  background: transparent;
  border: none;
}

.screen-full:hover,
.theme-toggle:hover {
  background-color: var(--primary-light);
  color: var(--primary);
}

.user-dropdown {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  padding: 4px 10px;
  border-radius: 8px;
  transition: background-color 0.2s ease;
}

.user-dropdown:hover {
  background-color: var(--primary-light);
}

.user-name {
  font-size: 13px;
  font-weight: 500;
  color: var(--text-primary);
  max-width: 100px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.tabs-view-container {
  display: flex;
  align-items: center;
  position: relative;
  padding: 0 16px;
  height: 44px;
  background: var(--bg-deep);
  border-bottom: 1px solid var(--border-light);
}

.tabs-wrapper {
  flex: 1;
  overflow-x: auto;
  overflow-y: hidden;
  white-space: nowrap;
  display: flex;
  align-items: center;
  gap: 8px;
  scrollbar-width: none;
}

.tabs-wrapper::-webkit-scrollbar {
  display: none;
}

.tabs-view-item,
.tabs-view-item-active {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  cursor: pointer;
  height: 32px;
  line-height: 32px;
  border: 1px solid var(--border-light);
  border-radius: 8px;
  color: var(--text-secondary);
  background: var(--bg-base);
  padding: 0 12px;
  font-size: 12px;
  font-weight: 400;
  transition: background-color 0.2s ease, color 0.2s ease, border-color 0.2s ease;
}

.tabs-view-item:hover {
  color: var(--primary);
  border-color: var(--border-glow);
}

.tabs-view-item-active,
.tabs-view-item-active:hover {
  background: var(--primary-light);
  color: var(--primary);
  border-color: var(--border-glow);
  font-weight: 600;
}

.tabs-view-item-active::before {
  content: '';
  display: inline-block;
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: var(--primary);
  margin-right: 6px;
  flex-shrink: 0;
}

.tabs-close-item {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  cursor: pointer;
  height: 32px;
  line-height: 32px;
  margin-left: 12px;
  border: 1px solid var(--border-light);
  border-radius: 8px;
  color: var(--text-secondary);
  background: var(--bg-base);
  padding: 0 12px;
  font-size: 12px;
  transition: background-color 0.2s ease, color 0.2s ease, border-color 0.2s ease;
}

.tabs-close-item:hover {
  color: var(--danger);
  border-color: rgba(239, 68, 68, 0.35);
  background: var(--danger-light);
}

.el-icon-close {
  margin-left: 6px;
  padding: 2px;
  border-radius: 4px;
  font-size: 12px;
  transition: background-color 0.2s ease, color 0.2s ease;
}

.el-icon-close:hover {
  background: rgba(239, 68, 68, 0.14);
  color: var(--danger);
}

*::-webkit-scrollbar {
  width: 6px;
  height: 6px;
}

*::-webkit-scrollbar-thumb {
  border-radius: 3px;
  background-color: var(--border-default);
  transition: background-color 0.15s ease;
}

*::-webkit-scrollbar-thumb:hover {
  background-color: var(--primary);
}

@media (max-width: 768px) {
  .nav-bar {
    padding: 0 8px;
    height: 56px;
    gap: 4px;
  }

  .left-menu {
    gap: 4px;
    min-width: 0;
  }

  .el-breadcrumb {
    display: none;
  }

  .hambuger-container,
  .screen-full,
  .theme-toggle {
    width: 44px;
    height: 44px;
    flex-shrink: 0;
  }

  .right-menu {
    gap: 2px;
    flex-shrink: 0;
  }

  .user-dropdown {
    padding: 4px 6px;
    min-height: 44px;
  }

  .user-name {
    display: none;
  }

  .tabs-view-container {
    padding: 0 8px;
    height: 44px;
  }

  .tabs-wrapper {
    scrollbar-width: thin;
  }

  .tabs-wrapper::-webkit-scrollbar {
    display: block;
  }

  .tabs-view-item,
  .tabs-view-item-active {
    height: 36px;
    line-height: 36px;
    min-height: 36px;
    padding: 0 10px;
    font-size: 12px;
  }

  .tabs-close-item {
    height: 36px;
    line-height: 36px;
    min-height: 36px;
    padding: 0 10px;
    margin-left: 8px;
    flex-shrink: 0;
  }

  .el-icon-close {
    padding: 4px;
  }
}
</style>
