<template>
  <div class="toggler" @click="changeStatus">
    <div class="toggle-track"></div>
    <div
      class="slider"
      :style="{
        transform: toggleStyle.transform,
        backgroundColor: toggleStyle.background
      }">
      <slot />
    </div>
  </div>
</template>

<script lang="ts">
import { defineComponent, onMounted, reactive, toRefs } from 'vue'

export default defineComponent({
  name: 'ObToggle',
  props: ['status'],
  emits: ['changeStatus'],
  setup(props, { emit }) {
    let { status } = toRefs(props)
    onMounted(() => {
      changeTransform()
    })
    let toggleStyle = reactive({
      transform: '',
      background: 'var(--text-dim)'
    })
    let toggleStatus = status.value
    const changeStatus = () => {
      toggleStatus = !toggleStatus
      changeTransform()
      emit('changeStatus', toggleStatus)
    }
    const changeTransform = () => {
      const transform = toggleStatus ? '18px' : '0'
      toggleStyle.transform = `translateX(${transform})`
      const backgroundColor = toggleStatus ? 'var(--text-accent)' : 'var(--text-dim)'
      toggleStyle.background = backgroundColor
    }
    return {
      toggleStyle,
      changeStatus
    }
  }
})
</script>

<style lang="scss" scoped>
.toggler {
  @apply relative;
  width: 40px;
  height: 22px;
  background-color: var(--accent-soft);
  border-radius: 9999px;
  border: 1px solid var(--card-border);
  box-sizing: border-box;
  transition: background-color 200ms ease, border-color 200ms ease;
}
.slider {
  top: 2px;
  left: 2px;
  width: 16px;
  height: 16px;
  border-radius: 50%;
  box-sizing: border-box;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--accent-contrast, #ffffff);
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.2);
  transition: transform 200ms ease, background-color 200ms ease;
  @apply absolute;
}
</style>
