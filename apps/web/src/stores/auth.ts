import { defineStore } from 'pinia'
import { ref } from 'vue'

export const useAuthStore = defineStore('auth', () => {
  const token = ref<string>(localStorage.getItem('token') || localStorage.getItem('idc_token') || '')
  const user = ref<any>(JSON.parse(localStorage.getItem('idc_user') || '{}'))

  function setAuth(newToken: string, newUser: any) {
    token.value = newToken
    user.value = newUser
    localStorage.setItem('token', newToken)
    localStorage.setItem('idc_token', newToken)
    localStorage.setItem('idc_user', JSON.stringify(newUser || {}))
  }

  function logout() {
    token.value = ''
    user.value = {}
    localStorage.removeItem('token')
    localStorage.removeItem('idc_token')
    localStorage.removeItem('idc_user')
  }

  return { token, user, setAuth, logout }
})
