import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { login as loginApi, register as registerApi } from '@/api/user'

export const useUserStore = defineStore('user', () => {
  const token = ref(localStorage.getItem('token') || '')
  const userInfo = ref(JSON.parse(localStorage.getItem('userInfo') || 'null'))

  const isLoggedIn = computed(() => !!token.value)
  const isAdmin = computed(() => userInfo.value?.role === 'admin')

  function setAuth(tokenStr, user) {
    token.value = tokenStr
    userInfo.value = user
    localStorage.setItem('token', tokenStr)
    localStorage.setItem('userInfo', JSON.stringify(user))
  }

  function logout() {
    token.value = ''
    userInfo.value = null
    localStorage.removeItem('token')
    localStorage.removeItem('userInfo')
  }

  async function login(credentials) {
    const res = await loginApi(credentials)
    if (res.code === 0 && res.data) {
      setAuth(res.data.token, res.data.user)
    }
    return res
  }

  async function register(data) {
    const res = await registerApi(data)
    return res
  }

  return { token, userInfo, isLoggedIn, isAdmin, setAuth, logout, login, register }
})
