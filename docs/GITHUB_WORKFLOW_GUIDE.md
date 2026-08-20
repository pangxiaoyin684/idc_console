# IDC Console - GitHub 分支管理与自动化 Mock 发布规范指南

本项目遵循**生产与作品集演示双轨隔离**策略，通过 GitHub Actions 实现了分支级别的自动化分流控制。

---

## 一、分支架构与定位

| 分支名称 | 适用场景 | 自动化行为 | 数据与运行模式 |
| :--- | :--- | :--- | :--- |
| **`mock`** | **作品集公开演示分支** | **自动触发打包构建、前端内嵌、跨平台二进制输出与 Docker 构建** | **默认内置全套模拟数据 (`APP_MODE=mock`)，严禁上传真实密钥** |
| **`main` / `production`** | **真实生产交付分支** | **不触发 Mock 自动打包**，仅做基础语法与单元测试检查 | **纯净商业代码，不含任何 Mock 假数据，依赖生产环境变量动态注入** |
| **`dev` / `feature/*`** | **日常功能迭代分支** | 仅做常规 CI Lint | 开发者本地灵活配置 |

---

## 二、Mock 分支的自动化流水线流程

当向 `mock` 分支执行 `git push` 或提交 PR 时，[GitHub Actions 流水线](.github/workflows/mock-build.yml) 会自动执行以下 6 大关键步骤：

```mermaid
graph TD
    A[Push / PR 到 mock 分支] --> B[1. 环境准备: Node.js 20 + Go 1.23]
    B --> C[2. 自动编译前端: Vue3 + Vite 产物构建]
    C --> D[3. 静态同步: 产物拷贝至 Go embed 目录]
    D --> E[4. 合规性校验: 运行 scripts/verify_mock_build.go]
    E -->|校验失败: 阻断发布| F[❌ 报错并通知: 如缺少资源/泄漏.env]
    E -->|校验成功| G[5. 编译跨平台二进制: Linux-amd64 / Windows-amd64]
    G --> H[6. 构建 Mock 演示 Docker 镜像并上传 Artifacts 附件]
```

### 校验脚本的主要检查项 (`scripts/verify_mock_build.go`)：
1. **静态资源完整性**：必须包含 `index.html` 以及全量 JS/CSS 编译产物，确保不是空壳发布包；
2. **版权与作者标识**：验证 `胖小尹的作品集 © 2026 All Rights Reserved.` 及 `湘ICP备2026007851号-1` 是否正确写入；
3. **真实生产敏感数据隔离**：扫描代码目录，若存在未忽略的 `.env`、`id_rsa` 或生产数据库备份，流水线立即阻断；
4. **Mock 字段注入**：确保编译目标默认携带 `APP_MODE=mock`，开箱即用。

---

## 三、常用 Git 操作指南

### 1. 提交到 Mock 分支（触发自动打包与发布）
```bash
# 切换到 mock 分支
git checkout -b mock

# 添加修改并提交
git add .
git commit -m "feat: 更新作品集演示数据与最新 UI"

# 推送到 GitHub mock 分支
git push origin mock
```

### 2. 提交到 Main 生产分支（保持纯净，不触发 Mock 打包）
```bash
# 切换到 main 分支
git checkout main

# 合并或提交
git add .
git commit -m "feat: 商业版本生产代码提交"
git push origin main
```
