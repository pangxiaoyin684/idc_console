<template>
  <div class="space-y-6">
    <!-- 顶部标题与创建入口 -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-bold text-white tracking-tight">云实例管理 (Virtual Machines)</h1>
        <p class="text-sm text-slate-400 mt-1">纳管全机房虚拟化实例，支持极速电源控制、实时快照与在线 Web Console。</p>
      </div>
      <div class="flex items-center gap-3">
        <router-link to="/recycle" class="px-3.5 py-2 bg-slate-800 hover:bg-slate-700 text-slate-300 rounded-xl text-sm font-medium border border-slate-700 flex items-center gap-2 transition-colors">
          <Trash2 class="w-4 h-4 text-rose-400" />
          <span>回收站</span>
        </router-link>
        <router-link to="/instances/create" class="px-4 py-2 bg-indigo-600 hover:bg-indigo-500 text-white rounded-xl text-sm font-semibold shadow-lg shadow-indigo-600/30 flex items-center gap-2 transition-all">
          <Plus class="w-4 h-4" />
          <span>创建新实例</span>
        </router-link>
      </div>
    </div>

    <!-- 筛选过滤与视图切换工具栏 -->
    <div class="p-4 rounded-2xl bg-slate-900 border border-slate-800 flex flex-col md:flex-row items-center justify-between gap-4">
      <div class="flex items-center gap-3 w-full md:w-auto">
        <div class="relative flex-1 md:w-80">
          <Search class="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
          <input v-model="keyword"
                 @input="loadVMs"
                 type="text"
                 placeholder="搜索主机名、IP 地址..."
                 class="w-full pl-10 pr-4 py-2 bg-slate-800/80 border border-slate-700 rounded-xl text-sm text-white placeholder-slate-400 focus:outline-none focus:border-indigo-500 transition-colors" />
        </div>

        <select v-model="statusFilter" @change="loadVMs" class="px-3 py-2 bg-slate-800/80 border border-slate-700 rounded-xl text-sm text-slate-200 focus:outline-none focus:border-indigo-500">
          <option value="">全部状态</option>
          <option value="running">运行中 (Running)</option>
          <option value="stopped">已关机 (Stopped)</option>
          <option value="paused">已挂起 (Paused)</option>
        </select>
      </div>

      <!-- 视图切换 -->
      <div class="flex items-center gap-1 bg-slate-800 p-1 rounded-xl border border-slate-700 self-end md:self-auto">
        <button @click="viewMode = 'table'"
                class="p-1.5 rounded-lg transition-colors"
                :class="viewMode === 'table' ? 'bg-indigo-600 text-white shadow' : 'text-slate-400 hover:text-white'">
          <List class="w-4 h-4" />
        </button>
        <button @click="viewMode = 'grid'"
                class="p-1.5 rounded-lg transition-colors"
                :class="viewMode === 'grid' ? 'bg-indigo-600 text-white shadow' : 'text-slate-400 hover:text-white'">
          <LayoutGrid class="w-4 h-4" />
        </button>
      </div>
    </div>

    <!-- 1. 表格视图 (Table View) -->
    <div v-if="viewMode === 'table'" class="rounded-2xl bg-slate-900 border border-slate-800 overflow-hidden">
      <table class="w-full text-left text-sm text-slate-300">
        <thead class="bg-slate-800/60 text-xs font-semibold text-slate-400 uppercase tracking-wider border-b border-slate-800">
          <tr>
            <th class="px-6 py-4">VMID / 主机名</th>
            <th class="px-6 py-4">状态</th>
            <th class="px-6 py-4">主公网 IP</th>
            <th class="px-6 py-4">规格配置</th>
            <th class="px-6 py-4">所属节点</th>
            <th class="px-6 py-4 text-right">快捷操作</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-800/60">
          <tr v-for="vm in vms" :key="vm.id" class="hover:bg-slate-800/40 transition-colors group">
            <td class="px-6 py-4">
              <div class="flex items-center gap-3">
                <span class="w-8 h-8 rounded-lg bg-slate-800 border border-slate-700 flex items-center justify-center font-mono text-xs text-indigo-400 font-bold">
                  {{ vm.vmid }}
                </span>
                <div>
                  <router-link :to="`/instances/${vm.vmid}`" class="font-semibold text-white hover:text-indigo-400 transition-colors flex items-center gap-1.5">
                    <span>{{ vm.hostname }}</span>
                    <ExternalLink class="w-3 h-3 text-slate-500" />
                  </router-link>
                  <div class="text-xs text-slate-500 font-mono">UUID: {{ vm.uuid.slice(0, 8) }}...</div>
                </div>
              </div>
            </td>
            <td class="px-6 py-4">
              <StatusBadge :status="vm.status" />
            </td>
            <td class="px-6 py-4 font-mono font-medium text-slate-200">
              {{ vm.primary_ipv4 || '103.21.10.15' }}
            </td>
            <td class="px-6 py-4 text-xs font-mono text-slate-400">
              <span class="text-slate-200">{{ vm.cores }}C</span> / {{ (vm.memory_mb / 1024).toFixed(0) }}GB RAM / {{ vm.disk_gb || 40 }}GB 磁盘
            </td>
            <td class="px-6 py-4 text-xs">
              <span class="px-2 py-1 bg-slate-800 rounded border border-slate-700 text-slate-300 font-mono">
                {{ vm.node?.name || 'hk-pve-cluster-01' }}
              </span>
            </td>
            <td class="px-6 py-4 text-right">
              <div class="flex items-center justify-end gap-2">
                <!-- 开机/关机 -->
                <button v-if="vm.status !== 'running'"
                        @click="controlVM(vm.vmid, 'start')"
                        class="p-1.5 rounded-lg bg-emerald-950/60 hover:bg-emerald-900 border border-emerald-800/50 text-emerald-400 transition-colors"
                        title="开机">
                  <Play class="w-4 h-4" />
                </button>
                <button v-else
                        @click="controlVM(vm.vmid, 'stop')"
                        class="p-1.5 rounded-lg bg-amber-950/60 hover:bg-amber-900 border border-amber-800/50 text-amber-400 transition-colors"
                        title="优雅关机">
                  <Square class="w-4 h-4" />
                </button>

                <!-- 重启 -->
                <button @click="controlVM(vm.vmid, 'reboot')"
                        class="p-1.5 rounded-lg bg-slate-800 hover:bg-slate-700 text-slate-300 transition-colors"
                        title="重启">
                  <RotateCw class="w-4 h-4" />
                </button>

                <!-- VNC 控制台 -->
                <button @click="openVnc(vm)"
                        class="px-3 py-1.5 rounded-lg bg-indigo-600/20 hover:bg-indigo-600/30 border border-indigo-500/30 text-indigo-300 text-xs font-medium flex items-center gap-1.5 transition-colors">
                  <Terminal class="w-3.5 h-3.5" />
                  <span>控制台</span>
                </button>

                <!-- 移入回收站 -->
                <button @click="moveToRecycle(vm.vmid)"
                        class="p-1.5 rounded-lg bg-slate-800 hover:bg-rose-950 text-slate-400 hover:text-rose-400 border border-slate-700 hover:border-rose-800 transition-colors"
                        title="放入回收站">
                  <Trash2 class="w-4 h-4" />
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- 2. 卡片网格视图 (Grid View) -->
    <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5">
      <div v-for="vm in vms" :key="vm.id" class="p-5 rounded-2xl bg-slate-900 border border-slate-800 hover:border-slate-700 transition-all flex flex-col justify-between space-y-4 group">
        <div>
          <div class="flex items-start justify-between">
            <div class="flex items-center gap-3">
              <span class="w-9 h-9 rounded-xl bg-slate-800 border border-slate-700 flex items-center justify-center font-mono text-sm text-indigo-400 font-bold">
                {{ vm.vmid }}
              </span>
              <div>
                <router-link :to="`/instances/${vm.vmid}`" class="font-bold text-white hover:text-indigo-400 transition-colors text-base flex items-center gap-1.5">
                  <span>{{ vm.hostname }}</span>
                </router-link>
                <span class="text-xs text-slate-400 font-mono">{{ vm.primary_ipv4 || '103.21.10.15' }}</span>
              </div>
            </div>
            <StatusBadge :status="vm.status" />
          </div>

          <div class="mt-4 grid grid-cols-2 gap-2 text-xs bg-slate-950/60 p-3 rounded-xl border border-slate-800 font-mono">
            <div>
              <span class="text-slate-500">算力:</span>
              <span class="text-slate-300 ml-1">{{ vm.cores }} 核 vCPU</span>
            </div>
            <div>
              <span class="text-slate-500">内存:</span>
              <span class="text-slate-300 ml-1">{{ (vm.memory_mb / 1024).toFixed(0) }} GiB</span>
            </div>
            <div class="col-span-2">
              <span class="text-slate-500">宿主机:</span>
              <span class="text-indigo-400 ml-1">{{ vm.node?.name || 'hk-pve-cluster-01' }}</span>
            </div>
          </div>
        </div>

        <div class="pt-3 border-t border-slate-800 flex items-center justify-between">
          <router-link :to="`/instances/${vm.vmid}`" class="text-xs font-semibold text-indigo-400 hover:text-indigo-300 flex items-center gap-1">
            <span>详情与快照</span>
            <ExternalLink class="w-3 h-3" />
          </router-link>
          
          <div class="flex items-center gap-2">
            <button @click="openVnc(vm)" class="p-1.5 bg-indigo-600/20 text-indigo-300 rounded-lg hover:bg-indigo-600/30" title="VNC终端">
              <Terminal class="w-3.5 h-3.5" />
            </button>
            <button v-if="vm.status !== 'running'" @click="controlVM(vm.vmid, 'start')" class="p-1.5 bg-emerald-950/60 text-emerald-400 rounded-lg border border-emerald-800/50 hover:bg-emerald-900">
              <Play class="w-3.5 h-3.5" />
            </button>
            <button v-else @click="controlVM(vm.vmid, 'stop')" class="p-1.5 bg-amber-950/60 text-amber-400 rounded-lg border border-amber-800/50 hover:bg-amber-900">
              <Square class="w-3.5 h-3.5" />
            </button>
            <button @click="controlVM(vm.vmid, 'reboot')" class="p-1.5 bg-slate-800 text-slate-300 rounded-lg hover:bg-slate-700">
              <RotateCw class="w-3.5 h-3.5" />
            </button>
            <button @click="moveToRecycle(vm.vmid)" class="p-1.5 bg-slate-800 text-rose-400 rounded-lg hover:bg-rose-950" title="回收站">
              <Trash2 class="w-3.5 h-3.5" />
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Web VNC 控制台弹窗 -->
    <VncModal :visible="vncVisible" :vm="currentVncVM" @close="vncVisible = false" />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { Plus, Search, List, LayoutGrid, Play, Square, RotateCw, Terminal, Trash2, ExternalLink } from 'lucide-vue-next'
import StatusBadge from '../../components/StatusBadge.vue'
import VncModal from '../../components/VncModal.vue'
import { api } from '../../api/client'

const vms = ref<any[]>([])
const keyword = ref('')
const statusFilter = ref('')
const viewMode = ref<'table' | 'grid'>('table')

const vncVisible = ref(false)
const currentVncVM = ref<any>(null)

async function loadVMs() {
  try {
    const res: any = await api.getVMList({ keyword: keyword.value, status: statusFilter.value })
    if (res.code === 0) {
      vms.value = res.data.list || []
    }
  } catch (e) {
    //
  }
}

async function controlVM(vmid: number, action: string) {
  try {
    await api.controlVM(vmid, action)
    loadVMs()
  } catch (e: any) {
    alert(e.message || '操作失败')
  }
}

async function moveToRecycle(vmid: number) {
  if (!confirm(`确定要将实例 #${vmid} 移入回收站吗？`)) return
  try {
    await api.moveToRecycle(vmid)
    alert('已成功移入回收站！')
    loadVMs()
  } catch (e: any) {
    alert(e.message || '操作失败')
  }
}

function openVnc(vm: any) {
  currentVncVM.value = vm
  vncVisible.value = true
}

onMounted(() => {
  loadVMs()
})
</script>
