<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <div>
        <h1 class="text-2xl font-bold text-white tracking-tight">用户与权限管理 (User Access Control)</h1>
        <p class="text-sm text-slate-400 mt-1">管理系统运维人员、安全审计员与企业租户账号、信用额度及 RBAC 访问权限。</p>
      </div>
      <button @click="showModal = true" class="px-4 py-2 bg-indigo-600 hover:bg-indigo-500 text-white rounded-xl text-sm font-semibold shadow-md shadow-indigo-600/30 flex items-center gap-2">
        <Plus class="w-4 h-4" />
        <span>添加管理员/用户</span>
      </button>
    </div>

    <div class="rounded-2xl bg-slate-900 border border-slate-800 overflow-hidden">
      <table class="w-full text-left text-sm text-slate-300">
        <thead class="bg-slate-800/60 text-xs font-semibold text-slate-400 uppercase border-b border-slate-800">
          <tr>
            <th class="px-6 py-4">用户名 / 真实姓名</th>
            <th class="px-6 py-4">角色类型</th>
            <th class="px-6 py-4">所属企业 / 部门</th>
            <th class="px-6 py-4">账户余额 / 信用额度</th>
            <th class="px-6 py-4">联系方式</th>
            <th class="px-6 py-4">状态</th>
            <th class="px-6 py-4 text-right">操作</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-800/60 font-mono text-xs">
          <tr v-for="u in users" :key="u.id" class="hover:bg-slate-800/40">
            <td class="px-6 py-4">
              <div class="font-bold text-white font-sans text-sm">{{ u.username }}</div>
              <div class="text-slate-400 font-sans">{{ u.real_name || '未设置' }}</div>
            </td>
            <td class="px-6 py-4 font-sans">
              <span v-if="u.role === 'super_admin'" class="px-2 py-0.5 rounded bg-indigo-950 text-indigo-400 border border-indigo-800/40">系统超级管理员</span>
              <span v-else-if="u.role === 'operator'" class="px-2 py-0.5 rounded bg-emerald-950 text-emerald-400 border border-emerald-800/40">运维操作工程师</span>
              <span v-else-if="u.role === 'auditor'" class="px-2 py-0.5 rounded bg-amber-950 text-amber-400 border border-amber-800/40">安全合规审计员</span>
              <span v-else class="px-2 py-0.5 rounded bg-slate-800 text-slate-400">企业租户客户</span>
            </td>
            <td class="px-6 py-4 text-slate-300 font-sans">{{ u.company_name || '云平台运营中心' }}</td>
            <td class="px-6 py-4">
              <div class="text-indigo-400 font-bold">&yen;{{ (u.balance || 0).toFixed(2) }}</div>
              <div class="text-slate-500 text-[11px]">信用: &yen;{{ (u.credit_limit || 0).toFixed(2) }}</div>
            </td>
            <td class="px-6 py-4 text-slate-400">
              <div>{{ u.email || '-' }}</div>
              <div class="text-slate-500">{{ u.phone || '-' }}</div>
            </td>
            <td class="px-6 py-4">
              <span class="text-emerald-400 font-sans">正常生效</span>
            </td>
            <td class="px-6 py-4 text-right">
              <button v-if="u.id !== 1" @click="deleteUser(u.id)" class="text-rose-400 hover:underline">删除</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- 添加用户弹窗 -->
    <div v-if="showModal" class="fixed inset-0 z-50 bg-black/60 backdrop-blur-sm flex items-center justify-center p-4">
      <div class="bg-slate-900 border border-slate-800 rounded-2xl p-6 w-full max-w-md space-y-4 max-h-[90vh] overflow-y-auto">
        <h3 class="font-bold text-white text-base">添加管理员 / 租户用户</h3>
        <div class="space-y-3 text-xs">
          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="block text-slate-400 mb-1">登录用户名 *</label>
              <input v-model="form.username" type="text" placeholder="例如: ops_zhang" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-mono" />
            </div>
            <div>
              <label class="block text-slate-400 mb-1">初始密码 *</label>
              <input v-model="form.password" type="password" placeholder="至少 8 位字符" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-mono" />
            </div>
          </div>

          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="block text-slate-400 mb-1">真实姓名 *</label>
              <input v-model="form.real_name" type="text" placeholder="例如: 张伟" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white" />
            </div>
            <div>
              <label class="block text-slate-400 mb-1">角色权限</label>
              <select v-model="form.role" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white">
                <option value="operator">运维操作工程师 (Operator)</option>
                <option value="auditor">安全合规审计员 (Auditor)</option>
                <option value="super_admin">超级管理员 (Super Admin)</option>
                <option value="customer">企业客户租户 (Customer)</option>
              </select>
            </div>
          </div>

          <div>
            <label class="block text-slate-400 mb-1">所属企业 / 部门</label>
            <input v-model="form.company_name" type="text" placeholder="例如: 华东数据中心网络运营部" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white" />
          </div>

          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="block text-slate-400 mb-1">联系邮箱</label>
              <input v-model="form.email" type="email" placeholder="user@company.com" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-mono" />
            </div>
            <div>
              <label class="block text-slate-400 mb-1">联系手机</label>
              <input v-model="form.phone" type="text" placeholder="13800000000" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-mono" />
            </div>
          </div>

          <div class="grid grid-cols-2 gap-3">
            <div>
              <label class="block text-slate-400 mb-1">初始充值余额 (&yen;)</label>
              <input v-model.number="form.balance" type="number" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-mono" />
            </div>
            <div>
              <label class="block text-slate-400 mb-1">信用透支额度 (&yen;)</label>
              <input v-model.number="form.credit_limit" type="number" class="w-full px-3 py-2 bg-slate-800 rounded-lg border border-slate-700 text-white font-mono" />
            </div>
          </div>
        </div>

        <div class="flex items-center justify-end gap-2 pt-3 border-t border-slate-800">
          <button @click="showModal = false" class="px-4 py-2 bg-slate-800 text-slate-300 rounded-lg text-xs">取消</button>
          <button @click="createUser" class="px-4 py-2 bg-indigo-600 text-white rounded-lg text-xs font-semibold">保存用户</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { Plus } from 'lucide-vue-next'
import { api } from '../../api/client'

const users = ref<any[]>([])
const showModal = ref(false)
const form = ref({
  username: '',
  password: '',
  real_name: '',
  email: '',
  phone: '',
  role: 'operator',
  company_name: '',
  balance: 0,
  credit_limit: 0
})

async function loadUsers() {
  try {
    const res: any = await api.getUsers()
    if (res.code === 0) {
      users.value = res.data || []
    }
  } catch (e) {
    //
  }
}

async function createUser() {
  if (!form.value.username || !form.value.password) {
    alert('请填写用户名与登录密码！')
    return
  }
  try {
    await api.createUser(form.value)
    showModal.value = false
    loadUsers()
    alert('用户/管理员添加成功！')
  } catch (e: any) {
    alert(e.message || '创建失败')
  }
}

async function deleteUser(id: number) {
  if (!confirm('确定要删除该账号吗？')) return
  try {
    await api.deleteUser(id)
    loadUsers()
  } catch (e: any) {
    alert(e.message || '删除失败')
  }
}

onMounted(() => {
  loadUsers()
})
</script>
