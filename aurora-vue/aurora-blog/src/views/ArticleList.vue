<template>
  <div class="flex flex-col">
    <div class="post-header">
      <h1 class="post-title text-white uppercase">{{ tagName }}</h1>
    </div>
    <div class="inner-page-base bg-ob-deep-800 block p-5 md:p-8 lg:px-12 lg:py-12 min-h-[60vh]">
      <ul class="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-5 lg:gap-6">
        <template v-if="haveArticles === true">
          <li v-for="article in articles" :key="article.id">
            <ArticleCard class="tag-article" :data="article" />
          </li>
        </template>
        <template v-else>
          <li v-for="n in 12" :key="n">
            <ArticleCard :data="{}" />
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
import { defineComponent, onMounted, reactive, toRefs, watch } from 'vue'
import Breadcrumb from '@/components/Breadcrumb.vue'
import { ArticleCard } from '@/components/ArticleCard'
import Paginator from '@/components/Paginator.vue'
import { useRoute } from 'vue-router'
import api from '@/api/api'
import markdownToHtml from '@/utils/markdown'

export default defineComponent({
  name: 'ArticleList',
  components: { Breadcrumb, ArticleCard, Paginator },
  setup() {
    const route = useRoute()
    const pagination = reactive({
      size: 12,
      total: 0,
      current: 1
    })
    const reactiveData = reactive({
      articles: [] as any,
      tagName: '' as any,
      haveArticles: false
    })
    onMounted(() => {
      reactiveData.tagName = route.query.tagName
      fetchArticles()
    })
    // BUG-014：同一组件在标签间切换时参数变化不会重新触发 onMounted
    watch(
      () => route.params.tagId,
      () => {
        reactiveData.tagName = route.query.tagName
        reactiveData.haveArticles = false
        reactiveData.articles = []
        pagination.current = 1
        pagination.total = 0
        fetchArticles()
      }
    )
    const fetchArticles = () => {
      reactiveData.haveArticles = false
      api
        .getArticlesByTagId({
          tagId: route.params.tagId,
          current: pagination.current,
          size: pagination.size
        })
        .then(({ data }) => {
          data.data.records.forEach((item: any) => {
            item.articleContent = markdownToHtml(item.articleContent)
              .replace(/<\/?[^>]*>/g, '')
              .replace(/[|]*\n/, '')
              .replace(/&nbsp;/gi, '')
          })
          reactiveData.articles = data.data.records
          pagination.total = data.data.count
          reactiveData.haveArticles = true
        })
    }
    const backToPageTop = () => {
      window.scrollTo({
        top: 0
      })
    }
    const pageChangeHandler = (current: number) => {
      reactiveData.articles = []
      pagination.current = current
      backToPageTop()
      fetchArticles()
    }
    return {
      pagination,
      pageChangeHandler,
      ...toRefs(reactiveData)
    }
  }
})
</script>
<style lang="scss">
.tag-article {
  .article-content {
    p {
      overflow: hidden;
      text-overflow: ellipsis;
      display: -webkit-box;
      -webkit-line-clamp: 3;
      -webkit-box-orient: vertical;
    }
    .article-footer {
      margin-top: 13px;
    }
  }
}
</style>
