<template>
  <div v-if="$route.name === 'Login'">
    <router-view />
  </div>

  <div v-else class="min-h-screen flex flex-col bg-slate-950 text-slate-100 selection:bg-indigo-500 selection:text-white">
    <Header />
    
    <div class="flex-1 flex overflow-hidden">
      <Sidebar />
      <main class="flex-1 overflow-y-auto flex flex-col justify-between p-6 lg:p-8 bg-slate-950/40">
        <router-view />

        <!-- 全局底部版权与备案号 -->
        <footer class="mt-12 pt-6 border-t border-slate-800/80 flex flex-col sm:flex-row items-center justify-between text-xs text-slate-500 font-sans gap-2">
          <div>胖小尹的作品集 © 2026 All Rights Reserved.</div>
          <div>
            <a href="https://beian.miit.gov.cn/" target="_blank" rel="noopener noreferrer" class="hover:text-indigo-400 hover:underline transition-colors font-mono">
              湘ICP备2026007851号-1
            </a>
          </div>
        </footer>
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import Header from './components/Header.vue'
import Sidebar from './components/Sidebar.vue'
</script>
