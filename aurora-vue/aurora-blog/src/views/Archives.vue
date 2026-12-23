<template>
  <div class="flex flex-col">
    <div class="post-header">
      <Breadcrumb :current="t('menu.archives')" />
      <h1 class="post-title text-white uppercase">{{ t('menu.archives') }}</h1>
    </div>
    <div class="inner-page-base bg-ob-deep-800 block p-5 md:p-8 lg:px-12 lg:py-12 min-h-[60vh]">
      <ul class="timeline timeline-centered">
        <template
          v-for="archive in archives"
          :key="archive.time ? t(`settings.months[${archive.time.split('-')[1]}]`) + '-' + archive.time.split('-')[0] : ''">
          <li class="timeline-item period">
            <div class="timeline-info"></div>
            <div class="timeline-marker"></div>
            <div class="timeline-content">
              <h2 class="timeline-title" v-if="archive.time">
                {{ t(`settings.months[${archive.time.split('-')[1] - 1}]`) }}&nbsp{{ archive.time.split('-')[0] }}
              </h2>
            </div>
          </li>
          <li class="timeline-item" v-for="article in archive.articles" :key="article.id">
            <div class="timeline-info">
              <span>
                {{ t(`settings.months[${new Date(article.createTime).getMonth()}]`) }}
                {{ new Date(article.createTime).getDate() }}, {{ new Date(article.createTime).getFullYear() }}
              </span>
            </div>
            <div class="timeline-marker"></div>
            <div class="timeline-content">
              <h3 class="timeline-title article-title" @click="toArticle(article)">
                <span>{{ article.articleTitle }}</span>
                <svg-icon v-if="article.status == 2" icon-class="lock" class="lock-svg" />
              </h3>
              <p class="article-desc">
                {{ article.articleContent }}
              </p>
            </div>
          </li>
        </template>
      </ul>
      <Paginator
        :pageSize="pagination.size"
        :pageTotal="pagination.total"
        :page="pagination.current"
        @pageChange="pageChangeHandler" />
    </div>
  </div>
</template>

<script lang="ts">
import { useArticleStore } from '@/stores/article'
import { useCommonStore } from '@/stores/common'
import { useUserStore } from '@/stores/user'
import { defineComponent, onMounted, onUnmounted, reactive, toRef, getCurrentInstance } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import Breadcrumb from '@/components/Breadcrumb.vue'
import Paginator from '@/components/Paginator.vue'
import api from '@/api/api'
import markdownToHtml from '@/utils/markdown'
import emitter from '@/utils/mitt'

export default defineComponent({
  name: 'Archives',
  components: { Breadcrumb, Paginator },
  setup() {
    const proxy: any = getCurrentInstance()?.appContext.config.globalProperties
    const articleStore = useArticleStore()
    const commonStore = useCommonStore()
    const userStore = useUserStore()
    const router = useRouter()
    const { t } = useI18n()
    const pagination = reactive({
      current: 1,
      total: 0,
      size: 12
    })
    onMounted(() => {
      toPageTop()
      fetchArchives()
    })
    onUnmounted(() => {
      commonStore.resetHeaderImage()
    })
    const fetchArchives = () => {
      articleStore.archives = []
      api
        .getAllArchives({
          current: pagination.current,
          size: pagination.size
        })
        .then(({ data }) => {
          data.data.records.forEach((item: any) => {
            item.articles.forEach((article: any) => {
              article.articleContent = markdownToHtml(article.articleContent)
                .replace(/<\/?[^>]*>/g, '')
                .replace(/[|]*\n/, '')
                .replace(/&nbsp;/gi, '')
            })
          })
          articleStore.archives = data.data.records
          pagination.total = data.data.count
        })
    }
    const pageChangeHandler = (current: number) => {
      pagination.current = current
      toPageTop()
      fetchArchives()
    }
    const toPageTop = () => {
      window.scrollTo({
        top: 0
      })
    }
    const toArticle = (article: any) => {
      let isAccess = false
      userStore.accessArticles.forEach((item: any) => {
        if (item == article.id) {
          isAccess = true
        }
      })
      if (article.status === 2 && isAccess === false) {
        if (userStore.userInfo === '') {
          proxy.$notify({
            title: 'Warning',
            message: '该文章受密码保护,请登录后访问',
            type: 'warning'
          })
        } else {
          emitter.emit('changeArticlePasswordDialogVisible', String(article.id))
        }
      } else {
        router.push({ path: '/articles/' + article.id })
      }
    }
    return {
      pageChangeHandler,
      toArticle,
      pagination,
      archives: toRef(articleStore.$state, 'archives'),
      t
    }
  }
})
</script>

<style lang="scss" scoped>
.archives-container {
  transition: box-shadow 0.3s ease;
}

.timeline {
  position: relative;
  z-index: 2;
  line-height: 1.4em;
  list-style: none;
  margin: 0;
  padding: 0;
  width: 100%;

  h1,
  h2,
  h3,
  h4,
  h5,
  h6 {
    margin-top: 0;
  }
}

.timeline-item {
  padding-left: 40px;
  position: relative;
  &:last-child {
    padding-bottom: 0;
  }
}

.timeline-info {
  color: var(--text-accent);
  font-size: 13px;
  font-weight: 400;
  letter-spacing: 0.04em;
  margin: 0 0 0.5em 0;
  text-transform: none;
  white-space: nowrap;
  transition: color 0.2s ease;
}

.timeline-marker {
  position: absolute;
  top: 0;
  bottom: 0;
  left: 0;
  width: 15px;
  &:before {
    background: var(--text-accent);
    border: 3px solid transparent;
    border-radius: 100%;
    content: '';
    display: block;
    height: 15px;
    position: absolute;
    top: 4px;
    left: 0;
    width: 15px;
    transition: background 0.25s cubic-bezier(0.22, 1, 0.36, 1),
                border 0.25s cubic-bezier(0.22, 1, 0.36, 1),
                transform 0.25s cubic-bezier(0.22, 1, 0.36, 1);
  }
  &:after {
    content: '';
    width: 3px;
    background: linear-gradient(to bottom, var(--text-accent), var(--text-dim));
    display: block;
    position: absolute;
    top: 24px;
    bottom: 0;
    left: 6px;
    opacity: 0.35;
  }
  .timeline-item:last-child &:after {
    content: none;
  }
}
.timeline-item:not(.period):hover .timeline-marker:before {
  background: transparent;
  border: 3px solid var(--text-accent);
  transform: scale(1.2);
}

.timeline-content {
  padding-bottom: 32px;
  p {
    overflow: hidden;
    text-overflow: ellipsis;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    -webkit-box-orient: vertical;
    word-wrap: break-word;
    overflow-wrap: break-word; word-break: normal;
  }
}

.timeline-title {
  @apply text-ob-bright relative;
  font-family: var(--font-heading);
  font-weight: 600;
  transition: color 0.2s ease;
}

.period .timeline-title {
  @apply pb-2.5 mb-4 text-xl;
  &:after {
    @apply absolute bottom-0 rounded-full;
    content: '';
    left: 0;
    height: 3px;
    width: 2.5rem;
    background: var(--main-gradient);
  }
}

.article-title {
  font-size: 16px;
  font-weight: 500;
  line-height: 1.6;
  cursor: pointer;

  &:hover {
    color: var(--text-accent);
  }
}

.period {
  padding: 0;
  .timeline-info {
    display: none;
  }
  .timeline-marker {
    &:before {
      background: transparent;
      content: '';
      width: 15px;
      height: auto;
      border: none;
      border-radius: 0;
      top: 0;
      bottom: 30px;
      position: absolute;
      border-top: 3px solid var(--text-accent);
      border-bottom: 3px solid var(--text-accent);
      opacity: 0.5;
    }
    &:after {
      content: '';
      height: 32px;
      top: auto;
    }
  }
  .timeline-content {
    padding: 40px 0 70px;
  }
  .timeline-title {
    margin: 0;
    &:after {
      content: none;
    }
  }
}

.period-title {
  letter-spacing: 0.06em;
}

.article-title {
  cursor: pointer;
  span {
    transition: color 0.2s ease;
  }
  &:hover span {
    color: var(--text-accent);
  }
}

.article-desc {
  color: var(--text-dim);
  font-size: 13px;
  line-height: 1.6;
  margin-top: 4px;
}

.lock-svg {
  margin-left: 6px;
  font-size: 14px;
  opacity: 0.6;
  transition: opacity 0.2s ease, transform 0.2s ease;
}
.article-title:hover .lock-svg {
  opacity: 1;
  transform: scale(1.15);
}

.timeline-split {
  @media (min-width: 768px) {
    .timeline {
      display: table;
    }
    .timeline-item {
      display: table-row;
      padding: 0;
    }
    .timeline-info,
    .timeline-marker,
    .timeline-content,
    .period .timeline-info {
      display: table-cell;
      vertical-align: top;
    }
    .timeline-marker {
      position: relative;
    }
    .timeline-content {
      padding-left: 30px;
    }
    .timeline-info {
      padding-right: 30px;
    }
    .period .timeline-title {
      position: relative;
      left: -45px;
    }
  }
}

.timeline-centered {
  @extend .timeline-split;
  @media (min-width: 992px) {
    &,
    .timeline-item,
    .timeline-info,
    .timeline-marker,
    .timeline-content {
      display: block;
      margin: 0;
      padding: 0;
    }
    .timeline-item {
      padding-bottom: 40px;
      overflow: hidden;
    }
    .timeline-marker {
      position: absolute;
      left: 50%;
      margin-left: -7.5px;
    }
    .timeline-info,
    .timeline-content {
      width: 50%;
    }
    > .timeline-item:nth-child(odd) .timeline-info {
      float: left;
      text-align: right;
      padding-right: 30px;
    }
    > .timeline-item:nth-child(odd) .timeline-content {
      float: right;
      text-align: left;
      padding-left: 30px;
      .timeline-title {
        &:after {
          left: 0;
          right: initial;
        }
      }
    }
    > .timeline-item:nth-child(even) .timeline-info {
      float: right;
      text-align: left;
      padding-left: 30px;
    }
    > .timeline-item:nth-child(even) .timeline-content {
      float: left;
      text-align: right;
      padding-right: 30px;
      .timeline-title {
        &:after {
          right: 0;
          left: initial;
        }
      }
    }
    > .timeline-item.period .timeline-content {
      float: none;
      padding: 0;
      width: 100%;
      text-align: center;
    }
    .timeline-item.period {
      padding: 50px 0 90px;
    }
    .period .timeline-marker:after {
      height: 30px;
      bottom: 0;
      top: auto;
    }
    .period .timeline-title {
      left: auto;
    }
  }
}

.archive-fade-enter-active {
  transition: all 0.4s cubic-bezier(0.22, 1, 0.36, 1);
}
.archive-fade-enter-from {
  opacity: 0;
  transform: translateY(12px);
}
.archive-fade-leave-active {
  transition: all 0.25s ease;
  position: absolute;
  width: 100%;
}
.archive-fade-leave-to {
  opacity: 0;
  transform: translateY(-8px);
}
.archive-fade-move {
  transition: transform 0.35s ease;
}
</style>
