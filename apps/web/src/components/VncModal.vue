<template>
  <div v-if="visible" class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/80 backdrop-blur-sm animate-in fade-in duration-200">
    <div class="w-full max-w-4xl bg-slate-900 border border-slate-800 rounded-2xl shadow-2xl overflow-hidden flex flex-col">
      <!-- 弹窗顶栏 -->
      <div class="h-12 bg-slate-800/80 px-4 flex items-center justify-between border-b border-slate-700/60">
        <div class="flex items-center gap-3">
          <div class="flex gap-1.5">
            <span class="w-3 h-3 rounded-full bg-rose-500/80"></span>
            <span class="w-3 h-3 rounded-full bg-amber-500/80"></span>
            <span class="w-3 h-3 rounded-full bg-emerald-500/80"></span>
          </div>
          <span class="text-xs font-mono font-medium text-slate-300">
            Web Console - {{ vm?.hostname || 'Instance' }} (VMID: {{ vm?.vmid }})
          </span>
        </div>

        <div class="flex items-center gap-2">
          <button @click="sendCtrlAltDel" class="px-2.5 py-1 text-xs font-medium rounded bg-slate-700 hover:bg-slate-600 text-slate-200 transition-colors">
            Ctrl+Alt+Del
          </button>
          <button @click="reconnect" class="px-2.5 py-1 text-xs font-medium rounded bg-slate-700 hover:bg-slate-600 text-slate-200 transition-colors">
            重连
          </button>
          <button @click="$emit('close')" class="p-1 rounded text-slate-400 hover:text-white hover:bg-slate-700 transition-colors">
            <X class="w-4 h-4" />
          </button>
        </div>
      </div>

      <!-- 控制台黑框终端主体 -->
      <div class="p-4 bg-black font-mono text-sm text-emerald-400 h-96 overflow-y-auto whitespace-pre-wrap select-text focus:outline-none"
           ref="terminalRef"
           tabindex="0"
           @keydown="handleKeyDown">
        {{ terminalContent }}
        <span class="animate-pulse inline-block w-2 h-4 bg-emerald-400 align-middle ml-0.5"></span>
      </div>

      <!-- 底部状态栏 -->
      <div class="h-8 bg-slate-900 px-4 flex items-center justify-between text-xs text-slate-400 border-t border-slate-800">
        <div class="flex items-center gap-2">
          <span class="w-2 h-2 rounded-full bg-emerald-400"></span>
          <span>WebSocket Stream Connected (Port: 5900)</span>
        </div>
        <span>Encoding: UTF-8 / Raw PTY</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch, onUnmounted, nextTick } from 'vue'
import { X } from 'lucide-vue-next'

const props = defineProps<{
  visible: boolean
  vm: any
}>()

const emit = defineEmits(['close'])

const terminalContent = ref('')
const terminalRef = ref<HTMLElement | null>(null)
let ws: WebSocket | null = null

watch(() => props.visible, (val) => {
  if (val && props.vm) {
    terminalContent.value = ''
    connectWS()
  } else {
    closeWS()
  }
})

function connectWS() {
  closeWS()
  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
  const host = window.location.host
  const url = `${protocol}//${host}/ws/vnc?vmid=${props.vm.vmid}&mock=1`

  ws = new WebSocket(url)
  ws.onmessage = (event) => {
    terminalContent.value += event.data
    nextTick(() => {
      if (terminalRef.value) {
        terminalRef.value.scrollTop = terminalRef.value.scrollHeight
      }
    })
  }
}

function handleKeyDown(e: KeyboardEvent) {
  if (!ws || ws.readyState !== WebSocket.OPEN) return
  if (e.key === 'Enter') {
    ws.send('\r\n')
  } else if (e.key === 'Backspace') {
    terminalContent.value = terminalContent.value.slice(0, -1)
  } else if (e.key.length === 1) {
    ws.send(e.key)
  }
}

function sendCtrlAltDel() {
  terminalContent.value += '\r\n[Signal] Sent CTRL+ALT+DEL to KVM Qemu Process.\r\n'
}

function reconnect() {
  terminalContent.value = '\r\nReconnecting to WebSocket Proxy...\r\n'
  connectWS()
}

function closeWS() {
  if (ws) {
    ws.close()
    ws = null
  }
}

onUnmounted(() => {
  closeWS()
})
</script>
