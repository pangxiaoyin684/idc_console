<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <div>
        <h1 class="text-2xl font-bold text-white tracking-tight">安全组防火墙 (Security Groups)</h1>
        <p class="text-sm text-slate-400 mt-1">管理入站 (Inbound) 与出站 (Outbound) 端口白名单规则，阻断恶意攻击。</p>
      </div>
      <button @click="showGroupModal = true" class="px-4 py-2 bg-indigo-600 hover:bg-indigo-500 text-white rounded-xl text-sm font-semibold shadow-md shadow-indigo-600/30 flex items-center gap-2">
        <Plus class="w-4 h-4" />
        <span>新建安全组</span>
      </button>
    </div>

    <!-- 安全组选择与规则展示布局 -->
    <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
      <!-- 左侧：安全组列表 -->
      <div class="space-y-3">
        <div v-for="g in groups" :key="g.id"
             @click="selectGroup(g)"
             class="p-4 rounded-2xl border cursor-pointer transition-all"
             :class="selectedGroup?.id === g.id ? 'bg-indigo-600/10 border-indigo-500 ring-1 ring-indigo-500' : 'bg-slate-900 border-slate-800 hover:border-slate-700'">
          <div class="flex items-center justify-between">
            <h3 class="font-bold text-white text-sm">{{ g.name }}</h3>
            <span class="text-xs text-indigo-400 font-mono">ID: {{ g.id }}</span>
          </div>
          <p class="text-xs text-slate-400 mt-1">{{ g.description || '自定义防护规则' }}</p>
        </div>
      </div>

      <!-- 右侧：当前安全组规则明细 -->
      <div class="lg:col-span-2 rounded-2xl bg-slate-900 border border-slate-800 p-6 space-y-4">
        <div class="flex items-center justify-between">
          <div>
            <h3 class="font-bold text-white text-base">防火墙规则列表 ({{ selectedGroup?.name || '请选择安全组' }})</h3>
            <p class="text-xs text-slate-400 mt-0.5">规则自上而下匹配，优先级越小越优先执行。</p>
          </div>
          <button @click="showRuleModal = true" class="px-3 py-1.5 bg-indigo-600 hover:bg-indigo-500 text-white rounded-lg text-xs font-semibold flex items-center gap-1">
            <Plus class="w-3.5 h-3.5" />
            <span>添加规则</span>
          </button>
        </div>

        <div class="rounded-xl border border-slate-800 overflow-hidden">
          <table class="w-full text-left text-xs font-mono text-slate-300">
            <thead class="bg-slate-800/60 text-slate-400 uppercase border-b border-slate-800">
              <tr>
                <th class="px-4 py-3">方向</th>
                <th class="px-4 py-3">策略</th>
                <th class="px-4 py-3">协议</th>
                <th class="px-4 py-3">端口范围</th>
                <th class="px-4 py-3">授权网段</th>
                <th class="px-4 py-3">说明</th>
                <th class="px-4 py-3 text-right">操作</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-slate-800/60">
              <tr v-for="r in rules" :key="r.id" class="hover:bg-slate-800/40">
                <td class="px-4 py-3">
                  <span class="text-indigo-400 uppercase">{{ r.direction }}</span>
                </td>
                <td class="px-4 py-3">
                  <span v-if="r.action === 'accept'" class="text-emerald-400">ACCEPT (放行)</span>
                  <span v-else class="text-rose-400">DROP (阻断)</span>
                </td>
                <td class="px-4 py-3 text-white">{{ r.protocol.toUpperCase() }}</td>
                <td class="px-4 py-3 font-bold text-slate-200">{{ r.port_range }}</td>
                <td class="px-4 py-3 text-slate-400">{{ r.cidr_ip }}</td>
                <td class="px-4 py-3 text-slate-300 font-sans">{{ r.description || '-' }}</td>
                <td class="px-4 py-3 text-right">
                  <button @click="deleteRule(r.id)" class="text-rose-400 hover:underline">删除</button>
                </td>
              </tr>
              <tr v-if="rules.length === 0">
                <td colspan="7" class="px-4 py-8 text-center text-slate-500">暂无规则记录</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>

    <!-- 添加安全组弹窗 -->
    <div v-if="showGroupModal" class="fixed inset-0 z-50 bg-black/60 backdrop-blur-sm flex items-center justify-center p-4">
      <div class="bg-slate-900 border border-slate-800 rounded-2xl p-6 w-full max-w-md space-y-4">
        <h3 class="font-bold text-white text-base">新建安全组</h3>
        <div class="space-y-3 text-xs">
          <div>
            <label class="block text-slate-400 mb-1">安全组名称</label>
            <input v-model="groupForm.name" type="text" placeholder="例如: 生产网站放行规则" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white" />
          </div>
          <div>
            <label class="block text-slate-400 mb-1">描述说明</label>
            <input v-model="groupForm.description" type="text" placeholder="例如: 开放 80, 443 和 SSH" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white" />
          </div>
        </div>
        <div class="flex items-center justify-end gap-2 pt-2">
          <button @click="showGroupModal = false" class="px-4 py-2 bg-slate-800 text-slate-300 rounded-lg text-xs">取消</button>
          <button @click="createGroup" class="px-4 py-2 bg-indigo-600 text-white rounded-lg text-xs font-semibold">保存安全组</button>
        </div>
      </div>
    </div>

    <!-- 添加规则弹窗 -->
    <div v-if="showRuleModal" class="fixed inset-0 z-50 bg-black/60 backdrop-blur-sm flex items-center justify-center p-4">
      <div class="bg-slate-900 border border-slate-800 rounded-2xl p-6 w-full max-w-md space-y-4">
        <h3 class="font-bold text-white text-base">添加安全组规则</h3>
        <div class="space-y-3 text-xs">
          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="block text-slate-400 mb-1">规则方向</label>
              <select v-model="ruleForm.direction" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white">
                <option value="inbound">入站 (Inbound)</option>
                <option value="outbound">出站 (Outbound)</option>
              </select>
            </div>
            <div>
              <label class="block text-slate-400 mb-1">策略动作</label>
              <select v-model="ruleForm.action" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white">
                <option value="accept">放行 (ACCEPT)</option>
                <option value="drop">阻断 (DROP)</option>
              </select>
            </div>
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="block text-slate-400 mb-1">协议</label>
              <select v-model="ruleForm.protocol" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white">
                <option value="tcp">TCP</option>
                <option value="udp">UDP</option>
                <option value="icmp">ICMP (Ping)</option>
                <option value="all">ALL (所有协议)</option>
              </select>
            </div>
            <div>
              <label class="block text-slate-400 mb-1">端口范围</label>
              <input v-model="ruleForm.port_range" type="text" placeholder="例如: 80 或 1-65535" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-mono" />
            </div>
          </div>
          <div>
            <label class="block text-slate-400 mb-1">授权源 IP 网段</label>
            <input v-model="ruleForm.cidr_ip" type="text" placeholder="0.0.0.0/0" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-mono" />
          </div>
          <div>
            <label class="block text-slate-400 mb-1">规则备注说明</label>
            <input v-model="ruleForm.description" type="text" placeholder="例如: 网页 HTTP 流量放行" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white" />
          </div>
        </div>
        <div class="flex items-center justify-end gap-2 pt-2">
          <button @click="showRuleModal = false" class="px-4 py-2 bg-slate-800 text-slate-300 rounded-lg text-xs">取消</button>
          <button @click="createRule" class="px-4 py-2 bg-indigo-600 text-white rounded-lg text-xs font-semibold">保存规则</button>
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
const selectedGroup = ref<any>(null)
const rules = ref<any[]>([])

const showGroupModal = ref(false)
const showRuleModal = ref(false)

const groupForm = ref({ name: '', description: '' })
const ruleForm = ref({
  direction: 'inbound',
  action: 'accept',
  protocol: 'tcp',
  port_range: '80',
  cidr_ip: '0.0.0.0/0',
  description: ''
})

async function loadGroups() {
  try {
    const res: any = await api.getSecurityGroups()
    if (res.code === 0) {
      groups.value = res.data || []
      if (groups.value.length > 0 && !selectedGroup.value) {
        selectGroup(groups.value[0])
      }
    }
  } catch (e) {
    //
  }
}

async function selectGroup(g: any) {
  selectedGroup.value = g
  try {
    const res: any = await api.getSecurityRules(g.id)
    if (res.code === 0) {
      rules.value = res.data || []
    }
  } catch (e) {
    //
  }
}

async function createGroup() {
  if (!groupForm.value.name) return
  try {
    await api.createSecurityGroup(groupForm.value)
    showGroupModal.value = false
    loadGroups()
    alert('安全组已创建！')
  } catch (e: any) {
    alert(e.message || '创建失败')
  }
}

async function createRule() {
  if (!selectedGroup.value) return
  try {
    await api.createSecurityRule(selectedGroup.value.id, ruleForm.value)
    showRuleModal.value = false
    selectGroup(selectedGroup.value)
    alert('规则已添加！')
  } catch (e: any) {
    alert(e.message || '添加失败')
  }
}

async function deleteRule(ruleId: number) {
  if (!confirm('确定要删除该规则吗？')) return
  try {
    await api.deleteSecurityRule(ruleId)
    selectGroup(selectedGroup.value)
  } catch (e: any) {
    alert(e.message || '删除失败')
  }
}

onMounted(() => {
  loadGroups()
})
</script>
