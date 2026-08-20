<template>
  <div class="space-y-6">
    <!-- 面包屑与顶部标题 -->
    <div class="flex items-center justify-between">
      <div>
        <div class="flex items-center gap-2 text-xs text-slate-400 mb-1">
          <router-link to="/ipam" class="hover:text-white transition-colors">IPAM 网络管理</router-link>
          <span>/</span>
          <span class="text-indigo-400">网段 IP 明细池</span>
        </div>
        <h1 class="text-2xl font-bold text-white tracking-tight">{{ subnet?.name || '网段详情' }}</h1>
        <div class="text-xs text-slate-400 font-mono mt-1">CIDR: {{ subnet?.cidr }} | 网关: {{ subnet?.gateway }} | 掩码: {{ subnet?.netmask }}</div>
      </div>
      <div class="flex items-center gap-3">
        <button @click="showSingleModal = true" class="px-4 py-2 bg-slate-800 hover:bg-slate-700 text-slate-200 border border-slate-700 rounded-xl text-sm font-semibold flex items-center gap-2">
          <Plus class="w-4 h-4" />
          <span>添加单个 IP</span>
        </button>
        <button @click="showBatchModal = true" class="px-4 py-2 bg-indigo-600 hover:bg-indigo-500 text-white rounded-xl text-sm font-semibold shadow-md shadow-indigo-600/30 flex items-center gap-2">
          <Zap class="w-4 h-4" />
          <span>批量生成 IP</span>
        </button>
      </div>
    </div>

    <!-- 搜索与状态筛选栏 -->
    <div class="p-4 rounded-2xl bg-slate-900 border border-slate-800 flex flex-col sm:flex-row items-center justify-between gap-4">
      <div class="flex items-center gap-3 w-full sm:w-auto">
        <div class="relative w-72">
          <Search class="w-4 h-4 absolute left-3 top-1/2 -translate-y-1/2 text-slate-500" />
          <input 
            v-model="searchQuery"
            @keyup.enter="loadIPs"
            type="text" 
            placeholder="按 IP 地址 / 绑定主机名搜索..." 
            class="w-full bg-slate-800 border border-slate-700 rounded-xl pl-9 pr-4 py-1.5 text-xs text-white placeholder-slate-500 font-mono"
          />
        </div>
        <select v-model="statusFilter" @change="loadIPs" class="px-3 py-1.5 bg-slate-800 rounded-xl border border-slate-700 text-xs text-white">
          <option value="">全部状态</option>
          <option value="0">🟢 空闲可用</option>
          <option value="1">🔵 已绑定实例</option>
          <option value="3">🟡 维护锁定</option>
          <option value="2">🟣 网关保留</option>
        </select>
        <button @click="loadIPs" class="px-3 py-1.5 bg-slate-800 hover:bg-slate-700 text-slate-300 rounded-xl text-xs">搜索</button>
      </div>

      <div class="text-xs text-slate-400 font-mono">
        共计 <span class="text-white font-bold">{{ ipList.length }}</span> 个 IP 地址
      </div>
    </div>

    <!-- IP 明细表格 (二级页核心) -->
    <div class="rounded-2xl bg-slate-900 border border-slate-800 overflow-hidden">
      <table class="w-full text-left text-sm text-slate-300">
        <thead class="bg-slate-800/60 text-xs font-semibold text-slate-400 uppercase border-b border-slate-800">
          <tr>
            <th class="px-6 py-4">ID</th>
            <th class="px-6 py-4">状态</th>
            <th class="px-6 py-4">IP 地址</th>
            <th class="px-6 py-4">绑定主机名 (点击直达)</th>
            <th class="px-6 py-4">MAC 地址</th>
            <th class="px-6 py-4">分配用户</th>
            <th class="px-6 py-4">VLAN Tag</th>
            <th class="px-6 py-4">备注说明</th>
            <th class="px-6 py-4 text-right">操作</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-800/60 font-mono text-xs">
          <tr v-for="ip in ipList" :key="ip.id" class="hover:bg-slate-800/40">
            <td class="px-6 py-4 text-slate-500">{{ ip.id }}</td>
            <td class="px-6 py-4">
              <span v-if="ip.status === 0" class="px-2 py-0.5 rounded text-[11px] bg-emerald-950/60 text-emerald-400 border border-emerald-800/50">空闲可用</span>
              <span v-else-if="ip.status === 1" class="px-2 py-0.5 rounded text-[11px] bg-indigo-950/60 text-indigo-400 border border-indigo-800/50">已绑定</span>
              <span v-else-if="ip.status === 3" class="px-2 py-0.5 rounded text-[11px] bg-amber-950/60 text-amber-400 border border-amber-800/50">锁定</span>
              <span v-else class="px-2 py-0.5 rounded text-[11px] bg-purple-950/60 text-purple-400 border border-purple-800/50">网关保留</span>
            </td>
            <td class="px-6 py-4 font-bold text-white">{{ ip.ip_address }}</td>
            <td class="px-6 py-4 font-sans">
              <router-link v-if="ip.assigned_vm_id || ip.assigned_host" :to="`/instances/${ip.assigned_vm_id || 100}`" class="text-indigo-400 hover:underline">
                {{ ip.assigned_host || '已绑定实例' }}
              </router-link>
              <span v-else class="text-slate-500">-</span>
            </td>
            <td class="px-6 py-4 text-slate-400">{{ ip.mac_address || '-' }}</td>
            <td class="px-6 py-4 text-slate-300 font-sans">{{ ip.assigned_user || '-' }}</td>
            <td class="px-6 py-4 text-slate-400">{{ ip.vlan_tag || '-' }}</td>
            <td class="px-6 py-4 text-slate-400 font-sans">{{ ip.notes || '-' }}</td>
            <td class="px-6 py-4 text-right font-sans">
              <button @click="openEditModal(ip)" class="text-indigo-400 hover:text-indigo-300 font-semibold mr-3">编辑</button>
              <button v-if="ip.status !== 1" @click="deleteIP(ip.id)" class="text-rose-400 hover:underline">释放</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- 单条添加 IP 弹窗 -->
    <div v-if="showSingleModal" class="fixed inset-0 z-50 bg-black/60 backdrop-blur-sm flex items-center justify-center p-4">
      <div class="bg-slate-900 border border-slate-800 rounded-2xl p-6 w-full max-w-md space-y-4">
        <h3 class="font-bold text-white text-base">添加单个 IP 地址</h3>
        <div class="space-y-3 text-xs">
          <div>
            <label class="block text-slate-400 mb-1">IP 地址 *</label>
            <input v-model="singleForm.ip_address" type="text" placeholder="例如: 103.21.10.120" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-mono" />
          </div>
          <div>
            <label class="block text-slate-400 mb-1">MAC 地址 (可选)</label>
            <input v-model="singleForm.mac_address" type="text" placeholder="52:54:00:xx:xx:xx" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-mono" />
          </div>
          <div>
            <label class="block text-slate-400 mb-1">备注说明</label>
            <input v-model="singleForm.notes" type="text" placeholder="例如: 专用于反向代理节点" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white" />
          </div>
        </div>

        <div class="flex items-center justify-end gap-2 pt-3 border-t border-slate-800">
          <button @click="showSingleModal = false" class="px-4 py-2 bg-slate-800 text-slate-300 rounded-lg text-xs">取消</button>
          <button @click="createSingleIP" class="px-4 py-2 bg-indigo-600 text-white rounded-lg text-xs font-semibold">保存录入</button>
        </div>
      </div>
    </div>

    <!-- 批量连续生成 IP 弹窗 -->
    <div v-if="showBatchModal" class="fixed inset-0 z-50 bg-black/60 backdrop-blur-sm flex items-center justify-center p-4">
      <div class="bg-slate-900 border border-slate-800 rounded-2xl p-6 w-full max-w-md space-y-4">
        <h3 class="font-bold text-white text-base">批量生成连续可用 IP</h3>
        <div class="space-y-3 text-xs">
          <div>
            <label class="block text-slate-400 mb-1">起始 IP 地址 *</label>
            <input v-model="batchForm.start_ip" type="text" placeholder="例如: 103.21.10.10" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-mono" />
          </div>
          <div>
            <label class="block text-slate-400 mb-1">生成数量 (Count) *</label>
            <input v-model.number="batchForm.count" type="number" min="1" max="254" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-mono" />
          </div>
          <div class="flex items-center gap-2 pt-2">
            <input v-model="batchForm.exclude_gateway" type="checkbox" id="ex_gw" class="rounded bg-slate-800" />
            <label for="ex_gw" class="text-slate-300">自动排除网关与网络号地址</label>
          </div>
        </div>

        <div class="flex items-center justify-end gap-2 pt-3 border-t border-slate-800">
          <button @click="showBatchModal = false" class="px-4 py-2 bg-slate-800 text-slate-300 rounded-lg text-xs">取消</button>
          <button @click="submitBatchGenerate" class="px-4 py-2 bg-indigo-600 text-white rounded-lg text-xs font-semibold">开始连续生成</button>
        </div>
      </div>
    </div>

    <!-- 编辑 IP 弹窗 -->
    <div v-if="showEditModal" class="fixed inset-0 z-50 bg-black/60 backdrop-blur-sm flex items-center justify-center p-4">
      <div class="bg-slate-900 border border-slate-800 rounded-2xl p-6 w-full max-w-md space-y-4">
        <h3 class="font-bold text-white text-base">编辑 IP 信息 - {{ editForm.ip_address }}</h3>
        <div class="space-y-3 text-xs">
          <div>
            <label class="block text-slate-400 mb-1">MAC 地址</label>
            <input v-model="editForm.mac_address" type="text" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-mono" />
          </div>
          <div>
            <label class="block text-slate-400 mb-1">IP 状态</label>
            <select v-model.number="editForm.status" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white">
              <option :value="0">🟢 空闲可用</option>
              <option :value="1">🔵 已绑定实例</option>
              <option :value="3">🟡 维护锁定</option>
              <option :value="2">🟣 网关保留</option>
            </select>
          </div>
          <div>
            <label class="block text-slate-400 mb-1">备注说明</label>
            <input v-model="editForm.notes" type="text" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white" />
          </div>
        </div>

        <div class="flex items-center justify-end gap-2 pt-3 border-t border-slate-800">
          <button @click="showEditModal = false" class="px-4 py-2 bg-slate-800 text-slate-300 rounded-lg text-xs">取消</button>
          <button @click="submitEditIP" class="px-4 py-2 bg-indigo-600 text-white rounded-lg text-xs font-semibold">保存修改</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { Plus, Zap, Search } from 'lucide-vue-next'
import { api } from '../../api/client'

const route = useRoute()
const subnetId = Number(route.params.id)

const subnet = ref<any>(null)
const ipList = ref<any[]>([])
const searchQuery = ref('')
const statusFilter = ref('')

const showSingleModal = ref(false)
const showBatchModal = ref(false)
const showEditModal = ref(false)

const singleForm = ref({
  ip_address: '',
  mac_address: '',
  notes: ''
})

const batchForm = ref({
  start_ip: '',
  count: 10,
  exclude_gateway: true
})

const editForm = ref({
  id: 0,
  ip_address: '',
  mac_address: '',
  status: 0,
  vlan_tag: null,
  notes: ''
})

async function loadSubnetDetails() {
  try {
    const res: any = await api.getSubnetDetails(subnetId)
    if (res.code === 0) {
      subnet.value = res.data
    }
  } catch (e) {
    //
  }
}

async function loadIPs() {
  try {
    const res: any = await api.getSubnetIPs(subnetId, {
      search: searchQuery.value,
      status: statusFilter.value
    })
    if (res.code === 0) {
      ipList.value = res.data || []
    }
  } catch (e) {
    //
  }
}

async function createSingleIP() {
  if (!singleForm.value.ip_address) {
    alert('请填写 IP 地址！')
    return
  }
  try {
    await api.addSingleIP(subnetId, singleForm.value)
    showSingleModal.value = false
    singleForm.value.ip_address = ''
    loadIPs()
    alert('IP 地址录入成功！')
  } catch (e: any) {
    alert(e.message || '录入失败')
  }
}

async function submitBatchGenerate() {
  if (!batchForm.value.start_ip) {
    alert('请填写起始 IP 地址！')
    return
  }
  try {
    const res: any = await api.batchGenerateIPs(subnetId, batchForm.value)
    showBatchModal.value = false
    loadIPs()
    alert(res.message || '批量生成成功！')
  } catch (e: any) {
    alert(e.message || '生成失败')
  }
}

function openEditModal(ip: any) {
  editForm.value = { ...ip }
  showEditModal.value = true
}

async function submitEditIP() {
  try {
    await api.updateIP(editForm.value.id, editForm.value)
    showEditModal.value = false
    loadIPs()
    alert('IP 信息已保存！')
  } catch (e: any) {
    alert(e.message || '保存失败')
  }
}

async function deleteIP(id: number) {
  if (!confirm('确定要释放删除该 IP 吗？')) return
  try {
    await api.deleteIP(id)
    loadIPs()
  } catch (e: any) {
    alert(e.message || '删除失败')
  }
}

onMounted(() => {
  loadSubnetDetails()
  loadIPs()
})
</script>
