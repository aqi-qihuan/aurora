<template>
  <div class="portfolio-card group" @click="openRepo">
    <!-- 切角装饰 -->
    <span class="corner corner-tl"></span>
    <span class="corner corner-br"></span>

    <!-- 封面 -->
    <div class="portfolio-cover">
      <img v-if="data.cover" v-lazy="data.cover" :alt="data.name" />
      <div v-else class="cover-fallback" :style="coverStyle">
        <span class="cover-letter">{{ firstLetter }}</span>
        <span class="cover-lang">{{ (data.language || 'CODE').toUpperCase() }}</span>
      </div>
      <!-- 渐变遮罩增强可读性 -->
      <div class="cover-overlay"></div>
      <!-- star 角标 -->
      <span class="star-badge">
        <svg-icon icon-class="star" />
        {{ formatCount(data.stargazersCount) }}
      </span>
      <!-- 语言色条 -->
      <span class="lang-bar" :style="{ background: langColor }"></span>
    </div>

    <!-- 内容区 -->
    <div class="portfolio-content">
      <div class="portfolio-header">
        <span class="header-line"></span>
        <span class="header-label">{{ t('home.project_label') || 'PROJECT' }}</span>
        <span v-if="data.isFeatured === 1" class="featured-tag">
          <svg-icon icon-class="hot" /> {{ t('home.featured') }}
        </span>
      </div>

      <h3 class="portfolio-name">{{ data.name || placeholder.name }}</h3>

      <p class="portfolio-desc">{{ data.description || placeholder.desc }}</p>

      <ul v-if="topics && topics.length > 0" class="portfolio-topics">
        <li v-for="topic in topics.slice(0, 4)" :key="topic"># {{ topic }}</li>
      </ul>
      <ul v-else class="portfolio-topics">
        <li># {{ data.language || 'Code' }}</li>
      </ul>

      <div class="portfolio-divider"></div>

      <div class="portfolio-meta">
        <span class="lang-dot" :style="{ background: langColor }"></span>
        <span class="meta-text">{{ data.language || t('home.unknown_lang') }}</span>
        <span class="meta-divider"></span>
        <svg-icon icon-class="clock" class="meta-icon" />
        <span class="meta-text">{{ relativeTime }}</span>
        <span class="meta-divider"></span>
        <svg-icon icon-class="github" class="meta-icon" />
        <span class="meta-text">{{ formatCount(data.forksCount) }} forks</span>
      </div>

      <div class="portfolio-actions">
        <a :href="data.htmlUrl" target="_blank" rel="noopener" class="btn-primary" @click.stop>
          <svg-icon icon-class="github" />
          {{ t('home.view_repo') }}
        </a>
        <a
          v-if="data.homepage"
          :href="data.homepage"
          target="_blank"
          rel="noopener"
          class="btn-ghost"
          @click.stop>
          <svg-icon icon-class="external" />
          {{ t('home.demo') }}
        </a>
      </div>
    </div>
  </div>
</template>

<script lang="ts">
import { computed, defineComponent, PropType } from 'vue'
import { useI18n } from 'vue-i18n'
import type { PortfolioItem } from './types'

const LANG_COLORS: Record<string, string> = {
  JavaScript: '#f1e05a',
  TypeScript: '#3178c6',
  Go: '#00ADD8',
  Java: '#b07219',
  Vue: '#41b883',
  Python: '#3572A5',
  HTML: '#e34c26',
  CSS: '#563d7c',
  Shell: '#89e051',
  C: '#555555',
  'C++': '#f34b7d',
  Rust: '#dea584',
  PHP: '#4F5D95',
  Ruby: '#701516',
  Kotlin: '#A97BFF',
  Swift: '#F05138',
  Dart: '#00B4AB',
  Lua: '#000080',
  Dockerfile: '#384d54',
  Makefile: '#427819'
}

export default defineComponent({
  name: 'PortfolioCard',
  props: {
    data: {
      type: Object as PropType<Partial<PortfolioItem>>,
      default: () => ({})
    }
  },
  setup(props) {
    const { t } = useI18n()

    const firstLetter = computed(() => {
      const name = props.data?.name || ''
      return name ? name.charAt(0).toUpperCase() : '?'
    })

    const langColor = computed(() => {
      const lang = props.data?.language || ''
      return LANG_COLORS[lang] || '#888888'
    })

    const coverStyle = computed(() => ({
      background: `linear-gradient(135deg, ${langColor.value}18 0%, ${langColor.value}30 100%)`,
      borderColor: langColor.value
    }))

    const topics = computed(() => props.data?.topics || [])

    const relativeTime = computed(() => {
      const t = props.data?.repoUpdatedAt
      if (!t) return ''
      const date = new Date(t)
      if (isNaN(date.getTime())) return ''
      const now = Date.now()
      const diff = now - date.getTime()
      const day = 24 * 3600 * 1000
      const days = Math.floor(diff / day)
      if (days < 1) return 'today'
      if (days < 30) return `${days}d ago`
      if (days < 365) return `${Math.floor(days / 30)}mo ago`
      return `${Math.floor(days / 365)}y ago`
    })

    const formatCount = (n: number | undefined) => {
      if (n === undefined || n === null) return '0'
      if (n >= 1000) return (n / 1000).toFixed(1) + 'k'
      return String(n)
    }

    const openRepo = () => {
      if (props.data?.htmlUrl) {
        window.open(props.data.htmlUrl, '_blank', 'noopener')
      }
    }

    return {
      firstLetter,
      langColor,
      coverStyle,
      topics,
      relativeTime,
      formatCount,
      openRepo,
      t,
      placeholder: {
        name: 'Loading...',
        desc: 'Loading project description...'
      }
    }
  }
})
</script>

<style lang="scss" scoped>
/* 作品卡：跟随全局 Aurora Neon Tech Token，保留渐变点缀与技术细节 */
.portfolio-card {
  position: relative;
  display: flex;
  flex-direction: column;
  border-radius: var(--radius-card);
  overflow: hidden;
  cursor: pointer;
  height: 100%;
  background: var(--glass-bg);
  backdrop-filter: var(--glass-blur);
  -webkit-backdrop-filter: var(--glass-blur);
  border: 1px solid var(--card-border);
  box-shadow: var(--card-shadow);
  transition: transform 0.28s ease, border-color 0.28s ease, box-shadow 0.28s ease;

  &::before {
    content: '';
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    height: 2px;
    background: var(--main-gradient);
    opacity: 0.85;
    z-index: 3;
    pointer-events: none;
  }

  .corner {
    position: absolute;
    width: 9px;
    height: 9px;
    z-index: 3;
    pointer-events: none;
    opacity: 0.7;

    &.corner-tl {
      top: 0;
      left: 0;
      background: var(--text-accent);
      clip-path: polygon(0 0, 100% 0, 0 100%);
    }

    &.corner-br {
      bottom: 0;
      right: 0;
      background: var(--text-accent);
      clip-path: polygon(100% 0, 100% 100%, 0 100%);
    }
  }

  &:hover {
    transform: translateY(-3px);
    border-color: rgba(var(--text-accent-rgb), 0.35);
    box-shadow: var(--card-shadow-hover);

    .corner-tl,
    .corner-br {
      background: var(--text-accent);
      opacity: 1;
    }

    .portfolio-cover img {
      transform: scale(1.05);
    }
    .cover-fallback {
      transform: scale(1.03);
    }
    .lang-bar {
      height: 4px;
    }
    .portfolio-name {
      color: var(--text-accent);
    }
  }
}

.portfolio-cover {
  position: relative;
  width: 100%;
  height: 170px;
  overflow: hidden;
  flex-shrink: 0;
  background: var(--background-secondary-alt);

  img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    transition: transform 0.5s ease;
  }

  .cover-fallback {
    width: 100%;
    height: 100%;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 8px;
    transition: transform 0.5s ease;

    .cover-letter {
      font-size: 48px;
      font-weight: 700;
      font-family: var(--font-heading);
      color: #fff;
      line-height: 1;
      text-shadow: 0 2px 12px rgba(0, 0, 0, 0.25);
    }

    .cover-lang {
      font-size: 12px;
      letter-spacing: 0.14em;
      color: rgba(255, 255, 255, 0.85);
      font-family: var(--font-mono);
    }
  }

  .cover-overlay {
    position: absolute;
    inset: 0;
    background: linear-gradient(to bottom, rgba(10, 14, 26, 0) 50%, rgba(10, 14, 26, 0.32) 100%);
    pointer-events: none;
  }

  .star-badge {
    position: absolute;
    top: 10px;
    right: 10px;
    padding: 3px 9px;
    background: rgba(15, 23, 42, 0.72);
    border: 1px solid rgba(255, 255, 255, 0.14);
    border-radius: 9999px;
    color: #f8fafc;
    font-size: 12px;
    line-height: 1.4;
    font-weight: 500;
    display: flex;
    align-items: center;
    gap: 4px;
    backdrop-filter: blur(6px);
    font-variant-numeric: tabular-nums;

    svg {
      width: 12px;
      height: 12px;
      color: #fbbf24;
    }
  }

  .lang-bar {
    position: absolute;
    bottom: 0;
    left: 0;
    right: 0;
    height: 3px;
    transition: height 0.25s ease;
  }
}

.portfolio-content {
  flex: 1;
  padding: 18px 20px 20px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.portfolio-header {
  display: flex;
  align-items: center;
  gap: 8px;

  .header-line {
    width: 16px;
    height: 2px;
    border-radius: 2px;
    background: var(--text-accent);
    flex-shrink: 0;
  }

  .header-label {
    font-size: 12px;
    letter-spacing: 0.08em;
    color: var(--text-accent);
    font-weight: 500;
    font-family: var(--font-mono);
    text-transform: uppercase;
  }

  .featured-tag {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    padding: 2px 8px;
    background: var(--accent-soft);
    border: 1px solid rgba(var(--text-accent-rgb), 0.22);
    color: var(--text-accent);
    font-size: 12px;
    line-height: 1.4;
    font-weight: 500;
    border-radius: 9999px;
    margin-left: auto;

    svg {
      width: 11px;
      height: 11px;
    }
  }
}

.portfolio-name {
  font-family: var(--font-heading);
  font-size: 18px;
  font-weight: 600;
  color: var(--text-bright);
  margin: 0;
  letter-spacing: var(--font-spacing-heading);
  line-height: 1.35;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  transition: color 0.2s ease;
}

.portfolio-desc {
  font-size: 13px;
  line-height: 1.65;
  color: var(--text-dim);
  margin: 0;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  min-height: 43px;
  overflow-wrap: break-word;
  word-break: normal;
}

.portfolio-topics {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin: 0;
  padding: 0;
  list-style: none;

  li {
    font-size: 12px;
    color: var(--text-accent);
    padding: 2px 8px;
    background: var(--accent-soft);
    border: 1px solid transparent;
    border-radius: 6px;
    font-family: var(--font-mono);
  }
}

.portfolio-divider {
  height: 1px;
  background: var(--card-border);
  margin: 2px 0;
}

.portfolio-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px 8px;
  font-size: 12px;
  color: var(--text-dim);

  .lang-dot {
    display: inline-block;
    width: 8px;
    height: 8px;
    border-radius: 50%;
    flex-shrink: 0;
  }

  .meta-text {
    color: var(--text-dim);
  }

  .meta-divider {
    width: 1px;
    height: 10px;
    background: var(--card-border);
  }

  .meta-icon {
    width: 13px;
    height: 13px;
    color: var(--text-faint);
  }
}

.portfolio-actions {
  display: flex;
  gap: 10px;
  margin-top: auto;
  padding-top: 10px;

  a {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 6px;
    min-height: 38px;
    box-sizing: border-box;
    padding: 8px 14px;
    border-radius: var(--radius-control);
    font-size: 13px;
    font-weight: 500;
    text-decoration: none;
    transition: background-color 0.2s ease, border-color 0.2s ease, color 0.2s ease, box-shadow 0.2s ease;

    &:hover {
      opacity: 1;
    }

    svg {
      width: 14px;
      height: 14px;
    }
  }

  .btn-primary {
    flex: 1;
    background: var(--text-accent);
    color: var(--accent-contrast, #ffffff);
    border: 1px solid transparent;

    &:hover {
      background: var(--text-a-hover);
      box-shadow: var(--accent-glow);
      color: var(--accent-contrast, #ffffff);
    }
  }

  .btn-ghost {
    flex: 1;
    background: transparent;
    color: var(--text-dim);
    border: 1px solid var(--card-border);

    &:hover {
      border-color: rgba(var(--text-accent-rgb), 0.4);
      color: var(--text-accent);
      background: var(--accent-soft);
    }
  }
}

/* 浅色主题卡片底色微调（保留 scoped 选择器，严禁裸 :global 泄漏） */
.theme-light .portfolio-card {
  background: var(--glass-bg);
  border-color: var(--card-border);
  box-shadow: var(--card-shadow);

  .portfolio-cover {
    background: var(--background-secondary-alt);
  }
}
</style>
