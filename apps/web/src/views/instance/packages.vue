<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <div>
        <h1 class="text-2xl font-bold text-white tracking-tight">规格套餐管理 (Plan Packages)</h1>
        <p class="text-sm text-slate-400 mt-1">管理预设云主机配置套餐、多周期计费规则 (月/季/年) 与额外弹性扩容单价。</p>
      </div>
      <button @click="showModal = true" class="px-4 py-2 bg-indigo-600 hover:bg-indigo-500 text-white rounded-xl text-sm font-semibold shadow-md shadow-indigo-600/30 flex items-center gap-2">
        <Plus class="w-4 h-4" />
        <span>新建规格套餐</span>
      </button>
    </div>

    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
      <div v-for="p in packages" :key="p.id" class="p-5 rounded-2xl bg-slate-900 border border-slate-800 flex flex-col justify-between space-y-4 hover:border-slate-700 transition-all">
        <div>
          <div class="flex items-start justify-between">
            <h3 class="font-bold text-white text-base">{{ p.name }}</h3>
            <span class="text-xs px-2 py-0.5 rounded bg-indigo-950 text-indigo-400 border border-indigo-800/40">已上架</span>
          </div>
          <p class="text-xs text-slate-400 mt-1">{{ p.description || '标准通用计算方案' }}</p>

          <div class="mt-4 space-y-1.5 text-xs font-mono text-slate-300 bg-slate-950/60 p-3 rounded-xl border border-slate-800">
            <div>CPU: {{ p.cores }} 核 / {{ p.sockets || 1 }} 槽</div>
            <div>内存: {{ (p.memory_mb/1024).toFixed(0) }} GiB RAM</div>
            <div>系统盘: {{ p.disk_gb }} GiB NVMe</div>
            <div>带宽: {{ p.bandwidth_mbps }} Mbps ({{ p.traffic_limit_gb || '不限' }}GB流量)</div>
            <div>包含 IP: {{ p.ipv4_count || 1 }} IPv4 / {{ p.ipv6_count || 0 }} IPv6</div>
          </div>
        </div>

        <div class="pt-3 border-t border-slate-800 space-y-2">
          <div class="flex items-baseline justify-between font-mono">
            <span class="text-xs text-slate-400">月付 / 季付 / 年付:</span>
            <span class="text-sm font-bold text-indigo-400">&yen;{{ p.price_monthly }} / &yen;{{ p.price_quarterly || p.price_monthly*3 }} / &yen;{{ p.price_yearly || p.price_monthly*10 }}</span>
          </div>
          <div class="flex items-center justify-between text-xs pt-1 border-t border-slate-800/60">
            <span class="text-slate-500 font-mono">加IP: &yen;{{ p.extra_ip_price || 10 }}/个</span>
            <button @click="deletePkg(p.id)" class="text-rose-400 hover:underline">删除</button>
          </div>
        </div>
      </div>
    </div>

    <!-- 新建套餐弹窗 (Full Package Modal) -->
    <div v-if="showModal" class="fixed inset-0 z-50 bg-black/60 backdrop-blur-sm flex items-center justify-center p-4">
      <div class="bg-slate-900 border border-slate-800 rounded-2xl p-6 w-full max-w-lg space-y-4 max-h-[90vh] overflow-y-auto">
        <h3 class="font-bold text-white text-base">新建云规格套餐</h3>
        <div class="space-y-3 text-xs">
          <div>
            <label class="block text-slate-400 mb-1">套餐名称 *</label>
            <input v-model="form.name" type="text" placeholder="例如: 高性能 4C8G 旗舰型" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white" />
          </div>

          <!-- 算力与存储 -->
          <div class="grid grid-cols-3 gap-3">
            <div>
              <label class="block text-slate-400 mb-1">CPU 核心数</label>
              <input v-model.number="form.cores" type="number" min="1" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-mono" />
            </div>
            <div>
              <label class="block text-slate-400 mb-1">CPU 插槽数</label>
              <input v-model.number="form.sockets" type="number" min="1" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-mono" />
            </div>
            <div>
              <label class="block text-slate-400 mb-1">内存 (MB)</label>
              <input v-model.number="form.memory_mb" type="number" step="512" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-mono" />
            </div>
          </div>

          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="block text-slate-400 mb-1">系统盘容量 (GB)</label>
              <input v-model.number="form.disk_gb" type="number" min="10" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-mono" />
            </div>
            <div>
              <label class="block text-slate-400 mb-1">赠送额外数据盘 (GB)</label>
              <input v-model.number="form.extra_disk_gb" type="number" min="0" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-mono" />
            </div>
          </div>

          <!-- 网络与流量 -->
          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="block text-slate-400 mb-1">公网出口带宽 (Mbps)</label>
              <input v-model.number="form.bandwidth_mbps" type="number" min="1" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-mono" />
            </div>
            <div>
              <label class="block text-slate-400 mb-1">月度流量上限 (GB, 0为不限)</label>
              <input v-model.number="form.traffic_limit_gb" type="number" min="0" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-mono" />
            </div>
          </div>

          <!-- 计费体系 -->
          <div class="grid grid-cols-3 gap-3">
            <div>
              <label class="block text-slate-400 mb-1">月付价格 (&yen;) *</label>
              <input v-model.number="form.price_monthly" type="number" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-mono" />
            </div>
            <div>
              <label class="block text-slate-400 mb-1">季付价格 (&yen;)</label>
              <input v-model.number="form.price_quarterly" type="number" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-mono" />
            </div>
            <div>
              <label class="block text-slate-400 mb-1">年付价格 (&yen;)</label>
              <input v-model.number="form.price_yearly" type="number" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-mono" />
            </div>
          </div>

          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="block text-slate-400 mb-1">额外增加单个 IP 价格 (&yen;/月)</label>
              <input v-model.number="form.extra_ip_price" type="number" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-mono" />
            </div>
            <div>
              <label class="block text-slate-400 mb-1">磁盘扩容单价 (&yen;/GB/月)</label>
              <input v-model.number="form.extra_disk_price" type="number" step="0.1" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-mono" />
            </div>
          </div>

          <div>
            <label class="block text-slate-400 mb-1">适用场景描述说明</label>
            <input v-model="form.description" type="text" placeholder="例如: 适合高并发 Web 站点、Redis 缓存与大型业务系统" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white" />
          </div>
        </div>

        <div class="flex items-center justify-end gap-2 pt-3 border-t border-slate-800">
          <button @click="showModal = false" class="px-4 py-2 bg-slate-800 text-slate-300 rounded-lg text-xs">取消</button>
          <button @click="createPkg" class="px-4 py-2 bg-indigo-600 text-white rounded-lg text-xs font-semibold">保存上架套餐</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { Plus } from 'lucide-vue-next'
import { api } from '../../api/client'

const packages = ref<any[]>([])
const showModal = ref(false)
const form = ref({
  name: '',
  cores: 4,
  sockets: 1,
  memory_mb: 8192,
  disk_gb: 100,
  extra_disk_gb: 20,
  bandwidth_mbps: 20,
  traffic_limit_gb: 2000,
  ipv4_count: 1,
  ipv6_count: 1,
  price_monthly: 158,
  price_quarterly: 438,
  price_yearly: 1580,
  extra_ip_price: 10,
  extra_disk_price: 0.5,
  description: ''
})

async function loadPackages() {
  try {
    const res: any = await api.getPackages()
    if (res.code === 0) {
      packages.value = res.data || []
    }
  } catch (e) {
    //
  }
}

async function createPkg() {
  if (!form.value.name || !form.value.price_monthly) {
    alert('请填写套餐名称与月付价格！')
    return
  }
  try {
    await api.createPackage(form.value)
    showModal.value = false
    loadPackages()
    alert('规格套餐上架成功！')
  } catch (e: any) {
    alert(e.message || '创建失败')
  }
}

async function deletePkg(id: number) {
  if (!confirm('确定要删除该套餐吗？')) return
  try {
    await api.deletePackage(id)
    loadPackages()
  } catch (e: any) {
    alert(e.message || '删除失败')
  }
}

onMounted(() => {
  loadPackages()
})
</script>
