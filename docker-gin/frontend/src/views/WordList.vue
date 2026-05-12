<template>
  <div class="container">
    <div class="card">
      <h2 style="margin-bottom: 20px;">我的单词本</h2>

      <div class="loading" v-if="loading">加载中...</div>

      <div v-else-if="words.length === 0" style="text-align: center; padding: 40px; color: #909399;">
        还没有保存的单词，去<a href="/query" style="color: #409eff;">查询单词</a>吧
      </div>

      <div v-else>
        <div class="word-grid">
          <div class="word-card" v-for="item in words" :key="item.id">
            <div style="display: flex; justify-content: space-between; align-items: flex-start;">
              <div>
                <div class="word-title">{{ item.word }}</div>
                <div class="word-meta">
                  AI: {{ item.ai_provider === 'deepseek' ? 'DeepSeek' : '通义千问' }}
                  | {{ formatDate(item.created_at) }}
                </div>
              </div>
              <Popconfirm :message="'确定要删除单词 ' + item.word + ' 吗？'" @confirm="handleDelete(item)">
                <template #trigger>
                  <button class="btn btn-danger" style="padding: 4px 12px; font-size: 12px;">删除</button>
                </template>
              </Popconfirm>
            </div>
            <div class="word-meaning">
              <strong>释义：</strong>{{ item.meaning }}
            </div>
            <ul class="word-examples">
              <li v-for="(ex, idx) in parseExamples(item.examples)" :key="idx">{{ ex }}</li>
            </ul>
          </div>
        </div>
        <div class="pagination" v-if="total > 0">
          <button :disabled="page <= 1" @click="changePage(page - 1)">上一页</button>
          <span>第 {{ page }} / {{ totalPages }} 页（共 {{ total }} 条）</span>
          <button :disabled="page >= totalPages" @click="changePage(page + 1)">下一页</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import { listWords, deleteWord } from '../api/index.js'
import Popconfirm from '../components/Popconfirm.vue'

export default {
  name: 'WordList',
  components: { Popconfirm },
  data() {
    return {
      words: [],
      page: 1,
      pageSize: 10,
      total: 0,
      loading: false,
    }
  },
  computed: {
    totalPages() {
      return Math.ceil(this.total / this.pageSize) || 1
    },
  },
  mounted() {
    this.fetchWords()
  },
  methods: {
    async fetchWords() {
      this.loading = true
      try {
        const res = await listWords(this.page, this.pageSize)
        if (res.code === 0) {
          this.words = res.data.list || []
          this.total = res.data.total || 0
        }
      } catch (e) {
        console.error('获取单词列表失败', e)
      } finally {
        this.loading = false
      }
    },

    changePage(p) {
      this.page = p
      this.fetchWords()
    },

    async handleDelete(item) {
      try {
        const res = await deleteWord(item.id)
        if (res.code === 0) {
          this.fetchWords()
        }
      } catch (e) {
        console.error('删除失败', e)
      }
    },

    parseExamples(examples) {
      if (Array.isArray(examples)) return examples
      try {
        return JSON.parse(examples)
      } catch {
        return []
      }
    },

    formatDate(dateStr) {
      if (!dateStr) return ''
      return new Date(dateStr).toLocaleDateString('zh-CN')
    },
  },
}
</script>
