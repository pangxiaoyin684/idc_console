<template>
  <div class="min-h-screen bg-slate-950 flex flex-col justify-center py-12 sm:px-6 lg:px-8 relative overflow-hidden selection:bg-indigo-500 selection:text-white">
    <!-- 背景流光特效 -->
    <div class="absolute -top-40 -left-40 w-96 h-96 bg-indigo-600/20 rounded-full blur-3xl pointer-events-none"></div>
    <div class="absolute -bottom-40 -right-40 w-96 h-96 bg-violet-600/20 rounded-full blur-3xl pointer-events-none"></div>

    <div class="sm:mx-auto sm:w-full sm:max-w-md relative z-10 text-center">
      <div class="inline-flex w-12 h-12 rounded-2xl bg-gradient-to-tr from-indigo-600 to-violet-500 items-center justify-center shadow-xl shadow-indigo-500/30 mb-4">
        <Server class="w-6 h-6 text-white" />
      </div>
      <h2 class="text-3xl font-bold tracking-tight text-white">IDC Console</h2>
      <p class="mt-2 text-sm text-slate-400">新一代虚拟化与云基础设施统一管理平台</p>
    </div>

    <div class="mt-8 sm:mx-auto sm:w-full sm:max-w-md relative z-10 px-4">
      <div class="bg-slate-900 border border-slate-800 py-8 px-6 shadow-2xl rounded-3xl sm:px-10 space-y-6">
        <!-- 登录方式切换 -->
        <div class="flex p-1 bg-slate-800/80 rounded-xl border border-slate-700">
          <button @click="loginType = 'pwd'"
                  class="flex-1 py-2 text-xs font-semibold rounded-lg transition-all"
                  :class="loginType === 'pwd' ? 'bg-indigo-600 text-white shadow' : 'text-slate-400 hover:text-white'">
            账号密码登录
          </button>
          <button @click="loginType = 'lark'"
                  class="flex-1 py-2 text-xs font-semibold rounded-lg transition-all flex items-center justify-center gap-1.5"
                  :class="loginType === 'lark' ? 'bg-indigo-600 text-white shadow' : 'text-slate-400 hover:text-white'">
            <span>飞书扫码 SSO</span>
          </button>
        </div>

        <!-- 1. 账号密码表单 -->
        <form v-if="loginType === 'pwd'" @submit.prevent="handleLogin" class="space-y-4">
          <div>
            <label class="block text-xs font-medium text-slate-300 mb-1.5">管理员账号</label>
            <input v-model="form.username" type="text" required placeholder="admin"
                   class="w-full px-4 py-2.5 bg-slate-800/80 border border-slate-700 rounded-xl text-sm text-white focus:outline-none focus:border-indigo-500 font-mono transition-colors" />
          </div>

          <div>
            <label class="block text-xs font-medium text-slate-300 mb-1.5">登录密码</label>
            <input v-model="form.password" type="password" required placeholder="••••••••"
                   class="w-full px-4 py-2.5 bg-slate-800/80 border border-slate-700 rounded-xl text-sm text-white focus:outline-none focus:border-indigo-500 font-mono transition-colors" />
          </div>

          <div class="pt-2">
            <button type="submit" :disabled="loading"
                    class="w-full py-2.5 bg-indigo-600 hover:bg-indigo-500 text-white font-semibold text-sm rounded-xl shadow-lg shadow-indigo-600/30 transition-all flex items-center justify-center gap-2">
              <span v-if="loading">正在验证凭据...</span>
              <span v-else>登录控制台</span>
            </button>
          </div>

          <!-- 演示模式一键填充提示 -->
          <div class="text-center pt-2">
            <button type="button" @click="fillDemo" class="text-xs text-indigo-400 hover:text-indigo-300 font-medium">
              点击一键填入演示凭据 (admin / Admin@123456)
            </button>
          </div>
        </form>

        <!-- 2. 飞书扫码登录 -->
        <div v-else class="text-center py-6 space-y-4">
          <div class="w-48 h-48 mx-auto bg-white p-3 rounded-2xl shadow-inner flex items-center justify-center">
            <!-- 模拟飞书二维码 -->
            <div class="w-full h-full border-2 border-dashed border-slate-300 rounded-xl flex flex-col items-center justify-center text-slate-700 space-y-2">
              <QrCode class="w-20 h-20 text-slate-800" />
              <span class="text-[10px] font-mono text-slate-500">使用手机飞书扫描登录</span>
            </div>
          </div>
          <button @click="handleLarkSSO" class="w-full py-2 bg-blue-600 hover:bg-blue-500 text-white text-xs font-semibold rounded-xl transition-colors">
            模拟扫码成功直接授权
          </button>
        </div>
      </div>

      <!-- 底部作品集版权与备案号 -->
      <div class="mt-8 text-center text-xs text-slate-500 font-sans space-y-1">
        <div>胖小尹的作品集 © 2026 All Rights Reserved.</div>
        <div>
          <a href="https://beian.miit.gov.cn/" target="_blank" rel="noopener noreferrer" class="hover:text-indigo-400 hover:underline transition-colors font-mono">
            湘ICP备2026007851号-1
          </a>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { Server, QrCode } from 'lucide-vue-next'
import { useAuthStore } from '../../stores/auth'
import client from '../../api/client'

const router = useRouter()
const authStore = useAuthStore()

const loginType = ref<'pwd' | 'lark'>('pwd')
const loading = ref(false)

const form = ref({
  username: 'admin',
  password: 'Admin@123456'
})

function fillDemo() {
  form.value.username = 'admin'
  form.value.password = 'Admin@123456'
}

async function handleLogin() {
  loading.value = true
  try {
    const res: any = await client.post('/auth/login', form.value)
    if (res.code === 0 && res.data?.token) {
      localStorage.setItem('token', res.data.token)
      localStorage.setItem('idc_token', res.data.token)
      authStore.setAuth(res.data.token, res.data.user)
      router.push('/dashboard')
    } else {
      alert(res.message || '登录失败')
    }
  } catch (e: any) {
    alert(e.message || '网络请求异常')
  } finally {
    loading.value = false
  }
}

async function handleLarkSSO() {
  form.value.username = 'admin'
  form.value.password = 'Admin@123456'
  await handleLogin()
}
</script>
