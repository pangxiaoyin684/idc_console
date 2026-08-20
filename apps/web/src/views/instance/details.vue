<template>
  <div class="space-y-6 max-w-6xl mx-auto" v-if="vm">
    <!-- 顶部状态栏与快捷电源控制 -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4 p-6 rounded-2xl bg-slate-900 border border-slate-800">
      <div>
        <div class="flex items-center gap-3">
          <span class="w-3.5 h-3.5 rounded-full" :class="vm.status === 'running' ? 'bg-emerald-400 animate-pulse' : 'bg-slate-500'"></span>
          <h1 class="text-2xl font-bold text-white tracking-tight">{{ vm.hostname }}</h1>
          <span class="text-xs px-2.5 py-0.5 rounded-full font-mono font-semibold"
                :class="vm.status === 'running' ? 'bg-emerald-950 text-emerald-400 border border-emerald-800' : 'bg-slate-800 text-slate-400'">
            {{ vm.status.toUpperCase() }}
          </span>
        </div>
        <div class="mt-2 flex items-center gap-4 text-xs font-mono text-slate-400">
          <span>VMID: <strong class="text-white">{{ vm.vmid }}</strong></span>
          <span>&bull;</span>
          <span>主 IP: <strong class="text-indigo-400">{{ vm.primary_ipv4 }}</strong></span>
          <span>&bull;</span>
          <span>宿主机: <strong class="text-slate-300">{{ vm.node?.name || '物理集群节点' }}</strong></span>
        </div>
      </div>

      <!-- 快捷电源与 VNC -->
      <div class="flex flex-wrap items-center gap-2">
        <button v-if="vm.status === 'stopped'" @click="control('start')" class="px-3.5 py-2 rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white text-xs font-semibold flex items-center gap-1.5 shadow">
          <Power class="w-3.5 h-3.5" /> 启动实例
        </button>
        <button v-if="vm.status === 'running'" @click="control('reboot')" class="px-3.5 py-2 rounded-xl bg-indigo-600 hover:bg-indigo-500 text-white text-xs font-semibold flex items-center gap-1.5 shadow">
          <RotateCcw class="w-3.5 h-3.5" /> 重启
        </button>
        <button v-if="vm.status === 'running'" @click="control('stop')" class="px-3.5 py-2 rounded-xl bg-rose-600 hover:bg-rose-500 text-white text-xs font-semibold flex items-center gap-1.5 shadow">
          <PowerOff class="w-3.5 h-3.5" /> 关机
        </button>
        <button @click="openVnc" class="px-3.5 py-2 rounded-xl bg-slate-800 hover:bg-slate-700 text-white border border-slate-700 text-xs font-semibold flex items-center gap-1.5">
          <Terminal class="w-3.5 h-3.5 text-indigo-400" /> Web VNC 控制台
        </button>
      </div>
    </div>

    <!-- 7 大分类 Tab 选项卡 (拒绝拥挤，清晰分层) -->
    <div class="flex items-center gap-2 border-b border-slate-800 pb-2 overflow-x-auto">
      <button @click="activeTab = 'overview'" class="px-4 py-2 text-xs font-semibold rounded-xl transition-all whitespace-nowrap"
              :class="activeTab === 'overview' ? 'bg-indigo-600/20 text-indigo-400 border border-indigo-500/40' : 'text-slate-400 hover:text-white'">
        1. 概览与基础操作
      </button>
      <button @click="activeTab = 'hardware'" class="px-4 py-2 text-xs font-semibold rounded-xl transition-all whitespace-nowrap"
              :class="activeTab === 'hardware' ? 'bg-indigo-600/20 text-indigo-400 border border-indigo-500/40' : 'text-slate-400 hover:text-white'">
        2. 硬件在线调整 (CPU/内存)
      </button>
      <button @click="activeTab = 'disk'" class="px-4 py-2 text-xs font-semibold rounded-xl transition-all whitespace-nowrap"
              :class="activeTab === 'disk' ? 'bg-indigo-600/20 text-indigo-400 border border-indigo-500/40' : 'text-slate-400 hover:text-white'">
        3. 磁盘扩容与挂载
      </button>
      <button @click="activeTab = 'network'" class="px-4 py-2 text-xs font-semibold rounded-xl transition-all whitespace-nowrap"
              :class="activeTab === 'network' ? 'bg-indigo-600/20 text-indigo-400 border border-indigo-500/40' : 'text-slate-400 hover:text-white'">
        4. IP 与网络接口
      </button>
      <button @click="activeTab = 'metrics'" class="px-4 py-2 text-xs font-semibold rounded-xl transition-all whitespace-nowrap"
              :class="activeTab === 'metrics' ? 'bg-indigo-600/20 text-indigo-400 border border-indigo-500/40' : 'text-slate-400 hover:text-white'">
        5. 实时监控波形
      </button>
      <button @click="activeTab = 'snapshots'" class="px-4 py-2 text-xs font-semibold rounded-xl transition-all whitespace-nowrap"
              :class="activeTab === 'snapshots' ? 'bg-indigo-600/20 text-indigo-400 border border-indigo-500/40' : 'text-slate-400 hover:text-white'">
        6. 快照备份
      </button>
      <button @click="activeTab = 'logs'" class="px-4 py-2 text-xs font-semibold rounded-xl transition-all whitespace-nowrap"
              :class="activeTab === 'logs' ? 'bg-indigo-600/20 text-indigo-400 border border-indigo-500/40' : 'text-slate-400 hover:text-white'">
        7. 实例日志流水
      </button>
    </div>

    <!-- Tab 1: 概览与基础操作 -->
    <div v-if="activeTab === 'overview'" class="grid grid-cols-1 lg:grid-cols-3 gap-6">
      <div class="lg:col-span-2 p-6 rounded-2xl bg-slate-900 border border-slate-800 space-y-4">
        <h3 class="font-bold text-white text-base">基本硬件配置</h3>
        <div class="grid grid-cols-2 sm:grid-cols-4 gap-4 text-xs font-mono">
          <div class="p-3.5 rounded-xl bg-slate-800/40 border border-slate-700/60">
            <span class="text-slate-400 font-sans">CPU 算力</span>
            <div class="text-base font-bold text-white mt-1">{{ vm.cores }} 核 / {{ vm.sockets || 1 }} 槽</div>
            <div class="text-[10px] text-slate-500 font-sans">架构: {{ vm.cpu_type || 'host' }}</div>
          </div>
          <div class="p-3.5 rounded-xl bg-slate-800/40 border border-slate-700/60">
            <span class="text-slate-400 font-sans">内存容量</span>
            <div class="text-base font-bold text-white mt-1">{{ (vm.memory_mb/1024).toFixed(0) }} GiB</div>
            <div class="text-[10px] text-slate-500 font-sans">{{ vm.memory_mb }} MB RAM</div>
          </div>
          <div class="p-3.5 rounded-xl bg-slate-800/40 border border-slate-700/60">
            <span class="text-slate-400 font-sans">主系统盘</span>
            <div class="text-base font-bold text-white mt-1">{{ vm.disk_gb }} GiB</div>
            <div class="text-[10px] text-slate-500 font-sans">{{ vm.system_storage || 'local-lvm' }}</div>
          </div>
          <div class="p-3.5 rounded-xl bg-slate-800/40 border border-slate-700/60">
            <span class="text-slate-400 font-sans">出口带宽</span>
            <div class="text-base font-bold text-white mt-1">{{ vm.bandwidth_mbps }} Mbps</div>
            <div class="text-[10px] text-slate-500 font-sans">QoS 限速保护</div>
          </div>
        </div>

        <div class="pt-4 border-t border-slate-800 flex items-center gap-3">
          <button @click="showPwdModal = true" class="px-4 py-2 bg-slate-800 hover:bg-slate-700 text-white rounded-xl text-xs font-medium border border-slate-700 flex items-center gap-1.5">
            <Key class="w-3.5 h-3.5 text-indigo-400" /> 重置 Root 密码
          </button>
          <button @click="moveToRecycle" class="px-4 py-2 bg-rose-950/40 hover:bg-rose-900/60 text-rose-300 rounded-xl text-xs font-medium border border-rose-800/50 flex items-center gap-1.5">
            <Trash2 class="w-3.5 h-3.5" /> 移入回收站
          </button>
        </div>
      </div>

      <!-- 右侧系统信息 -->
      <div class="p-6 rounded-2xl bg-slate-900 border border-slate-800 space-y-3 text-xs">
        <h3 class="font-bold text-white text-base">系统与安全凭据</h3>
        <div class="space-y-2 text-slate-300 font-mono">
          <div class="flex justify-between py-1 border-b border-slate-800">
            <span class="text-slate-500">SSH 端口:</span>
            <span class="text-white">{{ vm.ssh_port || 22 }}</span>
          </div>
          <div class="flex justify-between py-1 border-b border-slate-800">
            <span class="text-slate-500">QEMU Agent:</span>
            <span class="text-emerald-400 font-sans">已启用</span>
          </div>
          <div class="flex justify-between py-1 border-b border-slate-800">
            <span class="text-slate-500">开机自启:</span>
            <span class="text-slate-200 font-sans">{{ vm.auto_start ? '启用' : '禁用' }}</span>
          </div>
          <div class="flex justify-between py-1">
            <span class="text-slate-500">创建时间:</span>
            <span class="text-slate-400">{{ vm.created_at }}</span>
          </div>
        </div>
      </div>
    </div>

    <!-- Tab 2: 硬件配置在线热调整 -->
    <div v-else-if="activeTab === 'hardware'" class="p-6 rounded-2xl bg-slate-900 border border-slate-800 space-y-4 max-w-xl">
      <h3 class="font-bold text-white text-base">在线热调整 CPU 算力与内存 (Hotplug Hardware)</h3>
      <p class="text-xs text-slate-400">支持在不停机或软重启状态下在线升降配虚拟机 CPU 逻辑核数与 RAM 内存大小。</p>

      <div class="space-y-3 text-xs pt-2">
        <div class="grid grid-cols-2 gap-4">
          <div>
            <label class="block text-slate-300 font-medium mb-1">CPU 逻辑核数 (Cores) *</label>
            <input v-model.number="hardwareForm.cores" type="number" min="1" max="128" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
          </div>
          <div>
            <label class="block text-slate-300 font-medium mb-1">CPU 插槽数 (Sockets)</label>
            <input v-model.number="hardwareForm.sockets" type="number" min="1" max="4" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
          </div>
        </div>

        <div>
          <label class="block text-slate-300 font-medium mb-1">内存容量 (MB RAM) *</label>
          <input v-model.number="hardwareForm.memory_mb" type="number" step="512" min="512" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
        </div>
      </div>

      <div class="pt-4 border-t border-slate-800 flex justify-end">
        <button @click="submitHardwareUpdate" class="px-6 py-2 bg-indigo-600 hover:bg-indigo-500 text-white rounded-xl text-xs font-semibold shadow-md shadow-indigo-600/30">
          保存并热应用硬件配置
        </button>
      </div>
    </div>

    <!-- Tab 3: 磁盘扩容与挂载 -->
    <div v-else-if="activeTab === 'disk'" class="space-y-6">
      <div class="p-6 rounded-2xl bg-slate-900 border border-slate-800 space-y-4">
        <div class="flex items-center justify-between">
          <h3 class="font-bold text-white text-base">挂载的磁盘列表</h3>
          <button @click="showAttachDiskModal = true" class="px-3.5 py-1.5 bg-indigo-600 text-white rounded-lg text-xs font-semibold">
            + 挂载新数据盘
          </button>
        </div>

        <div class="rounded-xl bg-slate-950/60 border border-slate-800 overflow-hidden text-xs">
          <table class="w-full text-left text-slate-300">
            <thead class="bg-slate-800/60 text-slate-400 uppercase border-b border-slate-800">
              <tr>
                <th class="px-4 py-3">磁盘标识</th>
                <th class="px-4 py-3">类型</th>
                <th class="px-4 py-3">容量</th>
                <th class="px-4 py-3">所属底层存储池</th>
                <th class="px-4 py-3 text-right">操作</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-slate-800 font-mono">
              <tr v-for="d in (vm.disks && vm.disks.length > 0 ? vm.disks : [{disk_name: 'scsi0', is_system: 1, disk_size_gb: vm.disk_gb, storage_pool: vm.system_storage || 'local-lvm'}])" :key="d.disk_name">
                <td class="px-4 py-3 font-bold text-white">{{ d.disk_name }}</td>
                <td class="px-4 py-3 font-sans">
                  <span v-if="d.is_system" class="text-indigo-400">主系统盘</span>
                  <span v-else class="text-emerald-400">扩展数据盘</span>
                </td>
                <td class="px-4 py-3 font-bold text-white">{{ d.disk_size_gb }} GiB</td>
                <td class="px-4 py-3 text-slate-400">{{ d.storage_pool }}</td>
                <td class="px-4 py-3 text-right font-sans">
                  <button @click="openResizeModal(d.disk_name)" class="text-indigo-400 hover:underline">在线扩容</button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>

    <!-- Tab 4: IP 与网络接口 -->
    <div v-else-if="activeTab === 'network'" class="p-6 rounded-2xl bg-slate-900 border border-slate-800 space-y-4">
      <h3 class="font-bold text-white text-base">网络接口与 IP 绑定</h3>
      <div class="grid grid-cols-2 gap-4 text-xs font-mono">
        <div class="p-4 rounded-xl bg-slate-800/40 border border-slate-700/60">
          <span class="text-slate-400 font-sans">主公网 IPv4:</span>
          <div class="text-base font-bold text-indigo-400 mt-1">{{ vm.primary_ipv4 }}</div>
        </div>
        <div class="p-4 rounded-xl bg-slate-800/40 border border-slate-700/60">
          <span class="text-slate-400 font-sans">内网私有 IP (NAT):</span>
          <div class="text-base font-bold text-slate-200 mt-1">{{ vm.private_ipv4 || '未分配' }}</div>
        </div>
      </div>
    </div>

    <!-- Tab 5: 实时性能监控 -->
    <div v-else-if="activeTab === 'metrics'" class="p-6 rounded-2xl bg-slate-900 border border-slate-800 space-y-4">
      <h3 class="font-bold text-white text-base">实时 RRD 硬件监控波形</h3>
      <div ref="chartRef" class="w-full h-80 bg-slate-950/40 rounded-xl border border-slate-800 flex items-center justify-center text-xs text-slate-500 font-mono">
        监控图表加载中...
      </div>
    </div>

    <!-- Tab 6: 快照管理 -->
    <div v-else-if="activeTab === 'snapshots'" class="p-6 rounded-2xl bg-slate-900 border border-slate-800 space-y-4">
      <div class="flex items-center justify-between">
        <h3 class="font-bold text-white text-base">快照恢复点管理</h3>
        <button @click="showSnapModal = true" class="px-3.5 py-1.5 bg-indigo-600 text-white rounded-lg text-xs font-semibold">
          + 创建快照
        </button>
      </div>

      <div class="rounded-xl bg-slate-950/60 border border-slate-800 overflow-hidden text-xs">
        <table class="w-full text-left text-slate-300">
          <thead class="bg-slate-800/60 text-slate-400 uppercase border-b border-slate-800">
            <tr>
              <th class="px-4 py-3">快照名称</th>
              <th class="px-4 py-3">描述</th>
              <th class="px-4 py-3">包含 RAM 内存</th>
              <th class="px-4 py-3">创建时间</th>
              <th class="px-4 py-3 text-right">操作</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-800 font-mono">
            <tr v-for="s in snapshots" :key="s.name">
              <td class="px-4 py-3 font-bold text-white">{{ s.name }}</td>
              <td class="px-4 py-3 text-slate-400 font-sans">{{ s.description || '-' }}</td>
              <td class="px-4 py-3 font-sans">
                <span v-if="s.include_ram" class="text-emerald-400">是 (热快照)</span>
                <span v-else class="text-slate-500">否</span>
              </td>
              <td class="px-4 py-3 text-slate-400">{{ s.created_at }}</td>
              <td class="px-4 py-3 text-right font-sans">
                <button @click="deleteSnapshot(s.name)" class="text-rose-400 hover:underline">删除</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Tab 7: 实例操作日志 -->
    <div v-else-if="activeTab === 'logs'" class="p-6 rounded-2xl bg-slate-900 border border-slate-800 space-y-3">
      <h3 class="font-bold text-white text-base">当前实例操作流水</h3>
      <div class="space-y-2 text-xs font-mono">
        <div v-for="l in vmLogs" :key="l.id" class="p-3 rounded-lg bg-slate-950/60 border border-slate-800 flex items-center justify-between">
          <div>
            <span class="font-bold text-indigo-400 font-sans">[{{ l.action }}]</span>
            <span class="text-slate-300 ml-2 font-sans">{{ l.details }}</span>
          </div>
          <span class="text-slate-500">{{ l.created_at }}</span>
        </div>
      </div>
    </div>

    <!-- 重置密码弹窗 -->
    <div v-if="showPwdModal" class="fixed inset-0 z-50 bg-black/60 backdrop-blur-sm flex items-center justify-center p-4">
      <div class="bg-slate-900 border border-slate-800 rounded-2xl p-6 w-full max-w-md space-y-4">
        <h3 class="font-bold text-white text-base">重置 Root 登录密码</h3>
        <div class="space-y-3 text-xs">
          <div>
            <label class="block text-slate-400 mb-1">新密码 *</label>
            <input v-model="newPassword" type="password" placeholder="请输入新密码" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-mono" />
          </div>
        </div>
        <div class="flex items-center justify-end gap-2 pt-3 border-t border-slate-800">
          <button @click="showPwdModal = false" class="px-4 py-2 bg-slate-800 text-slate-300 rounded-lg text-xs">取消</button>
          <button @click="submitResetPassword" class="px-4 py-2 bg-indigo-600 text-white rounded-lg text-xs font-semibold">确认重置</button>
        </div>
      </div>
    </div>

    <!-- 磁盘扩容弹窗 -->
    <div v-if="showResizeModal" class="fixed inset-0 z-50 bg-black/60 backdrop-blur-sm flex items-center justify-center p-4">
      <div class="bg-slate-900 border border-slate-800 rounded-2xl p-6 w-full max-w-md space-y-4">
        <h3 class="font-bold text-white text-base">在线磁盘扩容 - {{ resizeTargetDisk }}</h3>
        <div class="space-y-3 text-xs">
          <div>
            <label class="block text-slate-400 mb-1">增加容量 (GB) *</label>
            <input v-model.number="resizeAddGB" type="number" min="1" max="1000" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-mono" />
          </div>
        </div>
        <div class="flex items-center justify-end gap-2 pt-3 border-t border-slate-800">
          <button @click="showResizeModal = false" class="px-4 py-2 bg-slate-800 text-slate-300 rounded-lg text-xs">取消</button>
          <button @click="submitResizeDisk" class="px-4 py-2 bg-indigo-600 text-white rounded-lg text-xs font-semibold">确认扩容</button>
        </div>
      </div>
    </div>

    <!-- 创建快照弹窗 -->
    <div v-if="showSnapModal" class="fixed inset-0 z-50 bg-black/60 backdrop-blur-sm flex items-center justify-center p-4">
      <div class="bg-slate-900 border border-slate-800 rounded-2xl p-6 w-full max-w-md space-y-4">
        <h3 class="font-bold text-white text-base">创建快照恢复点</h3>
        <div class="space-y-3 text-xs">
          <div>
            <label class="block text-slate-400 mb-1">快照标识 (英文/数字) *</label>
            <input v-model="snapForm.name" type="text" placeholder="例如: backup_01" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-mono" />
          </div>
          <div>
            <label class="block text-slate-400 mb-1">快照描述</label>
            <input v-model="snapForm.description" type="text" placeholder="描述备份点" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-sans" />
          </div>
          <div class="flex items-center gap-2 pt-2">
            <input v-model="snapForm.include_ram" type="checkbox" id="snap_ram" class="rounded bg-slate-800" />
            <label for="snap_ram" class="text-slate-300">保存 RAM 内存状态 (热快照)</label>
          </div>
        </div>
        <div class="flex items-center justify-end gap-2 pt-3 border-t border-slate-800">
          <button @click="showSnapModal = false" class="px-4 py-2 bg-slate-800 text-slate-300 rounded-lg text-xs">取消</button>
          <button @click="submitCreateSnap" class="px-4 py-2 bg-indigo-600 text-white rounded-lg text-xs font-semibold">立即创建</button>
        </div>
      </div>
    </div>

    <!-- VNC Modal -->
    <VncModal :visible="showVnc" :vm="vm" @close="showVnc = false" />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Power, RotateCcw, PowerOff, Terminal, Key, Trash2 } from 'lucide-vue-next'
import * as echarts from 'echarts'
import { api } from '../../api/client'
import VncModal from '../../components/VncModal.vue'

const route = useRoute()
const router = useRouter()
const vmid = Number(route.params.vmid)

const activeTab = ref<'overview' | 'hardware' | 'disk' | 'network' | 'metrics' | 'snapshots' | 'logs'>('overview')
const vm = ref<any>(null)
const snapshots = ref<any[]>([])
const vmLogs = ref<any[]>([])
const chartRef = ref<HTMLElement | null>(null)

const showVnc = ref(false)
const showPwdModal = ref(false)
const newPassword = ref('')

const showResizeModal = ref(false)
const resizeTargetDisk = ref('scsi0')
const resizeAddGB = ref(10)

const showAttachDiskModal = ref(false)
const showSnapModal = ref(false)

const hardwareForm = ref({
  cores: 4,
  sockets: 1,
  memory_mb: 8192
})

const snapForm = ref({
  name: '',
  description: '',
  include_ram: false
})

async function loadVMDetails() {
  try {
    const res: any = await api.getVMDetails(vmid)
    if (res.code === 0) {
      vm.value = res.data
      hardwareForm.value = {
        cores: res.data.cores,
        sockets: res.data.sockets || 1,
        memory_mb: res.data.memory_mb
      }
    }
  } catch (e) {
    //
  }
}

async function loadSnapshots() {
  try {
    const res: any = await api.getVMSnapshots(vmid)
    if (res.code === 0) snapshots.value = res.data || []
  } catch (e) {
    //
  }
}

async function control(action: string) {
  try {
    await api.controlVM(vmid, action)
    loadVMDetails()
  } catch (e: any) {
    alert(e.message || '操作失败')
  }
}

function openVnc() {
  showVnc.value = true
}

async function submitHardwareUpdate() {
  try {
    await api.updateHardware(vmid, hardwareForm.value)
    loadVMDetails()
    alert('硬件规格已热调整！')
  } catch (e: any) {
    alert(e.message || '调整失败')
  }
}

function openResizeModal(diskName: string) {
  resizeTargetDisk.value = diskName
  showResizeModal.value = true
}

async function submitResizeDisk() {
  try {
    await api.resizeDisk(vmid, { disk_name: resizeTargetDisk.value, add_gb: resizeAddGB.value })
    showResizeModal.value = false
    loadVMDetails()
    alert('磁盘在线扩容成功！')
  } catch (e: any) {
    alert(e.message || '扩容失败')
  }
}

async function submitResetPassword() {
  if (!newPassword.value) return
  try {
    await api.resetPassword(vmid, { new_password: newPassword.value })
    showPwdModal.value = false
    alert('Root 密码重置成功！')
  } catch (e: any) {
    alert(e.message || '重置失败')
  }
}

async function moveToRecycle() {
  if (!confirm('确定将该实例移入回收站吗？')) return
  try {
    await api.moveVMToRecycle(vmid)
    router.push('/instances')
  } catch (e: any) {
    alert(e.message || '操作失败')
  }
}

async function submitCreateSnap() {
  if (!snapForm.value.name) return
  try {
    await api.createVMSnapshot(vmid, snapForm.value)
    showSnapModal.value = false
    loadSnapshots()
    alert('快照创建成功！')
  } catch (e: any) {
    alert(e.message || '创建失败')
  }
}

async function deleteSnapshot(name: string) {
  if (!confirm(`确定删除快照 ${name} 吗？`)) return
  try {
    await api.deleteVMSnapshot(vmid, name)
    loadSnapshots()
  } catch (e: any) {
    alert(e.message || '删除失败')
  }
}

onMounted(() => {
  loadVMDetails()
  loadSnapshots()
})
</script>
