const fs = require('fs')
const path = require('path')

console.log('==================================================')
console.log('🚀 IDC Console - Mock 分支构建物与安全合规自动检验 (Node.js)')
console.log('==================================================')

let hasError = false

// 1. 检验前端内嵌静态资源完整性
const distPath = path.join(__dirname, '..', 'apps', 'server', 'cmd', 'server', 'dist')
const indexHTML = path.join(distPath, 'index.html')
const assetsDir = path.join(distPath, 'assets')

if (!fs.existsSync(indexHTML)) {
  console.log(`❌ [FAIL] 缺失关键入口页面: ${indexHTML}`)
  hasError = true
} else {
  const content = fs.readFileSync(indexHTML, 'utf-8')
  if (!content.includes('胖小尹的作品集')) {
    console.log('⚠️ [WARN] index.html 标题可能未包含作品集标识')
  } else {
    console.log('✅ [PASS] 前端入口 index.html 完整且包含作品集标识')
  }
}

if (!fs.existsSync(assetsDir) || fs.readdirSync(assetsDir).length === 0) {
  console.log(`❌ [FAIL] 缺失静态资源目录或文件为空: ${assetsDir}`)
  hasError = true
} else {
  const count = fs.readdirSync(assetsDir).length
  console.log(`✅ [PASS] 前端静态资源 assets 校验通过 (发现 ${count} 个 JS/CSS 模块文件)`)
}

// 2. 检验敏感生产凭据是否泄漏
const sensitiveFiles = [
  path.join(__dirname, '..', '.env'),
  path.join(__dirname, '..', '.env.production'),
  path.join(__dirname, '..', 'id_rsa'),
  path.join(__dirname, '..', 'server.key'),
]

for (const sf of sensitiveFiles) {
  if (fs.existsSync(sf)) {
    console.log(`❌ [FAIL] 检测到未被忽略的敏感生产文件: ${path.basename(sf)}，严禁提交到公开仓库！`)
    hasError = true
  }
}

// 3. 校验 Mock 字段与环境配置
const appMode = process.env.APP_MODE || 'mock'
if (appMode !== 'mock') {
  console.log(`❌ [FAIL] 当前构建 APP_MODE=${appMode}，mock 分支必须严格使用 APP_MODE=mock 构建！`)
  hasError = true
} else {
  console.log('✅ [PASS] APP_MODE=mock 模拟数据环境配置正确注入')
}

console.log('--------------------------------------------------')
if (hasError) {
  console.log('🚨 构建校验未通过！请修正上述错误后再重新触发自动化发布。')
  process.exit(1)
}

console.log('🎉 所有校验项全部合格！构建产物符合 Mock 分支发布标准。')
