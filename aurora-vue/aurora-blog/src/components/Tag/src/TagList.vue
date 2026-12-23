<template>
  <div class="tag-list">
    <slot />
  </div>
</template>

<script lang="ts">
import { defineComponent } from 'vue'
export default defineComponent({
  name: 'ObTagList'
})
</script>

<style lang="scss" scoped>
.tag-list {
  display: flex;
  justify-content: flex-start;
  flex-wrap: wrap;
  gap: 8px;
}
</style>
