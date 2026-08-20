<template>
  <div class="space-y-6">
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-bold text-white tracking-tight">宿主机节点集群 (Hypervisor Nodes)</h1>
        <p class="text-sm text-slate-400 mt-1">纳管底层 Proxmox VE 与 VMware ESXi 物理宿主机及虚拟化池。</p>
      </div>
      <button @click="openCreateModal" class="px-4 py-2 bg-indigo-600 hover:bg-indigo-500 text-white rounded-xl text-sm font-semibold shadow-lg shadow-indigo-600/30 flex items-center gap-2 transition-all">
        <Plus class="w-4 h-4" />
        <span>接入新宿主机</span>
      </button>
    </div>

    <!-- 节点列表卡片 -->
    <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
      <div v-for="node in nodes" :key="node.id" class="p-6 rounded-2xl bg-slate-900 border border-slate-800 flex flex-col justify-between space-y-5 hover:border-slate-700 transition-all">
        <div>
          <div class="flex items-start justify-between">
            <div class="flex items-center gap-3">
              <div class="w-10 h-10 rounded-xl bg-slate-800 border border-slate-700 flex items-center justify-center font-bold text-xs text-indigo-400 font-mono">
                {{ (node.type || 'PVE').toUpperCase() }}
              </div>
              <div>
                <router-link :to="`/nodes/${node.id}`" class="font-bold text-white hover:text-indigo-400 transition-colors text-base flex items-center gap-1.5">
                  <span>{{ node.name }}</span>
                  <ExternalLink class="w-3.5 h-3.5 text-slate-500" />
                </router-link>
                <div class="text-xs text-slate-400 font-mono">{{ node.endpoint || node.public_ip }}</div>
              </div>
            </div>
            <span class="px-2.5 py-1 rounded-full text-xs font-semibold bg-emerald-950/60 text-emerald-400 border border-emerald-800/50 flex items-center gap-1.5">
              <span class="w-1.5 h-1.5 rounded-full bg-emerald-400"></span> 在线
            </span>
          </div>

          <!-- 硬件指标与存储规划 -->
          <div class="mt-6 space-y-3">
            <div>
              <div class="flex justify-between text-xs text-slate-400 mb-1">
                <span>CPU 逻辑核数 (Cores)</span>
                <span class="font-mono text-white">{{ node.total_cores || 64 }} 核</span>
              </div>
              <div class="w-full bg-slate-800 h-1.5 rounded-full overflow-hidden">
                <div class="bg-indigo-500 h-full rounded-full" style="width: 32%"></div>
              </div>
            </div>

            <div>
              <div class="flex justify-between text-xs text-slate-400 mb-1">
                <span>物理总内存 (RAM)</span>
                <span class="font-mono text-white">{{ ((node.total_memory_bytes || 128*1024*1024*1024) / 1024 / 1024 / 1024).toFixed(0) }} GiB</span>
              </div>
              <div class="w-full bg-slate-800 h-1.5 rounded-full overflow-hidden">
                <div class="bg-emerald-500 h-full rounded-full" style="width: 48%"></div>
              </div>
            </div>

            <div class="pt-2 text-xs font-mono text-slate-400 bg-slate-950/60 p-2.5 rounded-lg border border-slate-800 space-y-1">
              <div>系统存储池: <span class="text-slate-200">{{ node.system_storage || 'local-lvm' }}</span></div>
              <div>数据存储池: <span class="text-slate-200">{{ node.data_storage || 'local-zfs' }}</span></div>
            </div>
          </div>
        </div>

        <div class="pt-4 border-t border-slate-800 flex items-center justify-between text-xs text-slate-400 font-mono">
          <span>外网通信: {{ node.public_ip }}</span>
          <router-link :to="`/nodes/${node.id}`" class="text-indigo-400 hover:text-indigo-300 font-semibold font-sans">
            存储池与网桥 &rarr;
          </router-link>
        </div>
      </div>
    </div>

    <!-- 完整全功能【接入宿主机】弹窗 (Full Features Node Modal) -->
    <div v-if="showModal" class="fixed inset-0 z-50 bg-black/70 backdrop-blur-sm flex items-center justify-center p-4 overflow-y-auto">
      <div class="bg-slate-900 border border-slate-800 rounded-2xl w-full max-w-2xl shadow-2xl overflow-hidden my-8 flex flex-col max-h-[90vh]">
        <!-- 弹窗标题 -->
        <div class="p-5 border-b border-slate-800 flex items-center justify-between">
          <div class="flex items-center gap-2.5">
            <div class="w-8 h-8 rounded-lg bg-indigo-600/20 text-indigo-400 flex items-center justify-center font-bold text-sm">
              <Server class="w-4 h-4" />
            </div>
            <div>
              <h3 class="font-bold text-white text-base">接入新虚拟化宿主机 (Add Hypervisor Node)</h3>
              <p class="text-xs text-slate-400">配置 PVE / ESXi API 鉴权、SSH 远端凭据与底层物理存储池规划</p>
            </div>
          </div>
          <button @click="showModal = false" class="text-slate-400 hover:text-white text-lg font-mono">&times;</button>
        </div>

        <!-- 步骤分类 Tab -->
        <div class="flex items-center gap-2 border-b border-slate-800 px-6 pt-3 bg-slate-950/40">
          <button @click="activeTab = 'basic'" class="pb-2.5 px-3 text-xs font-semibold border-b-2 transition-colors"
                  :class="activeTab === 'basic' ? 'border-indigo-500 text-indigo-400' : 'border-transparent text-slate-400 hover:text-white'">
            1. 节点基础与 API 认证
          </button>
          <button @click="activeTab = 'ssh'" class="pb-2.5 px-3 text-xs font-semibold border-b-2 transition-colors"
                  :class="activeTab === 'ssh' ? 'border-indigo-500 text-indigo-400' : 'border-transparent text-slate-400 hover:text-white'">
            2. SSH 远程运维
          </button>
          <button @click="activeTab = 'storage'" class="pb-2.5 px-3 text-xs font-semibold border-b-2 transition-colors"
                  :class="activeTab === 'storage' ? 'border-indigo-500 text-indigo-400' : 'border-transparent text-slate-400 hover:text-white'">
            3. 底层存储池规划
          </button>
          <button @click="activeTab = 'proxy'" class="pb-2.5 px-3 text-xs font-semibold border-b-2 transition-colors"
                  :class="activeTab === 'proxy' ? 'border-indigo-500 text-indigo-400' : 'border-transparent text-slate-400 hover:text-white'">
            4. SOCKS5 代理中继
          </button>
        </div>

        <!-- 表单主体内容 (滚动区域) -->
        <div class="p-6 overflow-y-auto space-y-4 flex-1">
          <!-- Tab 1: 节点基础与 API 认证 -->
          <div v-if="activeTab === 'basic'" class="space-y-4 text-xs">
            <div class="grid grid-cols-2 gap-4">
              <div>
                <label class="block text-slate-300 font-medium mb-1">所属机房区域 (Region) *</label>
                <select v-model="form.region_id" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white">
                  <option v-for="a in areas" :key="a.id" :value="a.id">{{ a.name }} ({{ a.code }})</option>
                </select>
              </div>

              <div>
                <label class="block text-slate-300 font-medium mb-1">所属算力池分组 (Group)</label>
                <select v-model="form.group_id" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white">
                  <option :value="null">默认未分组</option>
                  <option v-for="g in groups" :key="g.id" :value="g.id">{{ g.name }}</option>
                </select>
              </div>
            </div>

            <div class="grid grid-cols-2 gap-4">
              <div>
                <label class="block text-slate-300 font-medium mb-1">节点展示名称 (Display Name) *</label>
                <input v-model="form.name" type="text" placeholder="例如: 华东-PVE-计算节点01" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white" />
              </div>

              <div>
                <label class="block text-slate-300 font-medium mb-1">虚拟化平台驱动类型 (Type) *</label>
                <select v-model="form.type" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono">
                  <option value="pve">Proxmox VE (PVE REST API)</option>
                  <option value="esxi">VMware ESXi (vSphere API)</option>
                </select>
              </div>
            </div>

            <div class="grid grid-cols-3 gap-4">
              <div class="col-span-2">
                <label class="block text-slate-300 font-medium mb-1">PVE 宿主机通信 IP (Node IP) *</label>
                <input v-model="form.public_ip" type="text" placeholder="例如: 103.21.10.2" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
              </div>
              <div>
                <label class="block text-slate-300 font-medium mb-1">API 端口 (Port)</label>
                <input v-model.number="form.port" type="number" placeholder="8006" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
              </div>
            </div>

            <div class="grid grid-cols-2 gap-4">
              <div>
                <label class="block text-slate-300 font-medium mb-1">PVE 内部节点名 (Hostname) *</label>
                <input v-model="form.pve_node_name" type="text" placeholder="默认: pve" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
              </div>

              <div>
                <label class="block text-slate-300 font-medium mb-1">API 用户名 (Auth User) *</label>
                <input v-model="form.auth_user" type="text" placeholder="root@pam 或 root@pam!token" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
              </div>
            </div>

            <div>
              <label class="block text-slate-300 font-medium mb-1">API Token 密钥 / 登录密码 (Secret) *</label>
              <input v-model="form.auth_secret" type="password" placeholder="请输入 PVE API Token 密钥或 Root 密码" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
            </div>
          </div>

          <!-- Tab 2: SSH 远程运维 -->
          <div v-else-if="activeTab === 'ssh'" class="space-y-4 text-xs">
            <p class="text-slate-400">SSH 账号用于底层网络网桥初始化、宿主机硬件监控指标收集与紧急远程控制。</p>

            <div class="grid grid-cols-3 gap-4">
              <div>
                <label class="block text-slate-300 font-medium mb-1">SSH 用户名</label>
                <input v-model="form.ssh_user" type="text" placeholder="root" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
              </div>
              <div>
                <label class="block text-slate-300 font-medium mb-1">SSH 端口</label>
                <input v-model.number="form.ssh_port" type="number" placeholder="22" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
              </div>
              <div>
                <label class="block text-slate-300 font-medium mb-1">SSH 密码</label>
                <input v-model="form.ssh_password" type="password" placeholder="请输入 SSH 密码" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
              </div>
            </div>
          </div>

          <!-- Tab 3: 底层存储池规划 (Storage Pools) -->
          <div v-else-if="activeTab === 'storage'" class="space-y-4 text-xs">
            <!-- 自动探测按钮 -->
            <div class="p-4 rounded-xl bg-indigo-950/40 border border-indigo-800/40 flex items-center justify-between">
              <div>
                <div class="font-bold text-white text-xs">物理存储池自动发现 (Auto Discovery)</div>
                <div class="text-[11px] text-slate-400 mt-0.5">点击向 PVE 宿主机下发探测指令，自动拉取物理磁盘与存储池列表</div>
              </div>
              <button @click="testAndDiscover" :disabled="testing" class="px-4 py-2 bg-indigo-600 hover:bg-indigo-500 disabled:opacity-50 text-white rounded-lg text-xs font-semibold flex items-center gap-1.5 shadow">
                <Radio class="w-3.5 h-3.5" :class="testing ? 'animate-spin' : ''" />
                <span>{{ testing ? '正在探测...' : '🔌 连接测试并自发现' }}</span>
              </button>
            </div>

            <div class="grid grid-cols-2 gap-4">
              <div>
                <label class="block text-slate-300 font-medium mb-1">系统盘存储池 (System Storage) *</label>
                <select v-if="discoveredStorages.length > 0" v-model="form.system_storage" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono">
                  <option v-for="s in discoveredStorages" :key="s" :value="s">{{ s }}</option>
                </select>
                <input v-else v-model="form.system_storage" type="text" placeholder="例如: local-lvm 或 local-zfs" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
              </div>

              <div>
                <label class="block text-slate-300 font-medium mb-1">数据盘存储池 (Data Storage) *</label>
                <select v-if="discoveredStorages.length > 0" v-model="form.data_storage" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono">
                  <option v-for="s in discoveredStorages" :key="s" :value="s">{{ s }}</option>
                </select>
                <input v-else v-model="form.data_storage" type="text" placeholder="例如: local-lvm 或 local-zfs" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
              </div>
            </div>

            <div class="grid grid-cols-2 gap-4">
              <div>
                <label class="block text-slate-300 font-medium mb-1">备份存储池 (Backup Storage)</label>
                <input v-model="form.backup_storage" type="text" placeholder="默认: local" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
              </div>

              <div>
                <label class="block text-slate-300 font-medium mb-1">EFI 引导存储位置</label>
                <input v-model="form.efi_storage" type="text" placeholder="默认: local-lvm" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
              </div>
            </div>

            <div class="grid grid-cols-2 gap-4">
              <div>
                <label class="block text-slate-300 font-medium mb-1">ISO 镜像存储目录</label>
                <input v-model="form.iso_dir" type="text" placeholder="/var/lib/vz/template/iso" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
              </div>

              <div>
                <label class="block text-slate-300 font-medium mb-1">LXC 容器模板目录</label>
                <input v-model="form.lxc_dir" type="text" placeholder="/var/lib/vz/template/cache" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
              </div>
            </div>
          </div>

          <!-- Tab 4: SOCKS5 代理中继 -->
          <div v-else-if="activeTab === 'proxy'" class="space-y-4 text-xs">
            <div class="flex items-center justify-between p-3.5 rounded-xl bg-slate-800/50 border border-slate-700">
              <div>
                <div class="font-bold text-white">启用 SOCKS5 代理通信</div>
                <div class="text-slate-400 text-[11px]">当 PVE 宿主机位于隔离内网或需要通过中继节点访问时启用</div>
              </div>
              <input v-model="form.proxy_enabled" type="checkbox" class="w-4 h-4 rounded text-indigo-600" />
            </div>

            <div v-if="form.proxy_enabled" class="space-y-3 pt-2">
              <div class="grid grid-cols-3 gap-3">
                <div class="col-span-2">
                  <label class="block text-slate-300 font-medium mb-1">代理服务器 IP / 地址</label>
                  <input v-model="form.proxy_address" type="text" placeholder="1.2.3.4" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
                </div>
                <div>
                  <label class="block text-slate-300 font-medium mb-1">代理端口</label>
                  <input v-model="form.proxy_port" type="text" placeholder="1080" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
                </div>
              </div>

              <div class="grid grid-cols-2 gap-3">
                <div>
                  <label class="block text-slate-300 font-medium mb-1">代理认证用户名</label>
                  <input v-model="form.proxy_user" type="text" placeholder="如无留空" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
                </div>
                <div>
                  <label class="block text-slate-300 font-medium mb-1">代理认证密码</label>
                  <input v-model="form.proxy_password" type="password" placeholder="如无留空" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- 弹窗底部操作按钮 -->
        <div class="p-4 border-t border-slate-800 bg-slate-950/60 flex items-center justify-between">
          <button @click="testAndDiscover" class="px-3.5 py-2 bg-slate-800 hover:bg-slate-700 text-slate-300 rounded-xl text-xs font-semibold flex items-center gap-1.5 transition-colors">
            <Radio class="w-3.5 h-3.5" />
            <span>网络与 API 连通性测试</span>
          </button>

          <div class="flex items-center gap-2">
            <button @click="showModal = false" class="px-4 py-2 bg-slate-800 hover:bg-slate-700 text-slate-300 rounded-xl text-xs font-medium transition-colors">取消</button>
            <button @click="createNode" :disabled="submitting" class="px-6 py-2 bg-indigo-600 hover:bg-indigo-500 disabled:opacity-50 text-white rounded-xl text-xs font-semibold shadow-lg shadow-indigo-600/30 transition-all">
              {{ submitting ? '正在接入...' : '确认接入物理节点' }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { Plus, ExternalLink, Server, Radio } from 'lucide-vue-next'
import { api } from '../../api/client'

const nodes = ref<any[]>([])
const areas = ref<any[]>([])
const groups = ref<any[]>([])

const showModal = ref(false)
const activeTab = ref<'basic' | 'ssh' | 'storage' | 'proxy'>('basic')
const testing = ref(false)
const submitting = ref(false)
const discoveredStorages = ref<string[]>([])

const form = ref({
  region_id: 1,
  group_id: null as number | null,
  name: '',
  type: 'pve',
  public_ip: '',
  port: 8006,
  pve_node_name: 'pve',
  auth_user: 'root@pam',
  auth_secret: '',
  ssh_user: 'root',
  ssh_port: 22,
  ssh_password: '',
  system_storage: 'local-lvm',
  data_storage: 'local-lvm',
  backup_storage: 'local',
  efi_storage: 'local-lvm',
  iso_dir: '/var/lib/vz/template/iso',
  lxc_dir: '/var/lib/vz/template/cache',
  proxy_enabled: false,
  proxy_address: '',
  proxy_port: '1080',
  proxy_user: '',
  proxy_password: ''
})

async function openCreateModal() {
  showModal.value = true
  activeTab.value = 'basic'
  try {
    const aRes: any = await api.getAreas()
    if (aRes.code === 0) areas.value = aRes.data || []
    const gRes: any = await api.getNodeGroups()
    if (gRes.code === 0) groups.value = gRes.data || []
  } catch (e) {
    //
  }
}

async function loadNodes() {
  try {
    const res: any = await api.getNodes()
    if (res.code === 0) {
      nodes.value = res.data || []
    }
  } catch (e) {
    //
  }
}

async function testAndDiscover() {
  if (!form.value.public_ip) {
    alert('请先输入宿主机通信 IP！')
    return
  }
  testing.value = true
  try {
    const res: any = await api.testNodeConnection({
      type: form.value.type,
      ip: form.value.public_ip,
      port: String(form.value.port),
      pve_node_name: form.value.pve_node_name,
      auth_user: form.value.auth_user,
      auth_secret: form.value.auth_secret,
      ssh_user: form.value.ssh_user,
      ssh_port: String(form.value.ssh_port),
      ssh_password: form.value.ssh_password
    })
    if (res.code === 0) {
      alert(res.message)
      if (res.data?.storages && res.data.storages.length > 0) {
        discoveredStorages.value = res.data.storages
        form.value.system_storage = res.data.storages[0]
        form.value.data_storage = res.data.storages[1] || res.data.storages[0]
      }
    }
  } catch (e: any) {
    alert('探测失败: ' + (e.message || e))
  } finally {
    testing.value = false
  }
}

async function createNode() {
  if (!form.value.name || !form.value.public_ip) {
    alert('请填写节点名称与通信 IP！')
    return
  }
  submitting.value = true
  try {
    const payload = {
      ...form.value,
      endpoint: `https://${form.value.public_ip}:${form.value.port}`,
      proxy_enabled: form.value.proxy_enabled ? 1 : 0
    }
    await api.createNode(payload)
    showModal.value = false
    loadNodes()
    alert('宿主机物理节点已成功录入！')
  } catch (e: any) {
    alert(e.message || '录入失败')
  } finally {
    submitting.value = false
  }
}

onMounted(() => {
  loadNodes()
})
</script>
