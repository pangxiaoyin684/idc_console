<template>
  <div class="space-y-6">
    <div>
      <h1 class="text-2xl font-bold text-white tracking-tight">操作日志与任务审计中心 (Logs & Task Auditing)</h1>
      <p class="text-sm text-slate-400 mt-1">全链路追踪终端用户业务操作流水、系统管理员审计记录及底层物理机异步作业。</p>
    </div>

    <!-- 3 大分类 Tab 切换 -->
    <div class="flex items-center gap-2 border-b border-slate-800 pb-2">
      <button @click="activeTab = 'user'" 
              class="px-4 py-2 text-sm font-semibold rounded-xl transition-all"
              :class="activeTab === 'user' ? 'bg-indigo-600/20 text-indigo-400 border border-indigo-500/40' : 'text-slate-400 hover:text-white'">
        终端用户业务操作日志
      </button>
      <button @click="activeTab = 'audit'" 
              class="px-4 py-2 text-sm font-semibold rounded-xl transition-all"
              :class="activeTab === 'audit' ? 'bg-indigo-600/20 text-indigo-400 border border-indigo-500/40' : 'text-slate-400 hover:text-white'">
        管理员操作审计流水
      </button>
      <button @click="activeTab = 'task'" 
              class="px-4 py-2 text-sm font-semibold rounded-xl transition-all"
              :class="activeTab === 'task' ? 'bg-indigo-600/20 text-indigo-400 border border-indigo-500/40' : 'text-slate-400 hover:text-white'">
        物理宿主机异步作业日志
      </button>
    </div>

    <!-- Tab 1: 终端用户业务操作日志 (User Operations) -->
    <div v-if="activeTab === 'user'" class="rounded-2xl bg-slate-900 border border-slate-800 overflow-hidden">
      <table class="w-full text-left text-sm text-slate-300">
        <thead class="bg-slate-800/60 text-xs font-semibold text-slate-400 uppercase border-b border-slate-800">
          <tr>
            <th class="px-6 py-4">ID</th>
            <th class="px-6 py-4">操作用户</th>
            <th class="px-6 py-4">操作动作</th>
            <th class="px-6 py-4">目标资源</th>
            <th class="px-6 py-4">客户端 IP</th>
            <th class="px-6 py-4">业务明细内容</th>
            <th class="px-6 py-4">执行时间</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-800/60 font-mono text-xs">
          <tr v-for="l in userLogs" :key="l.id" class="hover:bg-slate-800/40">
            <td class="px-6 py-4 text-slate-500">{{ l.id }}</td>
            <td class="px-6 py-4 font-bold text-white font-sans">{{ l.username }}</td>
            <td class="px-6 py-4">
              <span class="px-2 py-0.5 rounded text-[11px] bg-indigo-950/60 text-indigo-400 border border-indigo-800/50 font-sans">{{ l.action }}</span>
            </td>
            <td class="px-6 py-4 text-slate-300">{{ l.target_type }} #{{ l.target_id }}</td>
            <td class="px-6 py-4 text-slate-400">{{ l.client_ip }}</td>
            <td class="px-6 py-4 font-sans text-slate-200">{{ l.details }}</td>
            <td class="px-6 py-4 text-slate-400">{{ l.created_at }}</td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Tab 2: 管理员操作审计流水 -->
    <div v-else-if="activeTab === 'audit'" class="rounded-2xl bg-slate-900 border border-slate-800 overflow-hidden">
      <table class="w-full text-left text-sm text-slate-300">
        <thead class="bg-slate-800/60 text-xs font-semibold text-slate-400 uppercase border-b border-slate-800">
          <tr>
            <th class="px-6 py-4">ID</th>
            <th class="px-6 py-4">管理员账号</th>
            <th class="px-6 py-4">动作指令</th>
            <th class="px-6 py-4">影响模块</th>
            <th class="px-6 py-4">来源 IP</th>
            <th class="px-6 py-4">操作报文与详情</th>
            <th class="px-6 py-4">时间</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-800/60 font-mono text-xs">
          <tr v-for="l in auditLogs" :key="l.id" class="hover:bg-slate-800/40">
            <td class="px-6 py-4 text-slate-500">{{ l.id }}</td>
            <td class="px-6 py-4 font-bold text-white font-sans">{{ l.operator_name }}</td>
            <td class="px-6 py-4 font-sans font-semibold text-indigo-400">{{ l.action }}</td>
            <td class="px-6 py-4 text-slate-300">{{ l.resource_type }}</td>
            <td class="px-6 py-4 text-slate-400">{{ l.client_ip }}</td>
            <td class="px-6 py-4 text-slate-400 truncate max-w-xs">{{ l.details }}</td>
            <td class="px-6 py-4 text-slate-400">{{ l.created_at }}</td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Tab 3: 宿主机异步作业 -->
    <div v-else class="rounded-2xl bg-slate-900 border border-slate-800 overflow-hidden">
      <table class="w-full text-left text-sm text-slate-300">
        <thead class="bg-slate-800/60 text-xs font-semibold text-slate-400 uppercase border-b border-slate-800">
          <tr>
            <th class="px-6 py-4">UPID 任务流水号</th>
            <th class="px-6 py-4">物理节点</th>
            <th class="px-6 py-4">作业类型</th>
            <th class="px-6 py-4">执行状态</th>
            <th class="px-6 py-4">终端执行输出日志</th>
            <th class="px-6 py-4">启动时间</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-800/60 font-mono text-xs">
          <tr v-for="t in taskLogs" :key="t.id" class="hover:bg-slate-800/40">
            <td class="px-6 py-4 text-slate-400 truncate max-w-xs">{{ t.task_upid }}</td>
            <td class="px-6 py-4 text-white font-bold">{{ t.node_name }}</td>
            <td class="px-6 py-4 font-sans text-indigo-400">{{ t.type }}</td>
            <td class="px-6 py-4">
              <span class="px-2 py-0.5 rounded text-[11px] bg-emerald-950 text-emerald-400 border border-emerald-800">成功 (OK)</span>
            </td>
            <td class="px-6 py-4 text-slate-300 font-mono truncate max-w-sm">{{ t.log_output }}</td>
            <td class="px-6 py-4 text-slate-400">{{ t.start_time }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { api } from '../../api/client'

const activeTab = ref<'user' | 'audit' | 'task'>('user')
const userLogs = ref<any[]>([])
const auditLogs = ref<any[]>([])
const taskLogs = ref<any[]>([])

async function loadAllLogs() {
  try {
    const uRes: any = await api.getUserLogs()
    if (uRes.code === 0) userLogs.value = uRes.data || []
    const aRes: any = await api.getAuditLogs()
    if (aRes.code === 0) auditLogs.value = aRes.data || []
    const tRes: any = await api.getTaskLogs()
    if (tRes.code === 0) taskLogs.value = tRes.data || []
  } catch (e) {
    //
  }
}

onMounted(() => {
  loadAllLogs()
})
</script>
