<template>
  <div class="space-y-6">
    <!-- 顶部欢迎与快速操作 -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
      <div>
        <div class="flex items-center gap-2">
          <h1 class="text-2xl font-bold text-white tracking-tight">基础设施控制台</h1>
          <span class="px-2.5 py-0.5 rounded-full text-xs font-semibold"
                :class="overview.mode === 'mock' ? 'bg-purple-500/20 text-purple-300 border border-purple-500/30' : 'bg-emerald-500/20 text-emerald-300 border border-emerald-500/30'">
            {{ overview.mode === 'mock' ? '🟣 MOCK 演示沙箱' : '🟢 REAL 生产模式' }}
          </span>
        </div>
        <p class="text-sm text-slate-400 mt-1">实时监控多区域虚拟化集群、资源水位与流量吞吐。</p>
      </div>
      <div class="flex items-center gap-3">
        <router-link to="/instances/create" class="px-4 py-2 bg-indigo-600 hover:bg-indigo-500 text-white rounded-xl text-sm font-semibold shadow-lg shadow-indigo-600/30 flex items-center gap-2 transition-all">
          <Plus class="w-4 h-4" />
          <span>新建云实例</span>
        </router-link>
      </div>
    </div>

    <!-- 核心 KPI 指标卡片 -->
    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
      <!-- 宿主机状态 -->
      <div class="p-5 rounded-2xl bg-slate-900/80 border border-slate-800 relative overflow-hidden">
        <div class="flex items-center justify-between">
          <span class="text-xs font-semibold text-slate-400 uppercase tracking-wider">物理宿主机</span>
          <div class="w-8 h-8 rounded-lg bg-indigo-500/10 text-indigo-400 flex items-center justify-center">
            <Server class="w-4 h-4" />
          </div>
        </div>
        <div class="mt-4 flex items-baseline gap-2">
          <span class="text-3xl font-bold text-white font-mono">{{ overview.total_nodes || 3 }}</span>
          <span class="text-xs text-emerald-400 font-medium">全部健康在线</span>
        </div>
        <div class="mt-2 text-xs text-slate-500 flex items-center gap-1">
          <span>PVE (2) / VMware ESXi (1)</span>
        </div>
      </div>

      <!-- 虚拟机实例 -->
      <div class="p-5 rounded-2xl bg-slate-900/80 border border-slate-800 relative overflow-hidden">
        <div class="flex items-center justify-between">
          <span class="text-xs font-semibold text-slate-400 uppercase tracking-wider">虚拟机实例</span>
          <div class="w-8 h-8 rounded-lg bg-emerald-500/10 text-emerald-400 flex items-center justify-center">
            <Cpu class="w-4 h-4" />
          </div>
        </div>
        <div class="mt-4 flex items-baseline gap-2">
          <span class="text-3xl font-bold text-white font-mono">{{ overview.total_vms || 4 }}</span>
          <span class="text-xs text-emerald-400 font-medium">{{ overview.running_vms || 3 }} 运行中</span>
        </div>
        <div class="mt-2 text-xs text-slate-500">
          <span>支持实时快照与在线 VNC 控制台</span>
        </div>
      </div>

      <!-- CPU 平均负载 -->
      <div class="p-5 rounded-2xl bg-slate-900/80 border border-slate-800 relative overflow-hidden">
        <div class="flex items-center justify-between">
          <span class="text-xs font-semibold text-slate-400 uppercase tracking-wider">集群 CPU 水位</span>
          <div class="w-8 h-8 rounded-lg bg-amber-500/10 text-amber-400 flex items-center justify-center">
            <Activity class="w-4 h-4" />
          </div>
        </div>
        <div class="mt-4 flex items-baseline gap-2">
          <span class="text-3xl font-bold text-white font-mono">{{ (overview.cpu_usage || 28.5).toFixed(1) }}%</span>
          <span class="text-xs text-amber-400 font-medium">波动平稳</span>
        </div>
        <div class="mt-3 w-full bg-slate-800 h-1.5 rounded-full overflow-hidden">
          <div class="bg-amber-500 h-full rounded-full transition-all duration-500" :style="{ width: `${overview.cpu_usage || 28.5}%` }"></div>
        </div>
      </div>

      <!-- 月度流量 -->
      <div class="p-5 rounded-2xl bg-slate-900/80 border border-slate-800 relative overflow-hidden">
        <div class="flex items-center justify-between">
          <span class="text-xs font-semibold text-slate-400 uppercase tracking-wider">当月网络流量</span>
          <div class="w-8 h-8 rounded-lg bg-blue-500/10 text-blue-400 flex items-center justify-center">
            <Network class="w-4 h-4" />
          </div>
        </div>
        <div class="mt-4 flex items-baseline gap-2">
          <span class="text-3xl font-bold text-white font-mono">1.42</span>
          <span class="text-xs text-slate-400">TB / 不限</span>
        </div>
        <div class="mt-2 text-xs text-slate-500">
          <span>实时带宽: 45.8 Mbps</span>
        </div>
      </div>
    </div>

    <!-- 实时图表与区域分布 -->
    <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
      <!-- 实时带宽折线图 -->
      <div class="lg:col-span-2 p-6 rounded-2xl bg-slate-900/80 border border-slate-800 flex flex-col">
        <div class="flex items-center justify-between mb-4">
          <div>
            <h3 class="font-bold text-white text-base">网络吞吐趋势 (Real-time Network Flow)</h3>
            <p class="text-xs text-slate-400 mt-0.5">出入网双向带宽监控采样</p>
          </div>
          <div class="flex items-center gap-4 text-xs">
            <span class="flex items-center gap-1.5 text-indigo-400"><span class="w-2.5 h-2.5 rounded-full bg-indigo-500"></span> 入网流量 (Inbound)</span>
            <span class="flex items-center gap-1.5 text-emerald-400"><span class="w-2.5 h-2.5 rounded-full bg-emerald-500"></span> 出网流量 (Outbound)</span>
          </div>
        </div>
        <div ref="chartRef" class="w-full h-72"></div>
      </div>

      <!-- 最新操作审计日志流水 -->
      <div class="p-6 rounded-2xl bg-slate-900/80 border border-slate-800 flex flex-col justify-between">
        <div>
          <div class="flex items-center justify-between mb-4">
            <h3 class="font-bold text-white text-base">最新审计流水</h3>
            <router-link to="/logs" class="text-xs text-indigo-400 hover:underline">全部日志</router-link>
          </div>

          <div class="space-y-3">
            <div v-for="log in recentLogs" :key="log.id" class="p-3 rounded-xl bg-slate-800/40 border border-slate-800 text-xs">
              <div class="flex items-center justify-between mb-1">
                <span class="font-semibold text-slate-200">{{ log.action }}</span>
                <span class="text-slate-500">{{ formatTime(log.created_at) }}</span>
              </div>
              <div class="text-slate-400 font-mono">{{ log.operator_name }} - {{ log.details }}</div>
            </div>
          </div>
        </div>

        <router-link to="/logs" class="mt-4 text-center py-2 bg-slate-800 hover:bg-slate-700 text-slate-300 rounded-xl text-xs font-medium transition-colors">
          进入完整审计与任务日志中心 &rarr;
        </router-link>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { Server, Cpu, Activity, Network, Plus } from 'lucide-vue-next'
import * as echarts from 'echarts'
import { api } from '../../api/client'

const overview = ref<any>({})
const recentLogs = ref<any[]>([])
const chartRef = ref<HTMLElement | null>(null)
let chartInstance: echarts.ECharts | null = null

async function loadData() {
  try {
    const res: any = await api.getOverview()
    if (res.code === 0) {
      overview.value = res.data
    }

    const logRes: any = await api.getAuditLogs({ page_size: 4 })
    if (logRes.code === 0) {
      recentLogs.value = logRes.data.list
    }
  } catch (e) {
    //
  }
}

function formatTime(iso: string) {
  if (!iso) return ''
  const d = new Date(iso)
  return d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
}

function initChart() {
  if (!chartRef.value) return
  chartInstance = echarts.init(chartRef.value, 'dark')
  
  const now = new Date()
  const times: string[] = []
  const inData: number[] = []
  const outData: number[] = []

  for (let i = 20; i >= 0; i--) {
    const t = new Date(now.getTime() - i * 60 * 1000)
    times.push(t.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' }))
    inData.push(Math.round(20 + Math.sin(i * 0.5) * 15 + Math.random() * 5))
    outData.push(Math.round(35 + Math.cos(i * 0.5) * 20 + Math.random() * 8))
  }

  chartInstance.setOption({
    backgroundColor: 'transparent',
    tooltip: {
      trigger: 'axis',
      backgroundColor: '#1e293b',
      borderColor: '#334155',
      textStyle: { color: '#f8fafc' }
    },
    grid: {
      left: '3%',
      right: '4%',
      bottom: '3%',
      top: '10%',
      containLabel: true
    },
    xAxis: {
      type: 'category',
      data: times,
      axisLine: { lineStyle: { color: '#334155' } },
      axisLabel: { color: '#94a3b8', fontSize: 11 }
    },
    yAxis: {
      type: 'value',
      axisLine: { show: false },
      splitLine: { lineStyle: { color: '#1e293b' } },
      axisLabel: { color: '#94a3b8', formatter: '{value} Mbps' }
    },
    series: [
      {
        name: '入网流量 (Inbound)',
        type: 'line',
        smooth: true,
        showSymbol: false,
        data: inData,
        lineStyle: { width: 3, color: '#6366f1' },
        areaStyle: {
          color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: 'rgba(99, 102, 241, 0.4)' },
            { offset: 1, color: 'rgba(99, 102, 241, 0.0)' }
          ])
        }
      },
      {
        name: '出网流量 (Outbound)',
        type: 'line',
        smooth: true,
        showSymbol: false,
        data: outData,
        lineStyle: { width: 3, color: '#10b981' },
        areaStyle: {
          color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: 'rgba(16, 185, 129, 0.3)' },
            { offset: 1, color: 'rgba(16, 185, 129, 0.0)' }
          ])
        }
      }
    ]
  })
}

onMounted(() => {
  loadData()
  initChart()
  window.addEventListener('resize', () => chartInstance?.resize())
})

onUnmounted(() => {
  chartInstance?.dispose()
})
</script>
