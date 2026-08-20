<template>
  <div class="max-w-5xl mx-auto space-y-8">
    <div>
      <div class="flex items-center gap-2 text-xs text-slate-400 mb-2">
        <router-link to="/instances" class="hover:text-white transition-colors">实例列表</router-link>
        <span>/</span>
        <span class="text-indigo-400">开通云实例</span>
      </div>
      <h1 class="text-2xl font-bold text-white tracking-tight">开通云实例 (Provision Virtual Machine)</h1>
      <p class="text-sm text-slate-400 mt-1">支持预设套餐一键订购与自定义硬件虚拟化、公网/内网 IPAM 及 Cloud-Init 全参数定制。</p>
    </div>

    <!-- 表单步骤与配置主体 -->
    <div class="space-y-6">
      <!-- 1. 部署地域与目标宿主机 -->
      <div class="p-6 rounded-2xl bg-slate-900 border border-slate-800 space-y-4">
        <h3 class="font-bold text-white text-base flex items-center gap-2">
          <span class="w-6 h-6 rounded-full bg-indigo-600/20 text-indigo-400 flex items-center justify-center text-xs">1</span>
          <span>选择部署区域与宿主机集群 (Region & Hypervisor)</span>
        </h3>
        
        <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
          <div v-for="region in regions" :key="region.id"
               @click="selectRegion(region)"
               class="p-4 rounded-xl border cursor-pointer transition-all flex flex-col justify-between"
               :class="form.region_id === region.id ? 'bg-indigo-600/10 border-indigo-500 shadow-lg shadow-indigo-500/10 ring-1 ring-indigo-500' : 'bg-slate-800/40 border-slate-700/60 hover:border-slate-600'">
            <div class="flex items-center gap-3">
              <span class="text-2xl">🌐</span>
              <div>
                <div class="font-semibold text-white text-sm">{{ region.name }}</div>
                <div class="text-xs text-slate-400 font-mono">{{ region.code }} ({{ region.city }})</div>
              </div>
            </div>
            <span class="mt-3 text-[11px] text-emerald-400 font-mono">BGP 精品直连骨干网</span>
          </div>
        </div>

        <!-- 选择该区域下的具体物理宿主机 -->
        <div class="pt-2">
          <label class="block text-xs font-medium text-slate-300 mb-1.5">分配物理宿主机节点 (Target Node) *</label>
          <select v-model="form.node_id" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono text-xs">
            <option v-for="n in nodes" :key="n.id" :value="n.id">
              {{ n.name }} - [{{ (n.type || 'PVE').toUpperCase() }}] {{ n.endpoint }} (物理CPU: {{ n.total_cores }}核 / 内存: {{ ((n.total_memory_bytes || 128*1024*1024*1024)/1024/1024/1024).toFixed(0) }}GB)
            </option>
          </select>
        </div>
      </div>

      <!-- 2. 算力规格选择：套餐快速订购 vs 自定义参数 -->
      <div class="p-6 rounded-2xl bg-slate-900 border border-slate-800 space-y-4">
        <div class="flex items-center justify-between">
          <h3 class="font-bold text-white text-base flex items-center gap-2">
            <span class="w-6 h-6 rounded-full bg-indigo-600/20 text-indigo-400 flex items-center justify-center text-xs">2</span>
            <span>算力规格与虚拟化参数 (Compute & Virtualization)</span>
          </h3>

          <div class="flex items-center gap-1 bg-slate-800 p-1 rounded-xl border border-slate-700 text-xs">
            <button @click="computeMode = 'preset'" class="px-3 py-1 rounded-lg transition-colors font-medium"
                    :class="computeMode === 'preset' ? 'bg-indigo-600 text-white shadow' : 'text-slate-400 hover:text-white'">
              预设套餐选购
            </button>
            <button @click="computeMode = 'custom'" class="px-3 py-1 rounded-lg transition-colors font-medium"
                    :class="computeMode === 'custom' ? 'bg-indigo-600 text-white shadow' : 'text-slate-400 hover:text-white'">
              自定义自由配置
            </button>
          </div>
        </div>

        <!-- 模式 A：预设套餐快速选购 -->
        <div v-if="computeMode === 'preset'" class="grid grid-cols-1 sm:grid-cols-4 gap-4">
          <div v-for="plan in plans" :key="plan.id"
               @click="selectPlan(plan)"
               class="p-4 rounded-xl border cursor-pointer transition-all flex flex-col justify-between"
               :class="form.plan_id === plan.id ? 'bg-indigo-600/10 border-indigo-500 shadow-lg ring-1 ring-indigo-500' : 'bg-slate-800/40 border-slate-700/60 hover:border-slate-600'">
            <div>
              <div class="font-bold text-white text-sm">{{ plan.name }}</div>
              <div class="mt-2 text-xs font-mono text-slate-300 space-y-1">
                <div>CPU: {{ plan.cores }} 核 / {{ plan.sockets || 1 }} 槽</div>
                <div>内存: {{ (plan.memory_mb / 1024).toFixed(0) }} GiB RAM</div>
                <div>系统盘: {{ plan.disk_gb }} GiB NVMe</div>
                <div>公网带宽: {{ plan.bandwidth_mbps }} Mbps</div>
              </div>
            </div>
            <div class="mt-4 pt-3 border-t border-slate-700/50 flex items-baseline justify-between">
              <span class="text-xs text-slate-400">标准单价</span>
              <span class="text-base font-bold text-indigo-400 font-mono">&yen;{{ plan.price_monthly }}/月</span>
            </div>
          </div>
        </div>

        <!-- 模式 B：自定义参数精细调节 -->
        <div v-else class="space-y-4 text-xs pt-2">
          <div class="grid grid-cols-2 sm:grid-cols-4 gap-4">
            <div>
              <label class="block text-slate-300 font-medium mb-1">CPU 核心数 (Cores)</label>
              <input v-model.number="form.cores" type="number" min="1" max="128" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
            </div>
            <div>
              <label class="block text-slate-300 font-medium mb-1">CPU 插槽数 (Sockets)</label>
              <input v-model.number="form.sockets" type="number" min="1" max="4" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
            </div>
            <div>
              <label class="block text-slate-300 font-medium mb-1">CPU 类型 (Type)</label>
              <select v-model="form.cpu_type" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono">
                <option value="host">host (透传物理指令集)</option>
                <option value="kvm64">kvm64 (通用兼容模式)</option>
              </select>
            </div>
            <div>
              <label class="block text-slate-300 font-medium mb-1">内存容量 (MB)</label>
              <input v-model.number="form.memory_mb" type="number" step="512" min="512" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
            </div>
          </div>

          <div class="grid grid-cols-3 gap-4">
            <div>
              <label class="block text-slate-300 font-medium mb-1">系统盘容量 (GB)</label>
              <input v-model.number="form.disk_gb" type="number" min="10" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
            </div>
            <div>
              <label class="block text-slate-300 font-medium mb-1">系统盘存储池</label>
              <input v-model="form.system_storage" type="text" placeholder="local-lvm" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
            </div>
            <div>
              <label class="block text-slate-300 font-medium mb-1">SCSI 控制器</label>
              <select v-model="form.scsi_hw" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono">
                <option value="virtio-scsi-single">VirtIO SCSI Single (推荐)</option>
                <option value="virtio-scsi-pci">VirtIO SCSI PCI</option>
              </select>
            </div>
          </div>

          <div class="grid grid-cols-3 gap-4 pt-2">
            <div class="flex items-center gap-2">
              <input v-model="form.enable_qemu_agent" type="checkbox" id="agent" class="rounded bg-slate-800" />
              <label for="agent" class="text-slate-300">启用 QEMU Guest Agent 联动</label>
            </div>
            <div class="flex items-center gap-2">
              <input v-model="form.auto_start" type="checkbox" id="onboot" class="rounded bg-slate-800" />
              <label for="onboot" class="text-slate-300">宿主机开机自启动 (OnBoot)</label>
            </div>
            <div class="flex items-center gap-2">
              <input v-model="form.enable_nested_virt" type="checkbox" id="nested" class="rounded bg-slate-800" />
              <label for="nested" class="text-slate-300">开启嵌套虚拟化支持</label>
            </div>
          </div>
        </div>
      </div>

      <!-- 3. 网络与 IPAM 划分 -->
      <div class="p-6 rounded-2xl bg-slate-900 border border-slate-800 space-y-4">
        <h3 class="font-bold text-white text-base flex items-center gap-2">
          <span class="w-6 h-6 rounded-full bg-indigo-600/20 text-indigo-400 flex items-center justify-center text-xs">3</span>
          <span>公网 / 内网与 IPAM 地址规划 (Network & IPAM)</span>
        </h3>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4 text-xs">
          <!-- 公网 IPv4 模式 -->
          <div class="p-4 rounded-xl bg-slate-800/40 border border-slate-700/60 space-y-3">
            <div class="flex items-center justify-between">
              <span class="font-bold text-white">主公网 IPv4 地址分配</span>
              <div class="flex items-center gap-2">
                <label class="flex items-center gap-1 cursor-pointer">
                  <input type="radio" v-model="form.ip_mode" value="auto" /> 自动分配
                </label>
                <label class="flex items-center gap-1 cursor-pointer">
                  <input type="radio" v-model="form.ip_mode" value="manual" /> 手动指定
                </label>
              </div>
            </div>

            <div v-if="form.ip_mode === 'manual'">
              <label class="block text-slate-400 mb-1">指定特定公网 IPv4</label>
              <input v-model="form.primary_ipv4" type="text" placeholder="例如: 103.21.10.15" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-mono" />
            </div>
            <div v-else class="text-emerald-400 font-mono text-[11px]">
              系统将自动从当前机房空闲 IP 地址池中随机挑选并独占锁定。
            </div>
          </div>

          <!-- 内网私有网段 NAT 通信 -->
          <div class="p-4 rounded-xl bg-slate-800/40 border border-slate-700/60 space-y-3">
            <div class="flex items-center justify-between">
              <span class="font-bold text-white">内网 / 私有网络通信 (Private Net)</span>
              <input v-model="form.enable_private_net" type="checkbox" class="rounded bg-slate-800" />
            </div>

            <div v-if="form.enable_private_net">
              <label class="block text-slate-400 mb-1">内网 IPv4 地址 (可选)</label>
              <input v-model="form.private_ipv4" type="text" placeholder="例如: 10.10.1.100" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-mono" />
            </div>
            <div v-else class="text-slate-500 text-[11px]">
              未勾选私有网段，仅分配外网单网卡。
            </div>
          </div>
        </div>

        <!-- 带宽与流量限制 -->
        <div class="grid grid-cols-2 gap-4 text-xs pt-2">
          <div>
            <label class="block text-slate-300 font-medium mb-1">公网出口峰值带宽 (Mbps)</label>
            <input v-model.number="form.bandwidth_mbps" type="number" min="1" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
          </div>
          <div>
            <label class="block text-slate-300 font-medium mb-1">月度流量配额 (GB, 0 为不限)</label>
            <input v-model.number="form.traffic_limit_gb" type="number" min="0" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
          </div>
        </div>
      </div>

      <!-- 4. 操作系统镜像与安全登录 -->
      <div class="p-6 rounded-2xl bg-slate-900 border border-slate-800 space-y-4">
        <h3 class="font-bold text-white text-base flex items-center gap-2">
          <span class="w-6 h-6 rounded-full bg-indigo-600/20 text-indigo-400 flex items-center justify-center text-xs">4</span>
          <span>选择系统镜像与安全凭据 (OS & Security)</span>
        </h3>

        <div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
          <div v-for="os in osTemplates" :key="os.id"
               @click="form.os_template_id = os.id"
               class="p-3.5 rounded-xl border cursor-pointer transition-all flex items-center gap-3"
               :class="form.os_template_id === os.id ? 'bg-indigo-600/10 border-indigo-500 ring-1 ring-indigo-500' : 'bg-slate-800/40 border-slate-700/60 hover:border-slate-600'">
            <div class="w-8 h-8 rounded-lg bg-slate-800 flex items-center justify-center font-bold text-xs text-white">
              🐧
            </div>
            <div>
              <div class="text-xs font-semibold text-white">{{ os.name }}</div>
              <div class="text-[10px] text-emerald-400 font-mono">Cloud-Init Ready</div>
            </div>
          </div>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-3 gap-4 pt-2 text-xs">
          <div>
            <label class="block text-slate-300 font-medium mb-1">实例主机名 (Hostname) *</label>
            <input v-model="form.hostname" type="text" placeholder="例如: web-node-01" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
          </div>

          <div>
            <label class="block text-slate-300 font-medium mb-1">SSH 远程端口 (Port)</label>
            <input v-model.number="form.ssh_port" type="number" placeholder="22" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
          </div>

          <div>
            <label class="block text-slate-300 font-medium mb-1">Root 登录密码 (Password) *</label>
            <input v-model="form.root_password" type="password" placeholder="请输入高强度密码" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
          </div>
        </div>
      </div>
    </div>

    <!-- 底部提交与费用栏 -->
    <div class="p-4 rounded-2xl bg-slate-900 border border-slate-800 flex items-center justify-between sticky bottom-4 shadow-2xl z-20">
      <div>
        <span class="text-xs text-slate-400">核定开通月费:</span>
        <span class="text-xl font-bold text-indigo-400 font-mono ml-2">&yen;{{ calculatedPrice }}.00</span>
      </div>
      <div class="flex items-center gap-3">
        <router-link to="/instances" class="px-4 py-2 bg-slate-800 hover:bg-slate-700 text-slate-300 rounded-xl text-sm font-medium transition-colors">
          取消
        </router-link>
        <button @click="submitCreate"
                :disabled="loading"
                class="px-6 py-2 bg-indigo-600 hover:bg-indigo-500 disabled:opacity-50 text-white rounded-xl text-sm font-semibold shadow-lg shadow-indigo-600/30 transition-all flex items-center gap-2">
          <span v-if="loading">正在下发任务...</span>
          <span v-else>立即部署云实例</span>
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '../../api/client'

const router = useRouter()
const loading = ref(false)
const computeMode = ref<'preset' | 'custom'>('preset')

const regions = ref<any[]>([])
const nodes = ref<any[]>([])
const plans = ref<any[]>([])
const osTemplates = ref<any[]>([])

const form = ref({
  region_id: 1,
  node_id: 1,
  plan_id: 1 as number | null,
  os_template_id: 1,
  hostname: 'hk-prod-vm-01',
  root_password: 'Password@2026',
  ssh_port: 22,
  cores: 2,
  sockets: 1,
  cpu_type: 'host',
  memory_mb: 4096,
  disk_gb: 50,
  system_storage: 'local-lvm',
  bios_type: 'seabios',
  machine_type: 'q35',
  scsi_hw: 'virtio-scsi-single',
  enable_qemu_agent: true,
  enable_nested_virt: false,
  auto_start: true,
  ip_mode: 'auto',
  primary_ipv4: '',
  primary_ipv6: '',
  private_subnet_id: null as number | null,
  private_ipv4: '',
  enable_private_net: false,
  bandwidth_mbps: 10,
  traffic_limit_gb: 1000,
  notes: '云实例一键开通'
})

const calculatedPrice = computed(() => {
  if (computeMode.value === 'preset' && form.value.plan_id) {
    const p = plans.value.find(item => item.id === form.value.plan_id)
    return p ? p.price_monthly : 68
  }
  return 20 + form.value.cores * 15 + (form.value.memory_mb / 1024) * 10 + form.value.disk_gb * 0.5
})

function selectRegion(r: any) {
  form.value.region_id = r.id
}

function selectPlan(plan: any) {
  form.value.plan_id = plan.id
  form.value.cores = plan.cores
  form.value.sockets = plan.sockets || 1
  form.value.memory_mb = plan.memory_mb
  form.value.disk_gb = plan.disk_gb
  form.value.bandwidth_mbps = plan.bandwidth_mbps
  form.value.traffic_limit_gb = plan.traffic_limit_gb
}

async function loadInitData() {
  try {
    const aRes: any = await api.getAreas()
    if (aRes.code === 0) regions.value = aRes.data || []
    const nRes: any = await api.getNodes()
    if (nRes.code === 0) {
      nodes.value = nRes.data || []
      if (nodes.value.length > 0) form.value.node_id = nodes.value[0].id
    }
    const pRes: any = await api.getPackages()
    if (pRes.code === 0) plans.value = pRes.data || []
    const oRes: any = await api.getISOs()
    if (oRes.code === 0) osTemplates.value = oRes.data || []
  } catch (e) {
    //
  }
}

async function submitCreate() {
  if (!form.value.hostname || !form.value.root_password) {
    alert('请填写主机名与登录密码！')
    return
  }
  loading.value = true
  try {
    const res: any = await api.createVM(form.value)
    if (res.code === 0) {
      alert('虚拟机开通任务已成功下发！')
      router.push('/instances')
    }
  } catch (e: any) {
    alert(e.message || '开通失败')
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  loadInitData()
})
</script>
