<template>
  <div id="footer" class="relative w-full" :style="gradientBackground">
    <span class="footer-shell flex justify-center">
      <div class="text-sm text-ob-dim w-full py-8 px-6 mx-auto flex flex-col lg:flex-row justify-between items-center gap-6 max-w-screen-2xl">
        <div class="flex flex-col lg:flex-row gap-3 lg:gap-10 items-center text-center lg:text-left mx-auto">
          <ul class="flex flex-col gap-1.5 items-center lg:items-start">
            <li class="flex flex-row mx-auto">
              Copyright © 2022 - {{ currentYear }}
              <b class="font-semibold">&nbsp;{{ websiteConfig.author }}</b>
            </li>
            <li v-if="websiteConfig.gonganBeianNumber != '' && websiteConfig.gonganBeianNumber != undefined" class="flex flex-row mx-auto">
              <a class="beian-link" href="http://www.beian.gov.cn/portal/registerSystemInfo?recordcode=41072802000219" target="_blank">
                <img src="https://ws.aqi125.cn/aurora/config/gongan-beian-icon.png" style="float:left;"/> &nbsp;
                <b class="font-semibold "> {{ websiteConfig.gonganBeianNumber }} </b>
              </a>
            </li>
            <li v-if="websiteConfig.beianNumber != '' && websiteConfig.beianNumber != undefined" class="flex flex-row mx-auto">
              <a class="beian-link" href="https://beian.miit.gov.cn/" target="_blank">
                <b class="font-semibold "> {{ websiteConfig.beianNumber }} </b>
              </a>
            </li>
          </ul>
        </div>
      </div>
    </span>
  </div>
</template>

<script lang="ts">
import { computed, defineComponent } from 'vue'
import { useAppStore } from '@/stores/app'
import { useI18n } from 'vue-i18n'

export default defineComponent({
  name: 'Footer',
  setup() {
    const appStore = useAppStore()
    const { t } = useI18n()
    return {
      avatarClass: computed(() => {
        return {
          'footer-avatar': true,
          [appStore.themeConfig.profile_shape]: true
        }
      }),
      gradientText: computed(() => appStore.themeConfig.background_gradient_style),
      gradientBackground: computed(() => {
        return { background: appStore.themeConfig.header_gradient_css }
      }),
      currentYear: computed(() => new Date().getUTCFullYear()),
      websiteConfig: computed(() => appStore.websiteConfig),
      t
    }
  }
})
</script>

<style lang="scss" scoped>
.footer-shell {
  background: var(--background-primary);
  border-top: 1px solid var(--card-border);
  color: var(--text-dim);
}
.beian-link {
  display: inline-flex;
  align-items: center;
  min-height: 34px;
  color: var(--text-dim);
  transition: color 0.2s ease;
  touch-action: manipulation;
  -webkit-tap-highlight-color: transparent;
  &:hover {
    color: var(--text-accent);
  }
}
.beian-link img {
  margin-right: 6px;
}
@media (max-width: 768px) {
  .beian-link {
    min-height: 40px;
  }
}
</style>
