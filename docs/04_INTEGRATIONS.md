# 04 - 第三方生态对接设计 (飞书 Lark + QQ 邮箱 + 智简魔方)

## 一、 飞书（Lark）官方 SDK 深度对接

在 IDC Console 中，飞书不仅仅是一个简单的 Webhook 链接，而是通过飞书官方开放平台 SDK（`github.com/larksuite/oapi-sdk-go/v3`）实现的**全场景企业级协同中心**。

```mermaid
sequenceDiagram
    autonumber
    participant IDC as IDC Console 业务引擎
    participant LarkDriver as 飞书驱动 (lark_real.go)
    participant LarkOpenAPI as 飞书开放平台 (OpenAPI)
    participant LarkUser as 运维工程师 / 飞书群

    rect rgb(240, 248, 255)
    Note over IDC,LarkUser: 场景一：故障告警交互式卡片推送
    IDC->>LarkDriver: 触发高危事件 (如: 宿主机离线 / 流量超标)
    LarkDriver->>LarkOpenAPI: 发送飞书交互式消息卡片 (JSON Schema)
    LarkOpenAPI->>LarkUser: 群内即时弹出卡片 (含红黄状态、服务器指标、快捷处理按钮)
    LarkUser->>LarkOpenAPI: 点击卡片中的【一键重启】或【进入控制台】
    LarkOpenAPI->>IDC: Webhook 校验与动作回调处理
    end

    rect rgb(255, 250, 240)
    Note over IDC,LarkUser: 场景二：飞书扫码 SSO 统一认证
    LarkUser->>IDC: 前端选择【飞书快捷登录】
    IDC->>LarkOpenAPI: 重定向至飞书 OAuth 授权页
    LarkUser->>LarkOpenAPI: 手机飞书扫码授权
    LarkOpenAPI->>IDC: 携带授权 Code 回调
    IDC->>LarkOpenAPI: 换取 AccessToken 与 UserID
    IDC->>LarkUser: 颁发系统 JWT Token 并自动登录成功
    end
```

### 1. 飞书卡片消息规范示例 (JSON Schema)
```json
{
  "config": { "wide_screen_mode": true },
  "header": {
    "title": { "tag": "plain_text", "content": "🚨 [严重告警] 宿主机节点网络失联" },
    "template": "red"
  },
  "elements": [
    {
      "tag": "div",
      "fields": [
        { "is_short": true, "text": { "tag": "lark_md", "content": "**节点名称:**\n`hk-pve-cluster-02`" } },
        { "is_short": true, "text": { "tag": "lark_md", "content": "**影响实例数:**\n42 台运行中虚拟机" } }
      ]
    },
    {
      "tag": "div",
      "text": { "tag": "lark_md", "content": "**告警时间:** 2026-08-20 10:15:32\n**排查建议:** 请检查底层机房交换机 BGP 端口或 IPMI 远程带外管理口。" }
    },
    {
      "tag": "action",
      "actions": [
        {
          "tag": "button",
          "text": { "tag": "plain_text", "content": "查看集群拓扑" },
          "type": "primary",
          "url": "https://console.idc.local/#/node/detail/hk-02"
        }
      ]
    }
  ]
}
```

---

## 二、 QQ 邮箱（SMTP SSL/TLS）发信中心设计

### 1. 核心技术参数
- **SMTP 服务器**：`smtp.qq.com`
- **通信加密方式**：SSL / TLS 强制加密
- **服务端口**：`465`
- **鉴权方式**：QQ 邮箱专用 SMTP 授权码（非 QQ 登录密码，提高安全性）

### 2. 异步邮件调度架构
为了防止发信时的网络延迟阻塞 HTTP 请求，发信动作采用 **Go 内置缓冲 Channel 协程池 / Redis 任务队列**：

```go
type EmailTask struct {
    To          string
    Subject     string
    TemplateName string
    Variables   map[string]interface{}
}

// 邮件发送服务内部维护 5 个并发 Worker，毫秒级响应上层业务
```

### 3. 业务邮件模板体系
1. **用户注册与重置密码验证码邮件**（带有防盗刷过期倒计时）；
2. **实例开通交付通知单**（包含分配的公网 IPv4/IPv6、SSH 默认端口、初始 root 随机密码、操作指南）；
3. **流量超额预警与到期账单邮件**。

---

## 三、 智简魔方（DCIM / 财务系统）标准对接设计

老项目中的 `MfApi.php` 与 `MfAddvm.php` 实现了对智简魔方财务系统的回调适配。新系统将此模块重构为标准的 **OpenAPI 模块（`internal/controller/openapi/magicbox.go`）**。

### 1. 鉴权与安全机制
- 上游请求携带 Header：`X-IDC-Token` 与 `X-IDC-Signature`；
- 签名算法：`HMAC-SHA256(timestamp + nonce + body, api_secret)`，防止重放攻击。

### 2. 标准对接接口矩阵

| 接口路由 (RESTful) | 请求方式 | 对应魔方动作 | 核心操作 |
| :--- | :--- | :--- | :--- |
| `/openapi/v1/magicbox/create` | POST | 订购自动开通 | 校验配额、自动分配可用 IP、调用驱动创建 VM、初始化 Cloud-Init |
| `/openapi/v1/magicbox/suspend` | POST | 欠费/违规停机 | 优雅关机并锁定实例电源控制权限 |
| `/openapi/v1/magicbox/unsuspend`| POST | 续费解封 | 恢复实例状态并开机 |
| `/openapi/v1/magicbox/terminate`| POST | 销毁退订 | 彻底删除 VM、回收并格式化磁盘、将 IP 标记为空闲释放 |
| `/openapi/v1/magicbox/reinstall`| POST | 客户自助重装系统 | 重写系统盘、重设随机密码 |
| `/openapi/v1/magicbox/vnc` | GET | 获取控制台 URL | 申请临时 10 分钟有效的 WebSocket VNC Token 并返回链接 |
| `/openapi/v1/magicbox/traffic` | GET | 流量计费拉取 | 汇总返回实例当月入网/出网总字节数 |
