<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <div>
        <h1 class="text-2xl font-bold text-white tracking-tight">机房区域管理 (Datacenter Areas)</h1>
        <p class="text-sm text-slate-400 mt-1">管理多可用区数据中心机房地理分布与骨干链路路由。</p>
      </div>
      <button @click="showModal = true" class="px-4 py-2 bg-indigo-600 hover:bg-indigo-500 text-white rounded-xl text-sm font-semibold shadow-md shadow-indigo-600/30 flex items-center gap-2">
        <Plus class="w-4 h-4" />
        <span>添加新区域</span>
      </button>
    </div>

    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
      <div v-for="a in areas" :key="a.id" class="p-5 rounded-2xl bg-slate-900 border border-slate-800 flex flex-col justify-between space-y-4 hover:border-slate-700 transition-all">
        <div>
          <div class="flex items-center justify-between">
            <span class="text-2xl">🌐</span>
            <span class="text-xs px-2 py-0.5 rounded bg-emerald-950 text-emerald-400 border border-emerald-800/40">已启用</span>
          </div>
          <h3 class="font-bold text-white text-base mt-2">{{ a.name }}</h3>
          <div class="text-xs text-slate-400 font-mono mt-1">标识: {{ a.code }} ({{ a.city }})</div>
        </div>

        <div class="pt-3 border-t border-slate-800 flex items-center justify-between text-xs">
          <span class="text-slate-400">排序权重: {{ a.sort_order }}</span>
          <button @click="deleteArea(a.id)" class="text-rose-400 hover:underline">删除</button>
        </div>
      </div>
    </div>

    <!-- 添加区域弹窗 -->
    <div v-if="showModal" class="fixed inset-0 z-50 bg-black/60 backdrop-blur-sm flex items-center justify-center p-4">
      <div class="bg-slate-900 border border-slate-800 rounded-2xl p-6 w-full max-w-md space-y-4">
        <h3 class="font-bold text-white text-base">添加数据中心区域</h3>
        <div class="space-y-3 text-xs">
          <div>
            <label class="block text-slate-400 mb-1">区域代码 (Code)</label>
            <input v-model="form.code" type="text" placeholder="例如: CN-BJ-01" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white" />
          </div>
          <div>
            <label class="block text-slate-400 mb-1">区域名称</label>
            <input v-model="form.name" type="text" placeholder="例如: 华北一区 (北京亦庄机房)" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white" />
          </div>
          <div>
            <label class="block text-slate-400 mb-1">城市</label>
            <input v-model="form.city" type="text" placeholder="例如: 北京" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white" />
          </div>
        </div>
        <div class="flex items-center justify-end gap-2 pt-2">
          <button @click="showModal = false" class="px-4 py-2 bg-slate-800 text-slate-300 rounded-lg text-xs">取消</button>
          <button @click="createArea" class="px-4 py-2 bg-indigo-600 text-white rounded-lg text-xs font-semibold">保存区域</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { Plus } from 'lucide-vue-next'
import { api } from '../../api/client'

const areas = ref<any[]>([])
const showModal = ref(false)
const form = ref({
  code: '',
  name: '',
  country_code: 'CN',
  city: '',
  status: 1,
  sort_order: 10
})

async function loadAreas() {
  try {
    const res: any = await api.getAreas()
    if (res.code === 0) {
      areas.value = res.data || []
    }
  } catch (e) {
    //
  }
}

async function createArea() {
  if (!form.value.code || !form.value.name) {
    alert('请填写区域代码与名称')
    return
  }
  try {
    await api.createArea(form.value)
    showModal.value = false
    loadAreas()
    alert('区域新增成功！')
  } catch (e: any) {
    alert(e.message || '新增失败')
  }
}

async function deleteArea(id: number) {
  if (!confirm('确定删除该区域吗？')) return
  try {
    await api.deleteArea(id)
    loadAreas()
  } catch (e: any) {
    alert(e.message || '删除失败')
  }
}

onMounted(() => {
  loadAreas()
})
</script>
