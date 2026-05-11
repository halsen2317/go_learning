<template>
  <div class="container">
    <div class="card" style="max-width: 400px; margin: 60px auto;">
      <h2 style="text-align: center; margin-bottom: 24px;">注册</h2>
      <div class="form-group">
        <label>用户名</label>
        <input class="input" v-model="username" placeholder="请输入用户名" @keyup.enter="handleRegister" />
      </div>
      <div class="form-group">
        <label>密码</label>
        <input class="input" type="password" v-model="password" placeholder="至少6位密码" @keyup.enter="handleRegister" />
      </div>
      <div class="form-group">
        <label>确认密码</label>
        <input class="input" type="password" v-model="confirmPassword" placeholder="再次输入密码" @keyup.enter="handleRegister" />
      </div>
      <div class="error-msg" v-if="error">{{ error }}</div>
      <div class="success-msg" v-if="success">{{ success }}</div>
      <button class="btn btn-primary" style="width: 100%; margin-top: 16px;" @click="handleRegister" :disabled="loading">
        {{ loading ? '注册中...' : '注册' }}
      </button>
      <p style="text-align: center; margin-top: 16px; font-size: 13px; color: #909399;">
        已有账号？<router-link to="/login">去登录</router-link>
      </p>
    </div>
  </div>
</template>

<script>
import { register } from '../api/index.js'

export default {
  name: 'Register',
  data() {
    return {
      username: '',
      password: '',
      confirmPassword: '',
      error: '',
      success: '',
      loading: false,
    }
  },
  methods: {
    async handleRegister() {
      this.error = ''
      this.success = ''
      if (!this.username || !this.password) {
        this.error = '请输入用户名和密码'
        return
      }
      if (this.password.length < 6) {
        this.error = '密码至少6位'
        return
      }
      if (this.password !== this.confirmPassword) {
        this.error = '两次密码输入不一致'
        return
      }
      this.loading = true
      try {
        const res = await register(this.username, this.password)
        if (res.code === 0) {
          this.success = '注册成功！即将跳转到登录页...'
          setTimeout(() => {
            this.$router.push('/login')
          }, 1500)
        } else {
          this.error = res.message || '注册失败'
        }
      } catch (e) {
        this.error = e.response?.data?.message || '注册失败，请稍后再试'
      } finally {
        this.loading = false
      }
    },
  },
}
</script>
