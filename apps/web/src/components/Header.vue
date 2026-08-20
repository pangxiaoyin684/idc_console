<template>
  <header class="h-16 border-b border-slate-800 bg-slate-900/60 backdrop-blur-md flex items-center justify-between px-6 sticky top-0 z-30">
    <div class="flex items-center gap-4">
      <div class="relative w-72">
        <Search class="w-4 h-4 absolute left-3 top-1/2 -translate-y-1/2 text-slate-500" />
        <input 
          type="text" 
          placeholder="全局搜索云主机、IP 地址、宿主机..." 
          class="w-full bg-slate-800/80 border border-slate-700/60 rounded-xl pl-9 pr-4 py-1.5 text-xs text-slate-200 placeholder-slate-500 focus:outline-none focus:border-indigo-500 transition-all font-sans"
        />
      </div>
    </div>

    <!-- 右侧系统状态与用户菜单 -->
    <div class="flex items-center gap-4">
      <!-- 生产集群健康指示 -->
      <div class="flex items-center gap-2 px-3 py-1.5 rounded-full bg-slate-800/60 border border-slate-700/60 text-xs text-slate-300">
        <span class="w-2 h-2 rounded-full bg-emerald-400 animate-pulse"></span>
        <span class="font-medium">集群状态: 运行正常</span>
      </div>

      <!-- 用户信息与退出 -->
      <div class="flex items-center gap-3 pl-4 border-l border-slate-800">
        <div class="w-8 h-8 rounded-full bg-gradient-to-tr from-indigo-600 to-purple-600 flex items-center justify-center text-white font-bold text-xs shadow-md">
          A
        </div>
        <div class="hidden sm:block text-left">
          <div class="text-xs font-semibold text-white">admin</div>
          <div class="text-[10px] text-slate-400">超级管理员</div>
        </div>
        <button @click="logout" title="退出登录" class="p-2 text-slate-400 hover:text-rose-400 hover:bg-slate-800 rounded-xl transition-all">
          <LogOut class="w-4 h-4" />
        </button>
      </div>
    </div>
  </header>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'
import { Search, LogOut } from 'lucide-vue-next'

const router = useRouter()

function logout() {
  localStorage.removeItem('token')
  localStorage.removeItem('idc_token')
  localStorage.removeItem('idc_user')
  router.push('/login')
}
</script>
