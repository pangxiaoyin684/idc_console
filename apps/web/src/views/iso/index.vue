<template>
  <div class="space-y-6">
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-bold text-white tracking-tight">系统镜像与模板库 (OS Image & Template Library)</h1>
        <p class="text-sm text-slate-400 mt-1">管理官方 Cloud-Init 快速克隆母盘模板、ISO 原生光盘镜像及多节点同步矩阵。</p>
      </div>
      <button @click="showCreateModal = true" class="px-4 py-2 bg-indigo-600 hover:bg-indigo-500 text-white rounded-xl text-sm font-semibold shadow-lg shadow-indigo-600/30 flex items-center gap-2 transition-all">
        <Plus class="w-4 h-4" />
        <span>添加镜像模板</span>
      </button>
    </div>

    <!-- 镜像列表表格与节点同步矩阵 -->
    <div class="rounded-2xl bg-slate-900 border border-slate-800 overflow-hidden">
      <table class="w-full text-left text-sm text-slate-300">
        <thead class="bg-slate-800/60 text-xs font-semibold text-slate-400 uppercase border-b border-slate-800">
          <tr>
            <th class="px-6 py-4">ID</th>
            <th class="px-6 py-4">平台类别</th>
            <th class="px-6 py-4">镜像名称 / 模板源文件</th>
            <th class="px-6 py-4">镜像大小</th>
            <th class="px-6 py-4">节点同步矩阵 (Node Sync Matrix)</th>
            <th class="px-6 py-4">类型</th>
            <th class="px-6 py-4 text-right">操作</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-800/60 font-mono text-xs">
          <tr v-for="iso in isoList" :key="iso.id" class="hover:bg-slate-800/40">
            <td class="px-6 py-4 text-slate-500">{{ iso.id }}</td>
            <td class="px-6 py-4 font-sans font-bold text-white">{{ iso.platform || 'Linux' }}</td>
            <td class="px-6 py-4">
              <div class="font-bold text-white font-sans text-sm">{{ iso.name }}</div>
              <div class="text-xs text-slate-400 font-mono mt-0.5">{{ iso.source_file }}</div>
            </td>
            <td class="px-6 py-4 text-slate-300">{{ iso.size_gb || 2.5 }} GB</td>
            
            <!-- 核心：物理宿主机节点同步状态矩阵 -->
            <td class="px-6 py-4">
              <div class="flex flex-wrap items-center gap-2">
                <div v-for="sync in iso.node_syncs" :key="sync.id" class="flex items-center gap-1.5 bg-slate-950/80 px-2.5 py-1 rounded-lg border border-slate-800 text-[11px]">
                  <span class="font-sans text-slate-300 font-medium">节点-{{ sync.node_id }}:</span>
                  <span v-if="sync.status === 'ready'" class="text-emerald-400 flex items-center gap-1">
                    <span class="w-1.5 h-1.5 rounded-full bg-emerald-400"></span> 已就绪
                  </span>
                  <span v-else-if="sync.status === 'downloading'" class="text-indigo-400 flex items-center gap-1">
                    <span class="w-1.5 h-1.5 rounded-full bg-indigo-400 animate-pulse"></span> 拉取中 {{ sync.progress }}%
                  </span>
                  <span v-else class="text-slate-500 flex items-center gap-1">
                    <span class="w-1.5 h-1.5 rounded-full bg-slate-500"></span> 未同步
                  </span>
                </div>
              </div>
            </td>

            <td class="px-6 py-4 font-sans">
              <span v-if="iso.system_type === 0" class="px-2 py-0.5 rounded text-[11px] bg-indigo-950 text-indigo-400 border border-indigo-800/40">官方推荐</span>
              <span v-else class="px-2 py-0.5 rounded text-[11px] bg-slate-800 text-slate-400">自定义</span>
            </td>

            <td class="px-6 py-4 text-right font-sans">
              <button @click="openDownloadModal(iso)" class="text-indigo-400 hover:text-indigo-300 font-semibold mr-3">分发至节点</button>
              <button @click="deleteISO(iso.id)" class="text-rose-400 hover:underline">删除</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- 下载/分发镜像到指定物理宿主机弹窗 -->
    <div v-if="showDownloadModal" class="fixed inset-0 z-50 bg-black/60 backdrop-blur-sm flex items-center justify-center p-4">
      <div class="bg-slate-900 border border-slate-800 rounded-2xl p-6 w-full max-w-md space-y-4">
        <h3 class="font-bold text-white text-base">下载镜像到目标宿主机节点</h3>
        <p class="text-xs text-slate-400 font-mono">当前镜像: {{ selectedISO?.name }}</p>

        <div class="space-y-3 text-xs">
          <div>
            <label class="block text-slate-300 font-medium mb-1">选择目标物理宿主机 *</label>
            <select v-model="targetNodeId" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-mono">
              <option v-for="n in nodes" :key="n.id" :value="n.id">
                {{ n.name }} ({{ n.endpoint }})
              </option>
            </select>
          </div>
          <div class="p-3 rounded-lg bg-indigo-950/40 border border-indigo-800/40 text-[11px] text-slate-300">
            下发后，系统将自动在目标 PVE / ESXi 宿主机的 ISO 存储池中异步拉取该镜像，拉取完成后即可用于秒级克隆开机。
          </div>
        </div>

        <div class="flex items-center justify-end gap-2 pt-3 border-t border-slate-800">
          <button @click="showDownloadModal = false" class="px-4 py-2 bg-slate-800 text-slate-300 rounded-lg text-xs">取消</button>
          <button @click="submitDownloadToNode" class="px-4 py-2 bg-indigo-600 text-white rounded-lg text-xs font-semibold">开始异步下载</button>
        </div>
      </div>
    </div>

    <!-- 添加镜像模板弹窗 -->
    <div v-if="showCreateModal" class="fixed inset-0 z-50 bg-black/60 backdrop-blur-sm flex items-center justify-center p-4">
      <div class="bg-slate-900 border border-slate-800 rounded-2xl p-6 w-full max-w-md space-y-4">
        <h3 class="font-bold text-white text-base">添加镜像模板</h3>
        <div class="space-y-3 text-xs">
          <div>
            <label class="block text-slate-400 mb-1">操作系统平台 *</label>
            <input v-model="form.platform" type="text" placeholder="例如: Ubuntu / Windows" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-sans" />
          </div>
          <div>
            <label class="block text-slate-400 mb-1">镜像展示名称 *</label>
            <input v-model="form.name" type="text" placeholder="例如: Ubuntu 22.04 LTS x86_64" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-sans" />
          </div>
          <div>
            <label class="block text-slate-400 mb-1">模板/镜像文件名 (Source File) *</label>
            <input v-model="form.source_file" type="text" placeholder="ubuntu-22.04-cloudimg.img" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-mono" />
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="block text-slate-400 mb-1">文件大小 (GB)</label>
              <input v-model.number="form.size_gb" type="number" step="0.1" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-mono" />
            </div>
            <div>
              <label class="block text-slate-400 mb-1">默认登录用户</label>
              <input v-model="form.default_user" type="text" placeholder="root" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-mono" />
            </div>
          </div>
        </div>

        <div class="flex items-center justify-end gap-2 pt-3 border-t border-slate-800">
          <button @click="showCreateModal = false" class="px-4 py-2 bg-slate-800 text-slate-300 rounded-lg text-xs">取消</button>
          <button @click="createISO" class="px-4 py-2 bg-indigo-600 text-white rounded-lg text-xs font-semibold">保存录入</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { Plus } from 'lucide-vue-next'
import { api } from '../../api/client'

const isoList = ref<any[]>([])
const nodes = ref<any[]>([])
const showDownloadModal = ref(false)
const showCreateModal = ref(false)
const selectedISO = ref<any>(null)
const targetNodeId = ref<number>(1)

const form = ref({
  os_group_id: 1,
  platform: 'Ubuntu',
  name: '',
  source_file: '',
  size_gb: 2.5,
  default_user: 'root',
  type: 'cloud_init'
})

async function loadISOs() {
  try {
    const res: any = await api.getISOs()
    if (res.code === 0) {
      isoList.value = res.data || []
    }
  } catch (e) {
    //
  }
}

async function loadNodes() {
  try {
    const res: any = await api.getNodes()
    if (res.code === 0) {
      nodes.value = res.data || []
      if (nodes.value.length > 0) targetNodeId.value = nodes.value[0].id
    }
  } catch (e) {
    //
  }
}

function openDownloadModal(iso: any) {
  selectedISO.value = iso
  showDownloadModal.value = true
}

async function submitDownloadToNode() {
  try {
    const res: any = await api.downloadISOToNode(selectedISO.value.id, targetNodeId.value)
    showDownloadModal.value = false
    loadISOs()
    alert(res.message || '拉取任务已成功下发！')
  } catch (e: any) {
    alert(e.message || '下发失败')
  }
}

async function createISO() {
  if (!form.value.name || !form.value.source_file) {
    alert('请完整填写镜像名称与文件名！')
    return
  }
  try {
    await api.createISO(form.value)
    showCreateModal.value = false
    loadISOs()
    alert('镜像模板添加成功！')
  } catch (e: any) {
    alert(e.message || '添加失败')
  }
}

async function deleteISO(id: number) {
  if (!confirm('确定要删除该镜像模板吗？')) return
  try {
    await api.deleteISO(id)
    loadISOs()
  } catch (e: any) {
    alert(e.message || '删除失败')
  }
}

onMounted(() => {
  loadISOs()
  loadNodes()
})
</script>
