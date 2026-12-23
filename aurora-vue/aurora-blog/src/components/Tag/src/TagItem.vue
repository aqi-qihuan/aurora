<template>
  <div class="tag-chip">
    <router-link
      class="tag-name"
      :to="{ path: '/article-list/' + id, query: { tagName: name } }"
      :style="stylingTag()">
      <em class="tag-hash">#</em>
      {{ name }}
    </router-link>
    <span
      class="tag-count"
      :style="stylingTag()">
      {{ count }}
    </span>
  </div>
</template>

<script lang="ts">
import { defineComponent, toRefs } from 'vue'

export default defineComponent({
  name: 'ObTagItem',
  props: ['id', 'name', 'count', 'size'],
  setup(props) {
    const tagSize = toRefs(props).size
    const stylingTag = () => {
      if (tagSize.value === 'xs') {
        return { fontSize: '0.75rem', lineHeight: '1rem' }
      }
      if (tagSize.value === 'sm') {
        return { fontSize: '0.875rem', lineHeight: '1.25rem' }
      }
      if (tagSize.value === 'lg') {
        return { fontSize: '1.125rem', lineHeight: '1.75rem' }
      }
      if (tagSize.value === 'xl') {
        return { fontSize: '1rem', lineHeight: '1.5rem' }
      }
      if (tagSize.value === '2xl') {
        return { fontSize: '1.5rem', lineHeight: '2rem' }
      }
      return { fontSize: '1rem', lineHeight: '1.5rem' }
    }

    return { stylingTag }
  }
})
</script>

<style lang="scss" scoped>
.tag-chip {
  display: inline-flex;
  align-items: stretch;
  margin: 0;
  cursor: pointer;
  border-radius: var(--radius-control, 10px);
  background: var(--background-primary);
  border: 1px solid var(--card-border);
  overflow: hidden;
  transition: transform 0.2s ease, box-shadow 0.2s ease, border-color 0.2s ease;

  &:hover {
    transform: translateY(-1px);
    border-color: rgba(var(--text-accent-rgb), 0.4);
    box-shadow: var(--card-shadow);
  }

  &:active {
    transform: translateY(0);
  }
}

.tag-name {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 0.3rem 0.7rem;
  background: transparent;
  color: var(--text-normal);
  text-decoration: none;
  transition: color 0.2s ease, background 0.2s ease;
}

.tag-chip:hover .tag-name {
  color: var(--text-accent);
  background: transparent;
}

.tag-hash {
  opacity: 0.55;
  margin-right: 0.15em;
  font-style: normal;
  color: var(--text-accent);
  transition: opacity 0.2s ease;
}

.tag-chip:hover .tag-hash {
  opacity: 1;
}

.tag-count {
  display: flex;
  align-items: center;
  justify-content: center;
  min-width: 26px;
  padding: 0 0.5rem;
  background: var(--accent-soft);
  color: var(--text-accent);
  font-size: 0.75rem !important;
  line-height: 1 !important;
  font-variant-numeric: tabular-nums;
  border-left: 1px solid var(--card-border);
  transition: color 0.2s ease, background 0.2s ease;
}

.tag-chip:hover .tag-count {
  color: var(--text-accent);
  background: rgba(var(--text-accent-rgb), 0.14);
}
</style>
