<template>
  <div class="space-y-6 max-w-5xl mx-auto">
    <div>
      <h1 class="text-2xl font-bold text-white tracking-tight">生态与系统全局配置 (System & Ecosystem Settings)</h1>
      <p class="text-sm text-slate-400 mt-1">配置站点属性、飞书与邮件通知通道、QoS 流量策略、访问入口域名及数据库容灾备份。</p>
    </div>

    <!-- 6 大分类 Tab 切换 -->
    <div class="flex items-center gap-2 border-b border-slate-800 pb-2 overflow-x-auto">
      <button @click="activeTab = 'basic'" class="px-4 py-2 text-xs font-semibold rounded-xl transition-all whitespace-nowrap"
              :class="activeTab === 'basic' ? 'bg-indigo-600/20 text-indigo-400 border border-indigo-500/40' : 'text-slate-400 hover:text-white'">
        1. 基础系统设置
      </button>
      <button @click="activeTab = 'notify'" class="px-4 py-2 text-xs font-semibold rounded-xl transition-all whitespace-nowrap"
              :class="activeTab === 'notify' ? 'bg-indigo-600/20 text-indigo-400 border border-indigo-500/40' : 'text-slate-400 hover:text-white'">
        2. 飞书与邮件通知
      </button>
      <button @click="activeTab = 'traffic'" class="px-4 py-2 text-xs font-semibold rounded-xl transition-all whitespace-nowrap"
              :class="activeTab === 'traffic' ? 'bg-indigo-600/20 text-indigo-400 border border-indigo-500/40' : 'text-slate-400 hover:text-white'">
        3. 全局流量与 QoS
      </button>
      <button @click="activeTab = 'entry'" class="px-4 py-2 text-xs font-semibold rounded-xl transition-all whitespace-nowrap"
              :class="activeTab === 'entry' ? 'bg-indigo-600/20 text-indigo-400 border border-indigo-500/40' : 'text-slate-400 hover:text-white'">
        4. 访问入口与域名
      </button>
      <button @click="activeTab = 'recycle'" class="px-4 py-2 text-xs font-semibold rounded-xl transition-all whitespace-nowrap"
              :class="activeTab === 'recycle' ? 'bg-indigo-600/20 text-indigo-400 border border-indigo-500/40' : 'text-slate-400 hover:text-white'">
        5. 回收站与生命周期
      </button>
      <button @click="activeTab = 'backup'" class="px-4 py-2 text-xs font-semibold rounded-xl transition-all whitespace-nowrap"
              :class="activeTab === 'backup' ? 'bg-indigo-600/20 text-indigo-400 border border-indigo-500/40' : 'text-slate-400 hover:text-white'">
        6. 数据库热备份
      </button>
    </div>

    <!-- Tab 1: 基础系统设置 -->
    <div v-if="activeTab === 'basic'" class="p-6 rounded-2xl bg-slate-900 border border-slate-800 space-y-4">
      <h3 class="font-bold text-white text-base">系统基础站点配置</h3>
      <div class="grid grid-cols-2 gap-4 text-xs">
        <div>
          <label class="block text-slate-300 font-medium mb-1">控制台站点标题 (Site Title)</label>
          <input v-model="form.site_title" type="text" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white" />
        </div>
        <div>
          <label class="block text-slate-300 font-medium mb-1">ICP 备案编号</label>
          <input v-model="form.icp_number" type="text" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
        </div>
      </div>
      <div class="pt-4 border-t border-slate-800 flex justify-end">
        <button @click="saveConfig" class="px-6 py-2 bg-indigo-600 text-white rounded-xl text-xs font-semibold shadow">保存设置</button>
      </div>
    </div>

    <!-- Tab 2: 飞书与邮件通知 -->
    <div v-else-if="activeTab === 'notify'" class="space-y-6">
      <!-- 飞书告警卡片 -->
      <div class="p-6 rounded-2xl bg-slate-900 border border-slate-800 space-y-4">
        <div class="flex items-center justify-between">
          <h3 class="font-bold text-white text-base">飞书 (Lark) 交互卡片机器人通道</h3>
          <button @click="testLark" class="px-3.5 py-1.5 bg-indigo-600/20 text-indigo-400 border border-indigo-500/40 rounded-lg text-xs font-semibold">
            发送测试卡片
          </button>
        </div>
        <div class="space-y-3 text-xs">
          <div>
            <label class="block text-slate-300 font-medium mb-1">Webhook URL</label>
            <input v-model="form.lark_webhook" type="text" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
          </div>
          <div class="grid grid-cols-2 gap-4">
            <div>
              <label class="block text-slate-300 font-medium mb-1">App ID</label>
              <input v-model="form.lark_app_id" type="text" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
            </div>
            <div>
              <label class="block text-slate-300 font-medium mb-1">App Secret</label>
              <input v-model="form.lark_app_secret" type="password" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
            </div>
          </div>
        </div>
      </div>

      <!-- QQ 邮件 SMTP -->
      <div class="p-6 rounded-2xl bg-slate-900 border border-slate-800 space-y-4">
        <div class="flex items-center justify-between">
          <h3 class="font-bold text-white text-base">QQ 邮箱 SMTP SSL (465) 通道</h3>
          <button @click="testEmail" class="px-3.5 py-1.5 bg-emerald-600/20 text-emerald-400 border border-emerald-500/40 rounded-lg text-xs font-semibold">
            发送测试邮件
          </button>
        </div>
        <div class="grid grid-cols-3 gap-4 text-xs">
          <div>
            <label class="block text-slate-300 font-medium mb-1">SMTP 主机</label>
            <input v-model="form.smtp_host" type="text" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
          </div>
          <div>
            <label class="block text-slate-300 font-medium mb-1">端口</label>
            <input v-model.number="form.smtp_port" type="number" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
          </div>
          <div>
            <label class="block text-slate-300 font-medium mb-1">授权码 / 密码</label>
            <input v-model="form.smtp_pass" type="password" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
          </div>
        </div>
      </div>

      <div class="flex justify-end">
        <button @click="saveConfig" class="px-6 py-2 bg-indigo-600 text-white rounded-xl text-xs font-semibold shadow">保存通知通道</button>
      </div>
    </div>

    <!-- Tab 3: 全局流量与 QoS -->
    <div v-else-if="activeTab === 'traffic'" class="p-6 rounded-2xl bg-slate-900 border border-slate-800 space-y-4">
      <h3 class="font-bold text-white text-base">全局流量配额与超额策略</h3>
      <div class="grid grid-cols-2 gap-4 text-xs">
        <div>
          <label class="block text-slate-300 font-medium mb-1">月度流量统计重置日</label>
          <input v-model.number="form.traffic_reset_day" type="number" min="1" max="28" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
        </div>
        <div>
          <label class="block text-slate-300 font-medium mb-1">超额自动处理策略</label>
          <select v-model="form.traffic_over_action" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-sans">
            <option value="stop">自动关机停机</option>
            <option value="limit">限制为 1Mbps 限速</option>
            <option value="notify">仅发送告警不限制</option>
          </select>
        </div>
      </div>
      <div class="pt-4 border-t border-slate-800 flex justify-end">
        <button @click="saveConfig" class="px-6 py-2 bg-indigo-600 text-white rounded-xl text-xs font-semibold shadow">保存流量策略</button>
      </div>
    </div>

    <!-- Tab 4: 访问入口与域名 -->
    <div v-else-if="activeTab === 'entry'" class="p-6 rounded-2xl bg-slate-900 border border-slate-800 space-y-4">
      <h3 class="font-bold text-white text-base">访问入口与 VNC 代理域名绑定</h3>
      <div class="grid grid-cols-2 gap-4 text-xs">
        <div>
          <label class="block text-slate-300 font-medium mb-1">控制台主入口域名</label>
          <input v-model="form.entry_domain" type="text" placeholder="https://console.idc.dev" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
        </div>
        <div>
          <label class="block text-slate-300 font-medium mb-1">VNC WebSocket 代理域名与端口</label>
          <input v-model="form.vnc_ws_entry" type="text" placeholder="wss://vnc.idc.dev:1314" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
        </div>
      </div>
      <div class="pt-4 border-t border-slate-800 flex justify-end">
        <button @click="saveConfig" class="px-6 py-2 bg-indigo-600 text-white rounded-xl text-xs font-semibold shadow">保存入口绑定</button>
      </div>
    </div>

    <!-- Tab 5: 回收站与生命周期 -->
    <div v-else-if="activeTab === 'recycle'" class="p-6 rounded-2xl bg-slate-900 border border-slate-800 space-y-4">
      <h3 class="font-bold text-white text-base">云主机生命周期与回收站策略</h3>
      <div class="grid grid-cols-2 gap-4 text-xs">
        <div>
          <label class="block text-slate-300 font-medium mb-1">实例到期未续费自动归档至回收站 (天)</label>
          <input v-model.number="form.recycle_expire_days" type="number" min="1" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
        </div>
        <div>
          <label class="block text-slate-300 font-medium mb-1">回收站保留天数 (超期自动彻底粉碎释放)</label>
          <input v-model.number="form.recycle_keep_days" type="number" min="1" class="w-full px-3 py-2 bg-slate-800 rounded-xl border border-slate-700 text-white font-mono" />
        </div>
      </div>
      <div class="pt-4 border-t border-slate-800 flex justify-end">
        <button @click="saveConfig" class="px-6 py-2 bg-indigo-600 text-white rounded-xl text-xs font-semibold shadow">保存回收站规则</button>
      </div>
    </div>

    <!-- Tab 6: 数据库热备份 -->
    <div v-else class="space-y-4">
      <div class="p-6 rounded-2xl bg-slate-900 border border-slate-800 flex items-center justify-between">
        <div>
          <h3 class="font-bold text-white text-base">MySQL 数据库全量热备份</h3>
          <p class="text-xs text-slate-400 mt-0.5">即时导出系统表结构、租户实例与配置快照并保存在本地备份目录。</p>
        </div>
        <button @click="triggerBackup" class="px-4 py-2 bg-indigo-600 hover:bg-indigo-500 text-white rounded-xl text-xs font-semibold shadow">
          立即触发全量备份
        </button>
      </div>

      <div class="rounded-2xl bg-slate-900 border border-slate-800 overflow-hidden text-xs">
        <table class="w-full text-left text-slate-300">
          <thead class="bg-slate-800/60 text-slate-400 uppercase border-b border-slate-800">
            <tr>
              <th class="px-6 py-4">备份文件名</th>
              <th class="px-6 py-4">大小</th>
              <th class="px-6 py-4">存储路径</th>
              <th class="px-6 py-4">备份时间</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-800/60 font-mono">
            <tr v-for="b in backups" :key="b.id">
              <td class="px-6 py-4 font-bold text-white">{{ b.filename }}</td>
              <td class="px-6 py-4 text-indigo-400">{{ (b.file_size/1024).toFixed(1) }} KB</td>
              <td class="px-6 py-4 text-slate-400">{{ b.path }}</td>
              <td class="px-6 py-4 text-slate-400">{{ b.created_at }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { api } from '../../api/client'

const activeTab = ref<'basic' | 'notify' | 'traffic' | 'entry' | 'recycle' | 'backup'>('basic')
const backups = ref<any[]>([])

const form = ref({
  site_title: '胖小尹的作品集 - IDC 智能云管理控制台',
  icp_number: '湘ICP备2026007851号-1',
  lark_webhook: 'https://open.feishu.cn/open-apis/bot/v2/hook/xxxx',
  lark_app_id: 'cli_a1b2c3d4e5',
  lark_app_secret: 'secret_demo_key',
  smtp_host: 'smtp.qq.com',
  smtp_port: 465,
  smtp_pass: 'authorization_code',
  traffic_reset_day: 1,
  traffic_over_action: 'stop',
  entry_domain: 'http://localhost:1314',
  vnc_ws_entry: 'ws://localhost:1314/ws/vnc',
  recycle_expire_days: 3,
  recycle_keep_days: 7
})

async function loadConfig() {
  try {
    const res: any = await api.getSystemConfig()
    if (res.code === 0 && res.data) {
      //
    }
    const bRes: any = await api.getBackups()
    if (bRes.code === 0) backups.value = bRes.data || []
  } catch (e) {
    //
  }
}

async function saveConfig() {
  try {
    await api.saveSystemConfig(form.value)
    alert('系统配置已保存生效！')
  } catch (e: any) {
    alert(e.message || '保存失败')
  }
}

async function testLark() {
  try {
    const res: any = await api.testLark({ webhook: form.value.lark_webhook })
    alert(res.message || '飞书测试卡片发送成功！')
  } catch (e: any) {
    alert(e.message || '测试失败')
  }
}

async function testEmail() {
  try {
    const res: any = await api.testEmail({ host: form.value.smtp_host, port: form.value.smtp_port })
    alert(res.message || '邮件发送测试成功！')
  } catch (e: any) {
    alert(e.message || '测试失败')
  }
}

async function triggerBackup() {
  try {
    const res: any = await api.triggerBackup()
    alert(res.message || '数据库备份成功！')
    loadConfig()
  } catch (e: any) {
    alert(e.message || '备份失败')
  }
}

onMounted(() => {
  loadConfig()
})
</script>
