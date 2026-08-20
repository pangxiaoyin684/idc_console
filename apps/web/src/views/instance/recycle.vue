<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <div>
        <div class="flex items-center gap-2 text-xs text-slate-400 mb-1">
          <router-link to="/instances" class="hover:text-white transition-colors">实例管理</router-link>
          <span>/</span>
          <span class="text-rose-400">实例回收站</span>
        </div>
        <h1 class="text-2xl font-bold text-white tracking-tight">实例回收站 (Recycle Bin)</h1>
        <p class="text-sm text-slate-400 mt-1">已下线或待销毁的虚拟机将归档于此，支持一键无损还原或彻底粉碎销毁。</p>
      </div>
    </div>

    <div class="rounded-2xl bg-slate-900 border border-slate-800 overflow-hidden">
      <table class="w-full text-left text-sm text-slate-300">
        <thead class="bg-slate-800/60 text-xs font-semibold text-slate-400 uppercase tracking-wider border-b border-slate-800">
          <tr>
            <th class="px-6 py-4">VMID / 主机名</th>
            <th class="px-6 py-4">原分配 IP</th>
            <th class="px-6 py-4">硬件配置</th>
            <th class="px-6 py-4">归档时间</th>
            <th class="px-6 py-4 text-right">操作</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-800/60 font-mono text-xs">
          <tr v-for="vm in list" :key="vm.id" class="hover:bg-slate-800/40">
            <td class="px-6 py-4">
              <div class="font-bold text-white">{{ vm.hostname }}</div>
              <div class="text-slate-500">VMID: {{ vm.vmid }}</div>
            </td>
            <td class="px-6 py-4 text-slate-300">{{ vm.primary_ipv4 || '已解绑' }}</td>
            <td class="px-6 py-4 text-slate-400">{{ vm.cores }}C / {{ ((vm.memory_mb || 1024)/1024).toFixed(0) }}GB</td>
            <td class="px-6 py-4 text-slate-500">{{ formatTime(vm.created_at) }}</td>
            <td class="px-6 py-4 text-right space-x-3">
              <button @click="restore(vm.vmid)" class="text-indigo-400 hover:text-indigo-300 font-semibold">一键还原</button>
              <button @click="destroy(vm.vmid)" class="text-rose-400 hover:text-rose-300 font-semibold">彻底销毁</button>
            </td>
          </tr>
          <tr v-if="list.length === 0">
            <td colspan="5" class="px-6 py-12 text-center text-slate-500">回收站为空，暂无归档实例</td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { api } from '../../api/client'

const list = ref<any[]>([])

async function loadRecycle() {
  try {
    const res: any = await api.getRecycleVMs()
    if (res.code === 0) {
      list.value = res.data || []
    }
  } catch (e) {
    //
  }
}

async function restore(vmid: number) {
  if (!confirm(`确定要从回收站还原实例 #${vmid} 吗？`)) return
  try {
    await api.restoreRecycle(vmid)
    alert('实例已成功还原为停机状态！')
    loadRecycle()
  } catch (e: any) {
    alert(e.message || '还原失败')
  }
}

async function destroy(vmid: number) {
  if (!confirm(`警告：彻底销毁将永久删除物理磁盘文件并释放所有绑定的公网 IP，不可撤销！确定销毁实例 #${vmid} 吗？`)) return
  try {
    await api.destroyPermanently(vmid)
    alert('实例已彻底销毁！')
    loadRecycle()
  } catch (e: any) {
    alert(e.message || '销毁失败')
  }
}

function formatTime(iso: string) {
  if (!iso) return ''
  return new Date(iso).toLocaleString()
}

onMounted(() => {
  loadRecycle()
})
</script>
