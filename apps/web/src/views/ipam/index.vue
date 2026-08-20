<template>
  <div class="space-y-6">
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-bold text-white tracking-tight">IPAM 网络与 IP 端管理 (IP Address Management)</h1>
        <p class="text-sm text-slate-400 mt-1">规划多可用区 IPv4 / IPv6 网段、子网掩码、网关路由与 IP 资源池分组。</p>
      </div>
      <div class="flex items-center gap-3">
        <button @click="showGroupModal = true" class="px-4 py-2 bg-slate-800 hover:bg-slate-700 text-slate-200 border border-slate-700 rounded-xl text-sm font-semibold flex items-center gap-2 transition-all">
          <Layers class="w-4 h-4" />
          <span>IP 分组管理</span>
        </button>
        <button @click="openCreateSubnet" class="px-4 py-2 bg-indigo-600 hover:bg-indigo-500 text-white rounded-xl text-sm font-semibold shadow-lg shadow-indigo-600/30 flex items-center gap-2 transition-all">
          <Plus class="w-4 h-4" />
          <span>添加网段分组</span>
        </button>
      </div>
    </div>

    <!-- IPv4 / IPv6 协议切换 -->
    <div class="flex items-center gap-2 border-b border-slate-800 pb-2">
      <button @click="switchTab('ipv4')" 
              class="px-4 py-2 text-sm font-semibold rounded-xl transition-all"
              :class="activeTab === 'ipv4' ? 'bg-indigo-600/20 text-indigo-400 border border-indigo-500/40' : 'text-slate-400 hover:text-white'">
        IPv4 网段池
      </button>
      <button @click="switchTab('ipv6')" 
              class="px-4 py-2 text-sm font-semibold rounded-xl transition-all"
              :class="activeTab === 'ipv6' ? 'bg-indigo-600/20 text-indigo-400 border border-indigo-500/40' : 'text-slate-400 hover:text-white'">
        IPv6 骨干网段
      </button>
    </div>

    <!-- 网段列表表格 (一级页面) -->
    <div class="rounded-2xl bg-slate-900 border border-slate-800 overflow-hidden">
      <table class="w-full text-left text-sm text-slate-300">
        <thead class="bg-slate-800/60 text-xs font-semibold text-slate-400 uppercase border-b border-slate-800">
          <tr>
            <th class="px-6 py-4">ID</th>
            <th class="px-6 py-4">网段名称 / CIDR (点击进入明细)</th>
            <th class="px-6 py-4">网关 / 掩码</th>
            <th class="px-6 py-4">总量</th>
            <th class="px-6 py-4">已分配</th>
            <th class="px-6 py-4">锁定</th>
            <th class="px-6 py-4">空闲可用</th>
            <th class="px-6 py-4">所属区域</th>
            <th class="px-6 py-4 text-right">操作</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-800/60 font-mono text-xs">
          <tr v-for="s in subnets" :key="s.id" class="hover:bg-slate-800/40">
            <td class="px-6 py-4 text-slate-500">{{ s.id }}</td>
            <td class="px-6 py-4">
              <router-link :to="`/ipam/subnets/${s.id}`" class="font-bold text-white hover:text-indigo-400 flex items-center gap-1.5 transition-colors font-sans text-sm">
                <span>{{ s.name }}</span>
                <ChevronRight class="w-4 h-4 text-slate-500" />
              </router-link>
              <div class="text-xs text-indigo-400 font-mono mt-0.5">{{ s.cidr }}</div>
            </td>
            <td class="px-6 py-4 text-slate-400">
              <div>网关: {{ s.gateway }}</div>
              <div class="text-slate-500">掩码: {{ s.netmask }}</div>
            </td>
            <td class="px-6 py-4 text-white font-bold">{{ s.total_ips || 254 }}</td>
            <td class="px-6 py-4 text-indigo-400">{{ s.used_ips || 0 }}</td>
            <td class="px-6 py-4 text-amber-400">{{ s.locked_ips || 0 }}</td>
            <td class="px-6 py-4 text-emerald-400 font-bold">{{ s.free_ips || (s.total_ips - s.used_ips) }}</td>
            <td class="px-6 py-4 font-sans text-slate-300">{{ s.region?.name || '华东一区' }}</td>
            <td class="px-6 py-4 text-right font-sans">
              <router-link :to="`/ipam/subnets/${s.id}`" class="text-indigo-400 hover:text-indigo-300 font-semibold mr-3">
                IP 明细池 &rarr;
              </router-link>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- 添加网段弹窗 -->
    <div v-if="showSubnetModal" class="fixed inset-0 z-50 bg-black/60 backdrop-blur-sm flex items-center justify-center p-4">
      <div class="bg-slate-900 border border-slate-800 rounded-2xl p-6 w-full max-w-lg space-y-4">
        <h3 class="font-bold text-white text-base">添加新网段 (Add Subnet)</h3>
        <div class="space-y-3 text-xs">
          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="block text-slate-400 mb-1">所属机房区域 *</label>
              <select v-model="subnetForm.region_id" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-sans">
                <option v-for="a in areas" :key="a.id" :value="a.id">{{ a.name }}</option>
              </select>
            </div>
            <div>
              <label class="block text-slate-400 mb-1">网段类型</label>
              <select v-model="subnetForm.subnet_type" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-sans">
                <option value="public">公网 BGP 骨干网</option>
                <option value="nat">内网 NAT 网段</option>
                <option value="private">专线私有网络</option>
              </select>
            </div>
          </div>

          <div>
            <label class="block text-slate-400 mb-1">网段别名 (Name) *</label>
            <input v-model="subnetForm.name" type="text" placeholder="例如: 华东BGP精品网段 103.21.10.0/24" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white" />
          </div>

          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="block text-slate-400 mb-1">CIDR 网段格式 *</label>
              <input v-model="subnetForm.cidr" type="text" placeholder="103.21.10.0/24" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-mono" />
            </div>
            <div>
              <label class="block text-slate-400 mb-1">网关地址 (Gateway) *</label>
              <input v-model="subnetForm.gateway" type="text" placeholder="103.21.10.1" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-mono" />
            </div>
          </div>

          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="block text-slate-400 mb-1">子网掩码 (Netmask) *</label>
              <input v-model="subnetForm.netmask" type="text" placeholder="255.255.255.0" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-mono" />
            </div>
            <div>
              <label class="block text-slate-400 mb-1">广播地址 (Broadcast)</label>
              <input v-model="subnetForm.broadcast" type="text" placeholder="103.21.10.255" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-mono" />
            </div>
          </div>

          <div class="grid grid-cols-3 gap-3">
            <div>
              <label class="block text-slate-400 mb-1">首选 DNS</label>
              <input v-model="subnetForm.dns_primary" type="text" placeholder="8.8.8.8" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-mono" />
            </div>
            <div>
              <label class="block text-slate-400 mb-1">备用 DNS</label>
              <input v-model="subnetForm.dns_secondary" type="text" placeholder="1.1.1.1" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-mono" />
            </div>
            <div>
              <label class="block text-slate-400 mb-1">VLAN Tag</label>
              <input v-model.number="subnetForm.vlan_id" type="number" placeholder="如无留空" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-mono" />
            </div>
          </div>
        </div>

        <div class="flex items-center justify-end gap-2 pt-3 border-t border-slate-800">
          <button @click="showSubnetModal = false" class="px-4 py-2 bg-slate-800 text-slate-300 rounded-lg text-xs">取消</button>
          <button @click="createSubnet" class="px-4 py-2 bg-indigo-600 text-white rounded-lg text-xs font-semibold">确认添加网段</button>
        </div>
      </div>
    </div>

    <!-- IP 分组管理弹窗 -->
    <div v-if="showGroupModal" class="fixed inset-0 z-50 bg-black/60 backdrop-blur-sm flex items-center justify-center p-4">
      <div class="bg-slate-900 border border-slate-800 rounded-2xl p-6 w-full max-w-md space-y-4">
        <h3 class="font-bold text-white text-base">新建 IP 业务分组</h3>
        <div class="space-y-3 text-xs">
          <div>
            <label class="block text-slate-400 mb-1">分组名称 *</label>
            <input v-model="groupForm.name" type="text" placeholder="例如: 华东高防 IP 业务池" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white" />
          </div>
          <div>
            <label class="block text-slate-400 mb-1">描述说明</label>
            <input v-model="groupForm.description" type="text" placeholder="描述分组用途" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white" />
          </div>
        </div>

        <div class="flex items-center justify-end gap-2 pt-3 border-t border-slate-800">
          <button @click="showGroupModal = false" class="px-4 py-2 bg-slate-800 text-slate-300 rounded-lg text-xs">取消</button>
          <button @click="createGroup" class="px-4 py-2 bg-indigo-600 text-white rounded-lg text-xs font-semibold">保存分组</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { Plus, Layers, ChevronRight } from 'lucide-vue-next'
import { api } from '../../api/client'

const activeTab = ref<'ipv4' | 'ipv6'>('ipv4')
const subnets = ref<any[]>([])
const areas = ref<any[]>([])
const showSubnetModal = ref(false)
const showGroupModal = ref(false)

const subnetForm = ref({
  region_id: 1,
  subnet_type: 'public',
  name: '',
  cidr: '',
  gateway: '',
  netmask: '255.255.255.0',
  broadcast: '',
  dns_primary: '8.8.8.8',
  dns_secondary: '1.1.1.1',
  vlan_id: null as number | null,
  ip_type: 'ipv4'
})

const groupForm = ref({
  name: '',
  description: ''
})

function switchTab(t: 'ipv4' | 'ipv6') {
  activeTab.value = t
  subnetForm.value.ip_type = t
  loadSubnets()
}

async function loadSubnets() {
  try {
    const res: any = await api.getSubnets(activeTab.value)
    if (res.code === 0) {
      subnets.value = res.data || []
    }
  } catch (e) {
    //
  }
}

async function openCreateSubnet() {
  showSubnetModal.value = true
  try {
    const res: any = await api.getAreas()
    if (res.code === 0) areas.value = res.data || []
  } catch (e) {
    //
  }
}

async function createSubnet() {
  if (!subnetForm.value.name || !subnetForm.value.cidr || !subnetForm.value.gateway) {
    alert('请完整填写网段名称、CIDR 和网关！')
    return
  }
  try {
    await api.createSubnet(subnetForm.value)
    showSubnetModal.value = false
    loadSubnets()
    alert('网段创建成功！')
  } catch (e: any) {
    alert(e.message || '创建失败')
  }
}

async function createGroup() {
  if (!groupForm.value.name) {
    alert('请填写分组名称！')
    return
  }
  try {
    await api.createIPGroup(groupForm.value)
    showGroupModal.value = false
    alert('IP 分组创建成功！')
  } catch (e: any) {
    alert(e.message || '创建失败')
  }
}

onMounted(() => {
  loadSubnets()
})
</script>
