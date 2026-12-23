<template>
  <div class="sidebar-box">
    <SubTitle :title="'titles.recent_comment'" icon="quote" />
    <ul>
      <template v-if="comments.length > 0">
        <li
          class="comment-item px-3 py-2.5 mb-2 rounded-xl flex flex-row items-center"
          v-for="comment in comments"
          :key="comment.id">
          <div class="flex-shrink-0 mr-2">
            <div class="avatar-ring rounded-full overflow-hidden w-9 h-9">
              <template v-if="comment.avatar != null">
                <img class="avatar-img" :src="comment.avatar" alt="" />
              </template>
              <template v-else>
                <img class="avatar-img" :src="default" alt="" />
              </template>
            </div>
          </div>
          <div class="flex-1 text-xs comment">
            <div class="text-xs">
              <span class="text-ob pr-2">
                {{ comment.nickname }}
              </span>
              <p class="text-ob-dim">{{ comment.createTime }}</p>
            </div>
            <div class="text-xs text-ob-bright commentContent">
              {{ comment.commentContent }}
            </div>
          </div>
        </li>
      </template>
    </ul>
  </div>
</template>

<script lang="ts">
import { defineComponent, onMounted, toRef } from 'vue'
import { SubTitle } from '@/components/Title'
import { useCommentStore } from '@/stores/comment'
import { useI18n } from 'vue-i18n'
import api from '@/api/api'

export default defineComponent({
  name: 'RecentComment',
  components: { SubTitle },
  setup() {
    const commentStore = useCommentStore()
    const { t } = useI18n()
    onMounted(() => {
      initRecentComment()
    })
    const initRecentComment = () => {
      api.getTopSixComments().then(({ data }) => {
        // 添加安全检查
        if (!data || !data.data) {
          console.warn('评论数据为空:', data)
          commentStore.recentComment = []
          return
        }
        
        if (data.data.length === 0) {
          commentStore.recentComment = []
          return
        }
        
        data.data.forEach((itme: any) => {
          itme.createTime = formatTime(itme.createTime)
        })
        commentStore.recentComment = data.data
      })
    }
    const formatTime = (time: any): any => {
      let date = new Date(time)
      let year = date.getFullYear()
      let month = date.getMonth() + 1
      let day = date.getDate()
      return year + '-' + month + '-' + day
    }
    return {
      comments: toRef(commentStore.$state, 'recentComment'),
      default: 'https://static.aqi125.cn/aurora/config/0af1901da1e64dfb99bb61db21e716c4.jpeg',
      t
    }
  }
})
</script>

<style lang="scss" scoped>
.comment {
  width: 100%;
  min-width: 0;
}
.comment-item {
  background: var(--background-primary);
  border: 1px solid var(--card-border);
  transition: background-color 0.2s ease, border-color 0.2s ease;
  &:hover {
    background: var(--accent-soft);
    border-color: rgba(var(--text-accent-rgb), 0.25);
  }
}
.avatar-ring {
  box-shadow: 0 0 0 1px var(--card-border);
}
.commentContent {
  overflow: hidden;
  text-overflow: ellipsis;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
}
.avatar-img {
  transition-property: transform;
  transition-timing-function: cubic-bezier(0.4, 0, 0.2, 1);
  transition-duration: 800ms;
  transform: rotate(-360deg);
}
.avatar-img:hover {
  transform: rotate(360deg);
}
</style>
