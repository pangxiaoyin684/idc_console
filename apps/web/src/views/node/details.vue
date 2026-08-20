<template>
  <div class="space-y-6">
    <div>
      <div class="flex items-center gap-2 text-xs text-slate-400 mb-1">
        <router-link to="/nodes" class="hover:text-white transition-colors">宿主机集群</router-link>
        <span>/</span>
        <span class="text-indigo-400">节点详情 #{{ id }}</span>
      </div>
      <h1 class="text-2xl font-bold text-white tracking-tight">{{ node?.name || '节点详情' }}</h1>
      <p class="text-sm text-slate-400 mt-1">查看物理机底层存储池分配、VirtIO 网桥与实时物理资源利用率。</p>
    </div>

    <!-- 1. 存储池列表 (Storage Pools) -->
    <div class="p-6 rounded-2xl bg-slate-900 border border-slate-800 space-y-4">
      <h3 class="font-bold text-white text-base">底层存储池 (Storage Pools)</h3>
      <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
        <div v-for="s in storagePools" :key="s.name" class="p-4 rounded-xl bg-slate-800/50 border border-slate-700/50 space-y-2">
          <div class="flex items-center justify-between">
            <span class="font-bold text-white font-mono text-sm">{{ s.name }}</span>
            <span class="text-xs px-2 py-0.5 rounded bg-indigo-950 text-indigo-400 border border-indigo-800/40 font-mono">{{ s.type }}</span>
          </div>
          <div class="text-xs text-slate-400">支持内容: {{ s.content }}</div>
          <div class="text-xs text-slate-300 font-mono">容量: {{ s.used_gb }} GB / {{ s.total_gb }} GB</div>
          <div class="w-full bg-slate-700 h-1.5 rounded-full overflow-hidden">
            <div class="bg-indigo-500 h-full rounded-full" :style="{ width: `${(s.used_gb/s.total_gb)*100}%` }"></div>
          </div>
        </div>
      </div>
    </div>

    <!-- 2. 网络适配器与网桥 (Network Bridges) -->
    <div class="p-6 rounded-2xl bg-slate-900 border border-slate-800 space-y-4">
      <h3 class="font-bold text-white text-base">虚拟网桥与接口 (Network Bridges)</h3>
      <div class="rounded-xl border border-slate-800 overflow-hidden">
        <table class="w-full text-left text-xs font-mono text-slate-300">
          <thead class="bg-slate-800/60 text-slate-400 uppercase border-b border-slate-800">
            <tr>
              <th class="px-4 py-3">接口名称</th>
              <th class="px-4 py-3">类型</th>
              <th class="px-4 py-3">CIDR / IP</th>
              <th class="px-4 py-3">默认网关</th>
              <th class="px-4 py-3">物理绑定网卡</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-800/60">
            <tr v-for="net in networks" :key="net.iface" class="hover:bg-slate-800/40">
              <td class="px-4 py-3 font-bold text-white">{{ net.iface }}</td>
              <td class="px-4 py-3 text-indigo-400">{{ net.type }}</td>
              <td class="px-4 py-3">{{ net.cidr }}</td>
              <td class="px-4 py-3 text-slate-400">{{ net.gateway || '-' }}</td>
              <td class="px-4 py-3 text-emerald-400">{{ net.ports }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { api } from '../../api/client'

const route = useRoute()
const id = Number(route.params.id)

const node = ref<any>(null)
const storagePools = ref<any[]>([])
const networks = ref<any[]>([])

async function loadDetails() {
  try {
    const res: any = await api.getNodeDetails(id)
    if (res.code === 0) {
      node.value = res.data.node
      storagePools.value = res.data.storage_pools || [
        { name: 'local', type: 'dir', total_gb: 100, used_gb: 35, content: 'iso,backup' },
        { name: 'local-zfs', type: 'zfspool', total_gb: 1800, used_gb: 420, content: 'images' }
      ]
      networks.value = res.data.networks || [
        { iface: 'vmbr0', type: 'bridge', cidr: '103.21.10.2/24', gateway: '103.21.10.1', ports: 'eno1' }
      ]
    }
  } catch (e) {
    //
  }
}

onMounted(() => {
  loadDetails()
})
</script>
