<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <div>
        <h1 class="text-2xl font-bold text-white tracking-tight">节点分组管理 (Compute Pools)</h1>
        <p class="text-sm text-slate-400 mt-1">按业务类别或性能等级组织物理宿主机集群算力池。</p>
      </div>
      <button @click="showModal = true" class="px-4 py-2 bg-indigo-600 hover:bg-indigo-500 text-white rounded-xl text-sm font-semibold shadow-md shadow-indigo-600/30 flex items-center gap-2">
        <Plus class="w-4 h-4" />
        <span>添加节点分组</span>
      </button>
    </div>

    <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
      <div v-for="g in groups" :key="g.id" class="p-5 rounded-2xl bg-slate-900 border border-slate-800 flex flex-col justify-between space-y-4 hover:border-slate-700 transition-all">
        <div>
          <div class="flex items-center justify-between">
            <h3 class="font-bold text-white text-base">{{ g.name }}</h3>
            <span class="text-xs px-2 py-0.5 rounded bg-indigo-950 text-indigo-400 border border-indigo-800/40">活跃</span>
          </div>
          <p class="text-xs text-slate-400 mt-2">{{ g.description || '标准算力资源池' }}</p>
        </div>

        <div class="pt-3 border-t border-slate-800 flex items-center justify-end">
          <button @click="deleteGroup(g.id)" class="text-xs text-rose-400 hover:underline">删除</button>
        </div>
      </div>
    </div>

    <!-- 添加弹窗 -->
    <div v-if="showModal" class="fixed inset-0 z-50 bg-black/60 backdrop-blur-sm flex items-center justify-center p-4">
      <div class="bg-slate-900 border border-slate-800 rounded-2xl p-6 w-full max-w-md space-y-4">
        <h3 class="font-bold text-white text-base">添加节点分组</h3>
        <div class="space-y-3 text-xs">
          <div>
            <label class="block text-slate-400 mb-1">分组名称</label>
            <input v-model="form.name" type="text" placeholder="例如: 高防防御集群池" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white" />
          </div>
          <div>
            <label class="block text-slate-400 mb-1">描述说明</label>
            <input v-model="form.description" type="text" placeholder="适用业务场景" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white" />
          </div>
        </div>
        <div class="flex items-center justify-end gap-2 pt-2">
          <button @click="showModal = false" class="px-4 py-2 bg-slate-800 text-slate-300 rounded-lg text-xs">取消</button>
          <button @click="createGroup" class="px-4 py-2 bg-indigo-600 text-white rounded-lg text-xs font-semibold">保存分组</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { Plus } from 'lucide-vue-next'
import { api } from '../../api/client'

const groups = ref<any[]>([])
const showModal = ref(false)
const form = ref({
  name: '',
  region_id: 1,
  description: ''
})

async function loadGroups() {
  try {
    const res: any = await api.getNodeGroups()
    if (res.code === 0) {
      groups.value = res.data || []
    }
  } catch (e) {
    //
  }
}

async function createGroup() {
  if (!form.value.name) return
  try {
    await api.createNodeGroup(form.value)
    showModal.value = false
    loadGroups()
    alert('分组添加成功！')
  } catch (e: any) {
    alert(e.message || '添加失败')
  }
}

async function deleteGroup(id: number) {
  if (!confirm('确定删除该分组吗？')) return
  try {
    await api.deleteNodeGroup(id)
    loadGroups()
  } catch (e: any) {
    alert(e.message || '删除失败')
  }
}

onMounted(() => {
  loadGroups()
})
</script>
