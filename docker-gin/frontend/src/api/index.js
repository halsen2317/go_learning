import axios from 'axios'

const api = axios.create({
  baseURL: '/api',
  timeout: 35000,
})

api.interceptors.request.use((config) => {
  const token = localStorage.getItem('token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

api.interceptors.response.use(
  (res) => res.data,
  (err) => {
    if (err.response && err.response.status === 401) {
      const path = window.location.pathname
      if (path !== '/login' && path !== '/register') {
        localStorage.removeItem('token')
        window.location.href = '/login'
      }
    }
    return Promise.reject(err)
  }
)

export function register(username, password) {
  return api.post('/register', { username, password })
}

export function login(username, password) {
  return api.post('/login', { username, password })
}

export function queryWord(word, ai_provider) {
  return api.post('/word/query', { word, ai_provider })
}

export function saveWord(word, meaning, examples, ai_provider) {
  return api.post('/word/save', { word, meaning, examples, ai_provider })
}

export function listWords(page = 1, page_size = 10) {
  return api.get('/word/list', { params: { page, page_size } })
}

export function deleteWord(id) {
  return api.delete(`/word/${id}`)
}

export default api
