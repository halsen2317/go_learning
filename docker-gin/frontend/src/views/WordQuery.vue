<template>
  <div class="container">
    <div class="card">
      <h2 style="margin-bottom: 20px;">单词查询</h2>
      <div style="display: flex; gap: 12px;">
        <div class="form-group" style="flex: 1; margin-bottom: 0;">
          <input class="input" v-model="word" placeholder="输入英文单词，如 example" @keyup.enter="handleQuery" />
        </div>
        <div class="form-group" style="width: 160px; margin-bottom: 0;">
          <select class="input" v-model="aiProvider">
            <option value="deepseek">DeepSeek</option>
            <option value="qwen">通义千问</option>
          </select>
        </div>
        <button class="btn btn-primary" @click="handleQuery" :disabled="loading" style="height: 42px;">
          {{ loading ? '查询中...' : '查询' }}
        </button>
      </div>

      <div class="error-msg" v-if="error">{{ error }}</div>

      <div class="result-box" v-if="result && !loading">
        <h3 style="font-size: 20px; color: #303133;">{{ result.word }}</h3>
        <p style="margin-top: 12px; font-size: 15px; color: #606266;">
          <strong>释义：</strong>{{ result.meaning }}
        </p>
        <div style="margin-top: 12px;">
          <strong style="font-size: 14px; color: #606266;">例句：</strong>
          <ul style="padding-left: 20px; margin-top: 8px;">
            <li v-for="(ex, idx) in result.examples" :key="idx" style="font-size: 14px; color: #909399; margin-top: 4px;">
              {{ idx + 1 }}. {{ ex }}
            </li>
          </ul>
        </div>

        <div style="margin-top: 16px; display: flex; gap: 12px; align-items: center;">
          <button v-if="!result.saved" class="btn btn-success" @click="handleSave" :disabled="saving">
            {{ saving ? '保存中...' : '保存到单词本' }}
          </button>
          <span v-else style="color: #67c23a; font-size: 14px;">已保存</span>
          <div class="success-msg" v-if="saveSuccess" style="margin-top: 0;">{{ saveSuccess }}</div>
          <div class="error-msg" v-if="saveError" style="margin-top: 0;">{{ saveError }}</div>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import { queryWord, saveWord } from '../api/index.js'

export default {
  name: 'WordQuery',
  data() {
    return {
      word: '',
      aiProvider: 'deepseek',
      loading: false,
      error: '',
      result: null,
      saving: false,
      saveSuccess: '',
      saveError: '',
    }
  },
  methods: {
    async handleQuery() {
      this.error = ''
      this.result = null
      this.saveSuccess = ''
      this.saveError = ''

      if (!this.word.trim()) {
        this.error = '请输入单词'
        return
      }

      this.loading = true
      try {
        const res = await queryWord(this.word.trim(), this.aiProvider)
        if (res.code === 0) {
          this.result = res.data
        } else {
          this.error = res.message || '查询失败'
        }
      } catch (e) {
        this.error = e.response?.data?.message || '查询失败，请稍后再试'
      } finally {
        this.loading = false
      }
    },

    async handleSave() {
      this.saveSuccess = ''
      this.saveError = ''
      this.saving = true
      try {
        const res = await saveWord(
          this.result.word,
          this.result.meaning,
          this.result.examples,
          this.aiProvider
        )
        if (res.code === 0) {
          this.result.saved = true
          this.saveSuccess = '保存成功！'
        } else {
          this.saveError = res.message || '保存失败'
        }
      } catch (e) {
        this.saveError = e.response?.data?.message || '保存失败，请稍后再试'
      } finally {
        this.saving = false
      }
    },
  },
}
</script>
