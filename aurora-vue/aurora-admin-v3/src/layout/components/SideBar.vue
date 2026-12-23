<template>
  <div class="sidebar-container" :class="{ 'is-collapsed': appStore.collapse }">
    <div class="sidebar-header">
      <div class="logo">
        <el-icon :size="24"><Platform /></el-icon>
        <span>Aurora Admin</span>
      </div>
      <button class="mobile-close-btn" type="button" aria-label="关闭侧边栏" @click="emit('menu-clicked')">
        <el-icon :size="18"><Close /></el-icon>
      </button>
    </div>
    <el-menu
      class="side-nav-bar"
      router
      :collapse="appStore.collapse"
      :default-active="route.path"
      :collapse-transition="false"
      background-color="transparent"
      text-color="var(--text-primary)"
      active-text-color="var(--primary)"
      @select="handleMenuSelect"
      :default-openeds="defaultOpeneds"
      :key="menuKey">
      <template v-for="routeItem of userStore.userMenus" :key="routeItem.path">
        <template v-if="routeItem.name && routeItem.children && !routeItem.hidden">
          <el-sub-menu :index="routeItem.path" popper-class="sidebar-popper">
            <template #title>
              <el-icon class="menu-icon">
                <component :is="getIcon(routeItem.icon)" />
              </el-icon>
              <span>{{ routeItem.name }}</span>
            </template>
            <template v-for="item in routeItem.children" :key="item.path || item.name">
              <el-menu-item v-if="!item.hidden" :index="item.path">
                <el-icon class="menu-icon">
                  <component :is="getIcon(item.icon)" />
                </el-icon>
                <span>{{ item.name }}</span>
              </el-menu-item>
            </template>
          </el-sub-menu>
        </template>
        <template v-else-if="!routeItem.hidden && routeItem.children">
          <el-menu-item :index="routeItem.path" :key="routeItem.path">
            <el-icon class="menu-icon">
              <component :is="getIcon(routeItem.children[0].icon)" />
            </el-icon>
            <span>{{ routeItem.children[0].name }}</span>
          </el-menu-item>
        </template>
      </template>
    </el-menu>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
import { useRoute } from 'vue-router'
import { useUserStore } from '@/stores/user'
import { useAppStore } from '@/stores/app'
import { Platform, House, Document, User, Setting, ChatDotRound, Picture, Timer, Folder, Collection, Close } from '@element-plus/icons-vue'

const emit = defineEmits(['menu-clicked'])
const route = useRoute()
const userStore = useUserStore()
const appStore = useAppStore()

const defaultOpeneds = ref([])

// 菜单 key，当 userMenus 变化时强制 el-menu 重新渲染
const menuKey = computed(() => userStore.userMenus.length)

const iconMap = {
  'el-icon-s-platform': Platform,
  'el-icon-s-home': House,
  'el-icon-document': Document,
  'el-icon-user': User,
  'el-icon-setting': Setting,
  'el-icon-chat-dot-round': ChatDotRound,
  'el-icon-picture': Picture,
  'el-icon-timer': Timer,
  'el-icon-folder': Folder,
  'el-icon-collection': Collection,
  'el-icon-house': House,
  'el-icon-s-home': House,
  'el-icon-s-tools': Setting,
  'el-icon-s-goods': Collection,
  'el-icon-s-order': Document,
  'el-icon-s-management': Folder,
  'el-icon-s-custom': User,
  'el-icon-s-operation': Setting,
  'el-icon-s-marketing': ChatDotRound,
  'el-icon-s-data': Document,
  'el-icon-menu': Document
}

const getIcon = (iconName) => {
  return iconMap[iconName] || Document
}

const handleMenuSelect = () => {
  // 移动端点击菜单项后关闭侧边栏（与 CSS 的 max-width: 768px 保持一致）
  if (window.innerWidth <= 768) {
    setTimeout(() => {
      emit('menu-clicked')
    }, 100)
  }
}
</script>

<style scoped>
/* ===== 侧边栏 ===== */
.sidebar-container {
  position: fixed;
  top: 0;
  left: 0;
  bottom: 0;
  width: 210px;
  background: var(--bg-base);
  border-right: 1px solid var(--border-light);
  box-shadow: none;
  transition: width 0.3s cubic-bezier(0.16, 1, 0.3, 1), background-color 0.3s ease, border-color 0.3s ease;
  z-index: 1001;
  overflow-x: hidden;
  overflow-y: auto;
}

[data-theme="dark"] .sidebar-container {
  border-right: 1px solid var(--border-light);
  box-shadow: 2px 0 16px rgba(0, 0, 0, 0.18);
}

.sidebar-container.is-collapsed {
  width: 64px;
}

/* ===== Logo 区域（与顶栏 56px 高度对齐） ===== */
.sidebar-header {
  height: 56px;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 0;
  border-bottom: 1px solid var(--border-light);
  background: var(--bg-base);
  position: relative;
  overflow: hidden;
  transition: background-color 0.25s ease, border-color 0.25s ease;
}

.sidebar-header::after {
  content: '';
  position: absolute;
  bottom: -1px;
  left: 12%;
  right: 12%;
  height: 1px;
  background: linear-gradient(90deg, transparent, var(--border-glow), transparent);
  pointer-events: none;
}

.sidebar-container:not(.is-collapsed) .sidebar-header {
  justify-content: flex-start;
  padding: 0 16px;
}

.sidebar-container:not(.is-collapsed) .logo {
  gap: 10px;
}

.logo {
  display: flex;
  align-items: center;
  color: var(--text-primary);
  font-size: 17px;
  font-weight: 700;
  letter-spacing: 0.01em;
  transition: opacity 0.2s ease;
  width: 100%;
  position: relative;
}

.logo .el-icon {
  flex-shrink: 0;
  width: 32px;
  height: 32px;
  border-radius: 8px;
  background: var(--gradient-primary);
  color: #FFFFFF !important;
  font-size: 18px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  box-shadow: 0 2px 8px rgba(59, 130, 246, 0.2);
}

.logo span {
  white-space: nowrap;
  transition: opacity 0.2s ease, width 0.2s ease;
  overflow: hidden;
  color: var(--text-primary);
  font-family: var(--font-sans);
}

.sidebar-container.is-collapsed .logo span {
  opacity: 0;
  width: 0;
}

/* ===== 菜单样式 ===== */
.side-nav-bar:not(.el-menu--collapse) {
  width: 210px;
  border: none;
}

.side-nav-bar {
  border: none;
  padding: 10px;
  background: transparent;
  --el-menu-bg-color: transparent;
  --el-menu-text-color: var(--text-secondary);
  --el-menu-active-color: var(--primary);
  --el-menu-hover-bg-color: var(--primary-light);
}

.side-nav-bar .menu-icon {
  margin-right: 10px;
  font-size: 17px;
  color: var(--text-secondary);
  transition: color 0.2s ease;
}

:deep(.el-menu-item),
:deep(.el-sub-menu__title) {
  border-radius: 8px;
  margin: 3px 0;
  border: 1px solid transparent;
  height: 44px;
  line-height: 44px;
  transition: background-color 0.2s ease, color 0.2s ease, border-color 0.2s ease;
  -webkit-tap-highlight-color: transparent;
  cursor: pointer;
  color: var(--text-secondary);
  font-size: 14px;
}

:deep(.el-menu-item:hover),
:deep(.el-sub-menu__title:hover) {
  background-color: var(--primary-light) !important;
  color: var(--text-primary);
}

:deep(.el-menu-item:hover) .menu-icon,
:deep(.el-sub-menu__title:hover) .menu-icon {
  color: var(--primary);
}

:deep(.el-menu-item.is-active) {
  background: var(--primary-light) !important;
  color: var(--primary);
  font-weight: 600;
  border-color: var(--border-glow);
  box-shadow: none;
  position: relative;
}

:deep(.el-menu-item.is-active)::before {
  content: '';
  position: absolute;
  left: -1px;
  top: 50%;
  transform: translateY(-50%);
  width: 3px;
  height: 20px;
  background: var(--primary);
  border-radius: 0 3px 3px 0;
}

:deep(.el-menu-item.is-active) .menu-icon {
  color: var(--primary);
}

:deep(.el-sub-menu.is-active > .el-sub-menu__title) {
  color: var(--primary);
  border-bottom-color: transparent;
}

:deep(.el-sub-menu.is-active .el-sub-menu__title) {
  border-bottom-color: transparent;
}

:deep(.el-sub-menu.is-active > .el-sub-menu__title) .menu-icon {
  color: var(--primary);
}

:deep(.el-sub-menu .el-menu-item) {
  min-width: 0;
  padding-left: 48px !important;
}

/* ===== 折叠状态 ===== */
.side-nav-bar.el-menu--collapse {
  width: 64px;
}

.side-nav-bar.el-menu--collapse :deep(.el-menu-item),
.side-nav-bar.el-menu--collapse :deep(.el-sub-menu__title) {
  padding: 0;
  justify-content: center;
}

.side-nav-bar.el-menu--collapse :deep(.el-menu-item) .menu-icon,
.side-nav-bar.el-menu--collapse :deep(.el-sub-menu__title) .menu-icon {
  margin-right: 0;
}

.side-nav-bar.el-menu--collapse :deep(.el-menu-item) span,
.side-nav-bar.el-menu--collapse :deep(.el-sub-menu__title) span {
  display: none;
}

*::-webkit-scrollbar {
  width: 5px;
  height: 5px;
}

*::-webkit-scrollbar-thumb {
  border-radius: 3px;
  background-color: var(--border-default);
  transition: background-color 0.15s ease;
}

*::-webkit-scrollbar-thumb:hover {
  background-color: var(--primary);
}

/* 移动端抽屉关闭按钮（桌面隐藏） */
.mobile-close-btn {
  display: none;
  align-items: center;
  justify-content: center;
  width: 44px;
  height: 44px;
  margin-right: 4px;
  flex-shrink: 0;
  border: none;
  border-radius: 10px;
  background: transparent;
  color: var(--text-secondary);
  cursor: pointer;
  transition: background-color 0.2s ease, color 0.2s ease;
}

.mobile-close-btn:hover {
  background: var(--primary-light);
  color: var(--primary);
}

@media (max-width: 768px) {
  .sidebar-container {
    transform: translateX(-100%);
    width: 280px !important;
    max-width: 85vw;
    transition: transform 0.3s cubic-bezier(0.4, 0, 0.2, 1), background-color 0.3s ease, border-color 0.3s ease;
  }

  .sidebar-container.mobile-visible {
    transform: translateX(0);
  }

  .sidebar-container.is-collapsed {
    width: 280px !important;
  }

  .sidebar-header {
    height: 56px;
    justify-content: flex-start;
    padding: 0 8px 0 16px;
  }

  .logo {
    font-size: 16px;
    flex: 1;
    min-width: 0;
  }

  .logo .el-icon {
    width: 32px;
    height: 32px;
  }

  .mobile-close-btn {
    display: inline-flex;
  }

  .side-nav-bar {
    padding: 10px 8px;
  }

  :deep(.el-menu-item),
  :deep(.el-sub-menu__title) {
    height: 46px;
    line-height: 46px;
  }

  .side-nav-bar:not(.el-menu--collapse) {
    width: 100%;
  }

  .sidebar-container.is-collapsed .logo span {
    opacity: 1;
    width: auto;
  }

  .sidebar-container.is-collapsed .side-nav-bar .el-menu-item span,
  .sidebar-container.is-collapsed .side-nav-bar .el-sub-menu__title span {
    display: inline !important;
  }
}
</style>

<style>
.sidebar-popper {
  background: var(--bg-elevated) !important;
  border: 1px solid var(--border-light) !important;
  border-radius: 12px !important;
  box-shadow: var(--shadow-lg) !important;
  padding: 6px !important;
}

.sidebar-popper.el-menu--popup {
  min-width: 160px;
}

.sidebar-popper .el-menu-item {
  border-radius: 8px;
  height: 40px;
  line-height: 40px;
  margin: 2px 0;
  border: 1px solid transparent;
  color: var(--text-secondary);
  transition: background-color 0.2s ease, color 0.2s ease;
}

.sidebar-popper .el-menu-item:hover {
  background-color: var(--primary-light) !important;
  color: var(--primary) !important;
}

.sidebar-popper .el-menu-item.is-active {
  background: var(--primary-light) !important;
  color: var(--primary) !important;
  font-weight: 600;
  border-color: var(--border-glow);
}

@media (max-width: 768px) {
  .sidebar-popper.el-menu--popup {
    min-width: 140px;
  }

  .sidebar-popper .el-menu-item {
    height: 38px;
    line-height: 38px;
    font-size: 13px;
  }
}
</style>
