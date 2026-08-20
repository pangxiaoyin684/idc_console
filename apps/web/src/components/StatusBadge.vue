<template>
  <div class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full text-xs font-medium border" :class="badgeClass">
    <span class="w-1.5 h-1.5 rounded-full" :class="dotClass"></span>
    <span>{{ labelText }}</span>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{
  status: string
}>()

const statusMap: Record<string, { label: string; badge: string; dot: string }> = {
  running: {
    label: '运行中',
    badge: 'bg-emerald-950/60 text-emerald-400 border-emerald-800/50',
    dot: 'bg-emerald-400 animate-pulse'
  },
  stopped: {
    label: '已关机',
    badge: 'bg-slate-800/60 text-slate-400 border-slate-700/50',
    dot: 'bg-slate-500'
  },
  paused: {
    label: '已暂停',
    badge: 'bg-amber-950/60 text-amber-400 border-amber-800/50',
    dot: 'bg-amber-400'
  },
  rebuilding: {
    label: '重装中',
    badge: 'bg-blue-950/60 text-blue-400 border-blue-800/50',
    dot: 'bg-blue-400 animate-ping'
  },
  creating: {
    label: '开通中',
    badge: 'bg-indigo-950/60 text-indigo-400 border-indigo-800/50',
    dot: 'bg-indigo-400 animate-pulse'
  },
  error: {
    label: '故障异常',
    badge: 'bg-rose-950/60 text-rose-400 border-rose-800/50',
    dot: 'bg-rose-500 animate-ping'
  }
}

const current = computed(() => statusMap[props.status] || {
  label: props.status || '未知',
  badge: 'bg-slate-800 text-slate-400 border-slate-700',
  dot: 'bg-slate-400'
})

const badgeClass = computed(() => current.value.badge)
const dotClass = computed(() => current.value.dot)
const labelText = computed(() => current.value.label)
</script>
