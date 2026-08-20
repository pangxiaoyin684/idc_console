<template>
  <aside class="w-64 border-r border-slate-800 bg-slate-900/60 flex flex-col justify-between p-3.5 shrink-0 overflow-y-auto">
    <div class="space-y-4">
      <!-- 1. 算力与实例 -->
      <div>
        <div class="px-3 py-1.5 text-[11px] font-semibold text-slate-400 uppercase tracking-wider">算力与实例</div>
        <div class="space-y-1 mt-1">
          <router-link to="/dashboard" class="flex items-center gap-3 px-3 py-2 rounded-lg text-sm font-medium transition-all"
                       :class="$route.path === '/dashboard' ? 'bg-indigo-600 text-white shadow-md shadow-indigo-600/30' : 'text-slate-300 hover:text-white hover:bg-slate-800/60'">
            <LayoutDashboard class="w-4 h-4 text-indigo-400" />
            <span>总览看板</span>
          </router-link>

          <router-link to="/instances" class="flex items-center gap-3 px-3 py-2 rounded-lg text-sm font-medium transition-all"
                       :class="$route.path === '/instances' ? 'bg-indigo-600 text-white shadow-md shadow-indigo-600/30' : 'text-slate-300 hover:text-white hover:bg-slate-800/60'">
            <Cpu class="w-4 h-4 text-sky-400" />
            <span>实例管理</span>
          </router-link>

          <router-link to="/instances/create" class="flex items-center gap-3 px-3 py-2 rounded-lg text-sm font-medium transition-all"
                       :class="$route.path === '/instances/create' ? 'bg-indigo-600 text-white shadow-md shadow-indigo-600/30' : 'text-slate-300 hover:text-white hover:bg-slate-800/60'">
            <PlusCircle class="w-4 h-4 text-emerald-400" />
            <span>开通实例</span>
          </router-link>

          <router-link to="/packages" class="flex items-center gap-3 px-3 py-2 rounded-lg text-sm font-medium transition-all"
                       :class="$route.path === '/packages' ? 'bg-indigo-600 text-white shadow-md shadow-indigo-600/30' : 'text-slate-300 hover:text-white hover:bg-slate-800/60'">
            <Box class="w-4 h-4 text-amber-400" />
            <span>规格套餐</span>
          </router-link>

          <router-link to="/recycle" class="flex items-center gap-3 px-3 py-2 rounded-lg text-sm font-medium transition-all"
                       :class="$route.path === '/recycle' ? 'bg-indigo-600 text-white shadow-md shadow-indigo-600/30' : 'text-slate-300 hover:text-white hover:bg-slate-800/60'">
            <Trash2 class="w-4 h-4 text-rose-400" />
            <span>实例回收站</span>
          </router-link>
        </div>
      </div>

      <!-- 2. 基础设施 -->
      <div>
        <div class="px-3 py-1.5 text-[11px] font-semibold text-slate-400 uppercase tracking-wider">基础设施</div>
        <div class="space-y-1 mt-1">
          <router-link to="/nodes" class="flex items-center gap-3 px-3 py-2 rounded-lg text-sm font-medium transition-all"
                       :class="$route.path === '/nodes' ? 'bg-indigo-600 text-white shadow-md shadow-indigo-600/30' : 'text-slate-300 hover:text-white hover:bg-slate-800/60'">
            <Server class="w-4 h-4 text-purple-400" />
            <span>宿主机节点</span>
          </router-link>

          <router-link to="/areas" class="flex items-center gap-3 px-3 py-2 rounded-lg text-sm font-medium transition-all"
                       :class="$route.path === '/areas' ? 'bg-indigo-600 text-white shadow-md shadow-indigo-600/30' : 'text-slate-300 hover:text-white hover:bg-slate-800/60'">
            <MapPin class="w-4 h-4 text-pink-400" />
            <span>机房区域</span>
          </router-link>

          <router-link to="/node-groups" class="flex items-center gap-3 px-3 py-2 rounded-lg text-sm font-medium transition-all"
                       :class="$route.path === '/node-groups' ? 'bg-indigo-600 text-white shadow-md shadow-indigo-600/30' : 'text-slate-300 hover:text-white hover:bg-slate-800/60'">
            <Layers class="w-4 h-4 text-cyan-400" />
            <span>节点分组</span>
          </router-link>
        </div>
      </div>

      <!-- 3. 网络与安全 -->
      <div>
        <div class="px-3 py-1.5 text-[11px] font-semibold text-slate-400 uppercase tracking-wider">网络与安全</div>
        <div class="space-y-1 mt-1">
          <router-link to="/ipam" class="flex items-center gap-3 px-3 py-2 rounded-lg text-sm font-medium transition-all"
                       :class="$route.path === '/ipam' ? 'bg-indigo-600 text-white shadow-md shadow-indigo-600/30' : 'text-slate-300 hover:text-white hover:bg-slate-800/60'">
            <Network class="w-4 h-4 text-teal-400" />
            <span>IPAM 地址池</span>
          </router-link>

          <router-link to="/iso" class="flex items-center gap-3 px-3 py-2 rounded-lg text-sm font-medium transition-all"
                       :class="$route.path === '/iso' ? 'bg-indigo-600 text-white shadow-md shadow-indigo-600/30' : 'text-slate-300 hover:text-white hover:bg-slate-800/60'">
            <Disc class="w-4 h-4 text-orange-400" />
            <span>系统镜像库</span>
          </router-link>

          <router-link to="/security" class="flex items-center gap-3 px-3 py-2 rounded-lg text-sm font-medium transition-all"
                       :class="$route.path === '/security' ? 'bg-indigo-600 text-white shadow-md shadow-indigo-600/30' : 'text-slate-300 hover:text-white hover:bg-slate-800/60'">
            <ShieldAlert class="w-4 h-4 text-emerald-400" />
            <span>安全组防火墙</span>
          </router-link>
        </div>
      </div>

      <!-- 4. 运维与系统 -->
      <div>
        <div class="px-3 py-1.5 text-[11px] font-semibold text-slate-400 uppercase tracking-wider">运维与系统</div>
        <div class="space-y-1 mt-1">
          <router-link to="/logs" class="flex items-center gap-3 px-3 py-2 rounded-lg text-sm font-medium transition-all"
                       :class="$route.path === '/logs' ? 'bg-indigo-600 text-white shadow-md shadow-indigo-600/30' : 'text-slate-300 hover:text-white hover:bg-slate-800/60'">
            <ScrollText class="w-4 h-4 text-amber-400" />
            <span>操作与任务日志</span>
          </router-link>

          <router-link to="/users" class="flex items-center gap-3 px-3 py-2 rounded-lg text-sm font-medium transition-all"
                       :class="$route.path === '/users' ? 'bg-indigo-600 text-white shadow-md shadow-indigo-600/30' : 'text-slate-300 hover:text-white hover:bg-slate-800/60'">
            <Users class="w-4 h-4 text-blue-400" />
            <span>用户与权限</span>
          </router-link>

          <router-link to="/system" class="flex items-center gap-3 px-3 py-2 rounded-lg text-sm font-medium transition-all"
                       :class="$route.path === '/system' ? 'bg-indigo-600 text-white shadow-md shadow-indigo-600/30' : 'text-slate-300 hover:text-white hover:bg-slate-800/60'">
            <Settings class="w-4 h-4 text-slate-400" />
            <span>生态与系统设置</span>
          </router-link>
        </div>
      </div>
    </div>

    <!-- 底部资源状态快捷小卡片 -->
    <div class="mt-4 p-3 rounded-xl bg-slate-800/60 border border-slate-700/50 space-y-2">
      <div class="flex items-center justify-between text-xs text-slate-400">
        <span>内存利用率</span>
        <span class="text-indigo-400 font-mono font-medium">51.2%</span>
      </div>
      <div class="w-full h-1.5 bg-slate-700 rounded-full overflow-hidden">
        <div class="h-full bg-gradient-to-r from-indigo-500 to-violet-500 rounded-full" style="width: 51.2%"></div>
      </div>
    </div>
  </aside>
</template>

<script setup lang="ts">
import { 
  LayoutDashboard, Cpu, PlusCircle, Box, Trash2,
  Server, MapPin, Layers,
  Network, Disc, ShieldAlert,
  ScrollText, Users, Settings 
} from 'lucide-vue-next'
</script>
