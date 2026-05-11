<template>
  <div class="container">
    <div class="card" style="max-width: 400px; margin: 60px auto;">
      <h2 style="text-align: center; margin-bottom: 24px;">登录</h2>
      <div class="form-group">
        <label>用户名</label>
        <input class="input" v-model="username" placeholder="请输入用户名" @keyup.enter="handleLogin" />
      </div>
      <div class="form-group">
        <label>密码</label>
        <input class="input" type="password" v-model="password" placeholder="请输入密码" @keyup.enter="handleLogin" />
      </div>
      <div class="error-msg" v-if="error">{{ error }}</div>
      <button class="btn btn-primary" style="width: 100%; margin-top: 16px;" @click="handleLogin" :disabled="loading">
        {{ loading ? '登录中...' : '登录' }}
      </button>
      <p style="text-align: center; margin-top: 16px; font-size: 13px; color: #909399;">
        没有账号？<router-link to="/register">立即注册</router-link>
      </p>
    </div>
  </div>
</template>

<script>
import { login } from '../api/index.js'

export default {
  name: 'Login',
  data() {
    return {
      username: '',
      password: '',
      error: '',
      loading: false,
    }
  },
  methods: {
    async handleLogin() {
      this.error = ''
      if (!this.username || !this.password) {
        this.error = '请输入用户名和密码'
        return
      }
      this.loading = true
      try {
        const res = await login(this.username, this.password)
        if (res.code === 0) {
          localStorage.setItem('token', res.data.token)
          localStorage.setItem('username', res.data.username)
          this.$router.push('/query')
        } else {
          this.error = res.message || '登录失败'
        }
      } catch (e) {
        this.error = e.response?.data?.message || '登录失败，请稍后再试'
      } finally {
        this.loading = false
      }
    },
  },
}
</script>
