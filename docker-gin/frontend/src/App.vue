<template>
  <div>
    <nav class="navbar">
      <span class="brand">英语单词学习</span>
      <div class="nav-links" v-if="isLoggedIn">
        <router-link to="/query">单词查询</router-link>
        <router-link to="/words">我的单词本</router-link>
        <Popconfirm message="确定要退出登录吗？" @confirm="logout">
          <template #trigger>
            <a href="#" @click.prevent>退出登录</a>
          </template>
        </Popconfirm>
      </div>
      <div class="nav-links" v-else>
        <router-link to="/login">登录</router-link>
        <router-link to="/register">注册</router-link>
      </div>
    </nav>
    <router-view />
  </div>
</template>

<script>
import Popconfirm from './components/Popconfirm.vue'

export default {
  name: 'App',
  components: { Popconfirm },
  data() {
    return {
      isLoggedIn: false,
    }
  },
  watch: {
    $route: {
      handler() {
        this.isLoggedIn = !!localStorage.getItem('token')
      },
      immediate: true,
    },
  },
  methods: {
    logout() {
      localStorage.removeItem('token')
      localStorage.removeItem('username')
      this.isLoggedIn = false
      this.$router.push('/login')
    },
  },
}
</script>
