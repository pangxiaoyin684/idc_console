# 02 - IDC Console 规范化数据库设计与完整 DDL

## 一、 数据库设计准则

1. **命名规范**：
   - 库名：`idc_console`
   - 表名及字段名全小写蛇形命名（`snake_case`），表名前缀统一为 `idc_`；
   - 消除老系统的中文拼音字段（如 `kjzqd` -> `auto_start`, `tyqy` -> `status`, `wip` -> `public_ip`）。
2. **关系模型与高效查询**：
   - 彻底废除 `FIND_IN_SET` 和把多选 ID 存为 JSON 字符串查询的做法；
   - 采用标准中间关系表（如 `idc_vm_security_groups`、`idc_subnet_nodes` 等），关联查询全部走 B-Tree 索引。
3. **主键与索引策略**：
   - 所有表均设置 `id` BIGINT UNSIGNED 自增主键，以及用于对外暴露的 `uuid` VARCHAR(36) 唯一索引（防止自增 ID 遍历枚举攻击）；
   - 为高频筛选字段（`status`、`customer_id`、`node_id`、`created_at`）建立联合索引；
   - 唯一约束字段（如 IP 地址、用户名、虚拟机宿主机内 VMID）建立 `UNIQUE KEY`。
4. **标准审计字段**：
   - `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP
   - `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
   - `deleted_at` DATETIME DEFAULT NULL（支持 GORM 软删除）

---

## 二、 实体关系图 (ER Diagram)

```mermaid
erDiagram
    IDC_REGIONS ||--o{ IDC_NODES : "包含"
    IDC_NODE_GROUPS ||--o{ IDC_NODES : "分组"
    IDC_NODES ||--o{ IDC_VIRTUAL_MACHINES : "托管"
    IDC_CUSTOMERS ||--o{ IDC_VIRTUAL_MACHINES : "拥有"
    IDC_PLANS ||--o{ IDC_VIRTUAL_MACHINES : "基于"
    IDC_OS_TEMPLATES ||--o{ IDC_VIRTUAL_MACHINES : "预装"
    IDC_VIRTUAL_MACHINES ||--o{ IDC_VM_DISKS : "挂载"
    IDC_VIRTUAL_MACHINES ||--o{ IDC_VM_NICS : "配置"
    IDC_SUBNETS ||--o{ IDC_IP_POOLS : "包含"
    IDC_IP_POOLS ||--o| IDC_VM_NICS : "分配给"
    IDC_SECURITY_GROUPS ||--o{ IDC_SECURITY_GROUP_RULES : "包含"
    IDC_VIRTUAL_MACHINES ||--o{ IDC_VM_SECURITY_GROUPS : "绑定"
    IDC_SECURITY_GROUPS ||--o{ IDC_VM_SECURITY_GROUPS : "被绑定"
    IDC_USERS ||--o{ IDC_USER_ROLES : "分配"
    IDC_ROLES ||--o{ IDC_USER_ROLES : "拥有"
```

---

## 三、 完整生产级 MySQL 8.0+ DDL SQL

```sql
-- 创建数据库
CREATE DATABASE IF NOT EXISTS `idc_console` 
  DEFAULT CHARACTER SET utf8mb4 
  DEFAULT COLLATE utf8mb4_unicode_ci;

USE `idc_console`;

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- =========================================================
-- 1. 用户、角色与权限模块 (RBAC)
-- =========================================================

-- 用户表 (包含管理员与系统操作者)
DROP TABLE IF EXISTS `idc_users`;
CREATE TABLE `idc_users` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键ID',
  `uuid` VARCHAR(36) NOT NULL COMMENT '用户唯一UUID',
  `username` VARCHAR(64) NOT NULL COMMENT '登录用户名',
  `password_hash` VARCHAR(255) NOT NULL COMMENT '密码哈希值(Argon2id/Bcrypt)',
  `real_name` VARCHAR(64) DEFAULT '' COMMENT '真实姓名',
  `email` VARCHAR(128) DEFAULT '' COMMENT '电子邮箱(用于通知与重置密码)',
  `phone` VARCHAR(32) DEFAULT '' COMMENT '联系手机号',
  `avatar_url` VARCHAR(255) DEFAULT '' COMMENT '用户头像地址',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '状态: 1-启用, 0-禁用, 2-锁定',
  `last_login_at` DATETIME DEFAULT NULL COMMENT '最后登录时间',
  `last_login_ip` VARCHAR(45) DEFAULT NULL COMMENT '最后登录IP',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` DATETIME DEFAULT NULL COMMENT '软删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_users_uuid` (`uuid`),
  UNIQUE KEY `uk_users_username` (`username`, `deleted_at`),
  KEY `idx_users_email` (`email`),
  KEY `idx_users_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='系统用户管理表';

-- 角色表
DROP TABLE IF EXISTS `idc_roles`;
CREATE TABLE `idc_roles` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '角色ID',
  `code` VARCHAR(64) NOT NULL COMMENT '角色唯一编码(如 admin, ops, readonly)',
  `name` VARCHAR(64) NOT NULL COMMENT '角色显示名称',
  `description` VARCHAR(255) DEFAULT '' COMMENT '角色职责描述',
  `permissions` JSON DEFAULT NULL COMMENT '权限标识集合 JSON 格式',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '状态: 1-启用, 0-禁用',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_roles_code` (`code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='系统角色表';

-- 用户角色关联表
DROP TABLE IF EXISTS `idc_user_roles`;
CREATE TABLE `idc_user_roles` (
  `user_id` BIGINT UNSIGNED NOT NULL COMMENT '用户ID',
  `role_id` BIGINT UNSIGNED NOT NULL COMMENT '角色ID',
  PRIMARY KEY (`user_id`, `role_id`),
  KEY `idx_user_roles_role` (`role_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户与角色关联表';

-- 租户/客户表 (面向 IDC 终端消费客户)
DROP TABLE IF EXISTS `idc_customers`;
CREATE TABLE `idc_customers` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '客户ID',
  `uuid` VARCHAR(36) NOT NULL COMMENT '客户唯一UUID',
  `username` VARCHAR(64) NOT NULL COMMENT '客户账号',
  `password_hash` VARCHAR(255) NOT NULL COMMENT '客户密码哈希',
  `company_name` VARCHAR(128) DEFAULT '' COMMENT '所属公司/组织',
  `email` VARCHAR(128) DEFAULT '' COMMENT '联系邮箱',
  `balance` DECIMAL(12,2) NOT NULL DEFAULT 0.00 COMMENT '账户余额(元)',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '状态: 1-正常, 0-封禁',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` DATETIME DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_customers_uuid` (`uuid`),
  UNIQUE KEY `uk_customers_username` (`username`, `deleted_at`),
  KEY `idx_customers_email` (`email`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='终端客户/租户表';

-- =========================================================
-- 2. 基础设施、机房区域与宿主机节点
-- =========================================================

-- 数据中心/机房区域表
DROP TABLE IF EXISTS `idc_regions`;
CREATE TABLE `idc_regions` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `code` VARCHAR(32) NOT NULL COMMENT '区域代码 (如 hk-01, cn-shanghai, us-west)',
  `name` VARCHAR(64) NOT NULL COMMENT '区域显示名称 (如 香港一区, 上海BGP)',
  `country_code` VARCHAR(8) NOT NULL DEFAULT 'CN' COMMENT '国家代码 (ISO 2位)',
  `city` VARCHAR(64) DEFAULT '' COMMENT '所在城市',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '1-启用, 0-禁用',
  `sort_order` INT NOT NULL DEFAULT 0 COMMENT '排序权重',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_regions_code` (`code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='数据中心机房区域表';

-- 宿主机节点分组表
DROP TABLE IF EXISTS `idc_node_groups`;
CREATE TABLE `idc_node_groups` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `name` VARCHAR(64) NOT NULL COMMENT '分组名称 (如 计算密集型集群, 高防存储池)',
  `description` VARCHAR(255) DEFAULT '',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='宿主机节点分组表';

-- 宿主机节点核心表 (PVE / ESXi)
DROP TABLE IF EXISTS `idc_nodes`;
CREATE TABLE `idc_nodes` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '节点ID',
  `uuid` VARCHAR(36) NOT NULL COMMENT '节点唯一UUID',
  `name` VARCHAR(64) NOT NULL COMMENT '节点显示名 (如 pve-node-01)',
  `type` VARCHAR(16) NOT NULL DEFAULT 'pve' COMMENT '虚拟化底层类型: pve, esxi',
  `region_id` BIGINT UNSIGNED NOT NULL COMMENT '所属机房区域ID',
  `group_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '所属分组ID',
  `endpoint` VARCHAR(255) NOT NULL COMMENT '管理API地址 (https://192.168.1.100:8006)',
  `auth_type` VARCHAR(16) NOT NULL DEFAULT 'token' COMMENT '认证方式: token, password',
  `auth_user` VARCHAR(64) NOT NULL COMMENT '用户名或TokenID (如 root@pam!console)',
  `auth_secret` VARCHAR(512) NOT NULL COMMENT '加密存储的TokenSecret或密码 (AES-256-GCM)',
  `public_ip` VARCHAR(45) DEFAULT NULL COMMENT '宿主机外网主IP',
  `ssh_host` VARCHAR(128) DEFAULT NULL COMMENT 'SSH连接地址',
  `ssh_port` INT NOT NULL DEFAULT 22 COMMENT 'SSH端口',
  `ssh_user` VARCHAR(64) DEFAULT 'root' COMMENT 'SSH用户名',
  `ssh_auth_type` VARCHAR(16) DEFAULT 'password' COMMENT 'SSH认证方式: password, key',
  `ssh_secret` TEXT DEFAULT NULL COMMENT '加密的SSH密码或私钥',
  `proxy_enabled` TINYINT NOT NULL DEFAULT 0 COMMENT '是否启用Socks5/HTTP代理访问宿主机',
  `proxy_url` VARCHAR(255) DEFAULT '' COMMENT '代理连接串 (socks5://user:pass@host:port)',
  `max_vms` INT NOT NULL DEFAULT 100 COMMENT '建议最大承载虚拟机数',
  `total_cores` INT NOT NULL DEFAULT 0 COMMENT '总CPU逻辑核数',
  `total_memory_bytes` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '总物理内存(字节)',
  `total_disk_bytes` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '总本地存储(字节)',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '状态: 1-在线 0-离线 2-同步异常 3-维护中',
  `last_ping_at` DATETIME DEFAULT NULL COMMENT '最后健康心跳时间',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` DATETIME DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_nodes_uuid` (`uuid`),
  KEY `idx_nodes_region_type` (`region_id`, `type`),
  KEY `idx_nodes_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='宿主机虚拟化节点表';

-- =========================================================
-- 3. 网络与 IP 地址管理 (IPAM)
-- =========================================================

-- 子网/网段表
DROP TABLE IF EXISTS `idc_subnets`;
CREATE TABLE `idc_subnets` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `name` VARCHAR(64) NOT NULL COMMENT '网段别名 (如 香港电信优质IP段)',
  `cidr` VARCHAR(45) NOT NULL COMMENT 'CIDR表达 (如 103.21.10.0/24 或 2400:cb00::/64)',
  `ip_type` VARCHAR(8) NOT NULL DEFAULT 'ipv4' COMMENT '类型: ipv4, ipv6',
  `gateway` VARCHAR(45) NOT NULL COMMENT '网关地址',
  `netmask` VARCHAR(45) NOT NULL COMMENT '子网掩码 (如 255.255.255.0 或 /64)',
  `dns_primary` VARCHAR(45) NOT NULL DEFAULT '8.8.8.8' COMMENT '首选DNS',
  `dns_secondary` VARCHAR(45) DEFAULT '1.1.1.1' COMMENT '备用DNS',
  `vlan_id` INT DEFAULT NULL COMMENT 'VLAN Tag (可选)',
  `region_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '关联机房区域ID',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_subnets_cidr` (`cidr`),
  KEY `idx_subnets_region` (`region_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='网络子网规划表';

-- 子网与宿主机绑定关系表 (多对多标准关联)
DROP TABLE IF EXISTS `idc_subnet_nodes`;
CREATE TABLE `idc_subnet_nodes` (
  `subnet_id` BIGINT UNSIGNED NOT NULL,
  `node_id` BIGINT UNSIGNED NOT NULL,
  PRIMARY KEY (`subnet_id`, `node_id`),
  KEY `idx_subnet_nodes_node` (`node_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='子网与宿主机节点绑定表';

-- IP 地址池明细表
DROP TABLE IF EXISTS `idc_ip_pools`;
CREATE TABLE `idc_ip_pools` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `subnet_id` BIGINT UNSIGNED NOT NULL COMMENT '所属子网ID',
  `ip_address` VARCHAR(45) NOT NULL COMMENT '标准IP地址字符',
  `ip_type` VARCHAR(8) NOT NULL DEFAULT 'ipv4' COMMENT 'ipv4 或 ipv6',
  `mac_address` VARCHAR(17) DEFAULT NULL COMMENT '绑定的物理MAC (如 52:54:00:12:34:56)',
  `status` TINYINT NOT NULL DEFAULT 0 COMMENT '状态: 0-空闲, 1-已分配使用, 2-保留不可用, 3-锁定中',
  `assigned_vm_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '分配给的虚拟机实例ID',
  `assigned_at` DATETIME DEFAULT NULL COMMENT '分配时间',
  `notes` VARCHAR(255) DEFAULT '' COMMENT '备注说明',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_ip_address` (`ip_address`),
  KEY `idx_ip_subnet_status` (`subnet_id`, `status`),
  KEY `idx_ip_assigned_vm` (`assigned_vm_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='IP地址池管理表';

-- =========================================================
-- 4. 镜像模板、套餐规格与安全组
-- =========================================================

-- 操作系统分类表 (Linux, Windows, BSD 等)
DROP TABLE IF EXISTS `idc_os_groups`;
CREATE TABLE `idc_os_groups` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `name` VARCHAR(64) NOT NULL COMMENT '分类名称 (如 Ubuntu, Debian, CentOS, Windows Server)',
  `icon_svg` VARCHAR(128) NOT NULL COMMENT '对应前端图标文件名',
  `sort_order` INT NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='操作系统分组表';

-- 镜像与模板表
DROP TABLE IF EXISTS `idc_os_templates`;
CREATE TABLE `idc_os_templates` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `uuid` VARCHAR(36) NOT NULL,
  `os_group_id` BIGINT UNSIGNED NOT NULL COMMENT '所属OS分类ID',
  `name` VARCHAR(128) NOT NULL COMMENT '镜像显示名称 (如 Ubuntu 22.04 LTS x86_64)',
  `type` VARCHAR(16) NOT NULL DEFAULT 'cloud_init' COMMENT '镜像类型: cloud_init, template_clone, raw_iso',
  `source_file` VARCHAR(255) NOT NULL COMMENT '宿主机本地存储路径或模板VMID',
  `min_disk_gb` INT NOT NULL DEFAULT 10 COMMENT '最小磁盘要求(GB)',
  `min_memory_mb` INT NOT NULL DEFAULT 512 COMMENT '最小内存要求(MB)',
  `default_user` VARCHAR(32) NOT NULL DEFAULT 'root' COMMENT '默认登录用户名',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '1-启用, 0-下架',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_os_templates_uuid` (`uuid`),
  KEY `idx_os_templates_group` (`os_group_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='操作系统镜像与模板表';

-- 套餐规格方案表
DROP TABLE IF EXISTS `idc_plans`;
CREATE TABLE `idc_plans` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `uuid` VARCHAR(36) NOT NULL,
  `name` VARCHAR(64) NOT NULL COMMENT '套餐名称 (如 2C4G 50M香港BGP)',
  `cores` INT NOT NULL DEFAULT 1 COMMENT 'CPU核数',
  `memory_mb` INT NOT NULL DEFAULT 1024 COMMENT '内存(MB)',
  `disk_gb` INT NOT NULL DEFAULT 20 COMMENT '系统盘大小(GB)',
  `bandwidth_mbps` INT NOT NULL DEFAULT 10 COMMENT '峰值带宽(Mbps)',
  `traffic_limit_gb` BIGINT NOT NULL DEFAULT 0 COMMENT '月度流量配额(GB, 0表示不限)',
  `price_monthly` DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '月付标准单价',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '1-在售, 0-停售',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_plans_uuid` (`uuid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='套餐规格方案表';

-- 安全组表
DROP TABLE IF EXISTS `idc_security_groups`;
CREATE TABLE `idc_security_groups` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `uuid` VARCHAR(36) NOT NULL,
  `customer_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '归属客户ID (NULL表示系统全局默认安全组)',
  `name` VARCHAR(64) NOT NULL COMMENT '安全组名称 (如 默认Web服务放行组)',
  `description` VARCHAR(255) DEFAULT '',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_security_groups_uuid` (`uuid`),
  KEY `idx_security_groups_customer` (`customer_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='安全组管理表';

-- 安全组规则明细表
DROP TABLE IF EXISTS `idc_security_group_rules`;
CREATE TABLE `idc_security_group_rules` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `group_id` BIGINT UNSIGNED NOT NULL COMMENT '所属安全组ID',
  `direction` VARCHAR(8) NOT NULL DEFAULT 'inbound' COMMENT '方向: inbound(入站), outbound(出站)',
  `action` VARCHAR(8) NOT NULL DEFAULT 'accept' COMMENT '动作: accept(放行), drop(丢弃)',
  `protocol` VARCHAR(8) NOT NULL DEFAULT 'tcp' COMMENT '协议: tcp, udp, icmp, all',
  `port_range` VARCHAR(32) NOT NULL DEFAULT '1-65535' COMMENT '端口范围 (如 80, 443, 22, 1000-2000)',
  `cidr_ip` VARCHAR(45) NOT NULL DEFAULT '0.0.0.0/0' COMMENT '授权源IP或CIDR',
  `priority` INT NOT NULL DEFAULT 100 COMMENT '规则优先级(数值越小优先级越高)',
  `description` VARCHAR(255) DEFAULT '',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_group_rules_group` (`group_id`, `direction`, `priority`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='安全组规则明细表';

-- =========================================================
-- 5. 虚拟机实例核心业务表
-- =========================================================

-- 虚拟机实例主体表
DROP TABLE IF EXISTS `idc_virtual_machines`;
CREATE TABLE `idc_virtual_machines` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '全局实例主键ID',
  `uuid` VARCHAR(36) NOT NULL COMMENT '实例对外唯一UUID',
  `node_id` BIGINT UNSIGNED NOT NULL COMMENT '所属宿主机节点ID',
  `vmid` INT NOT NULL COMMENT '宿主机底层分配的VMID (如 100, 101)',
  `hostname` VARCHAR(128) NOT NULL COMMENT '主机名',
  `customer_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '所属客户/租户ID',
  `plan_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '绑定的套餐规格ID',
  `os_template_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '采用的OS模板ID',
  `cores` INT NOT NULL DEFAULT 1 COMMENT 'CPU核数',
  `sockets` INT NOT NULL DEFAULT 1 COMMENT 'CPU插槽数',
  `cpu_type` VARCHAR(32) NOT NULL DEFAULT 'host' COMMENT 'CPU模拟类型 (host, kvm64, qemu64)',
  `memory_mb` INT NOT NULL DEFAULT 1024 COMMENT '内存大小(MB)',
  `status` VARCHAR(32) NOT NULL DEFAULT 'stopped' 
    COMMENT '状态: creating(创建中), running(运行), stopped(已关机), paused(已挂起), rebuilding(重装中), migrating(迁移中), error(异常), recycling(回收站)',
  `auto_start` TINYINT NOT NULL DEFAULT 1 COMMENT '宿主机物理开机时是否自启动: 1-是 0-否',
  `primary_ipv4` VARCHAR(45) DEFAULT NULL COMMENT '主IPv4地址 (冗余索引提高查询速度)',
  `primary_ipv6` VARCHAR(45) DEFAULT NULL COMMENT '主IPv6地址',
  `root_password_encrypted` VARCHAR(512) DEFAULT NULL COMMENT '初始/重置后的登录密码 (AES加密存储)',
  `traffic_used_bytes` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '当月已消耗总流量(字节)',
  `traffic_limit_bytes` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '月度流量上限(字节, 0为不限)',
  `traffic_reset_day` TINYINT NOT NULL DEFAULT 1 COMMENT '每月流量清零日 (1-28)',
  `expired_at` DATETIME DEFAULT NULL COMMENT '服务到期时间',
  `notes` TEXT DEFAULT NULL COMMENT '管理员备注说明',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` DATETIME DEFAULT NULL COMMENT '软删除时间 (进入回收站)',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_vms_uuid` (`uuid`),
  UNIQUE KEY `uk_node_vmid` (`node_id`, `vmid`, `deleted_at`),
  KEY `idx_vms_node_status` (`node_id`, `status`),
  KEY `idx_vms_customer` (`customer_id`),
  KEY `idx_vms_primary_ip` (`primary_ipv4`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='虚拟机实例核心表';

-- 虚拟机挂载磁盘表
DROP TABLE IF EXISTS `idc_vm_disks`;
CREATE TABLE `idc_vm_disks` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `vm_id` BIGINT UNSIGNED NOT NULL COMMENT '虚拟机实例ID',
  `disk_index` INT NOT NULL DEFAULT 0 COMMENT '磁盘序号 (0表示系统盘, >=1表示数据盘)',
  `bus_type` VARCHAR(16) NOT NULL DEFAULT 'scsi' COMMENT '总线类型: scsi, virtio, sata, ide',
  `storage_pool` VARCHAR(64) NOT NULL DEFAULT 'local-lvm' COMMENT '宿主机存储池名称',
  `size_gb` INT NOT NULL DEFAULT 20 COMMENT '容量大小(GB)',
  `is_boot` TINYINT NOT NULL DEFAULT 1 COMMENT '是否为主启动盘',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_vm_disks_vm` (`vm_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='虚拟机挂载磁盘表';

-- 虚拟机网卡与网络配置表
DROP TABLE IF EXISTS `idc_vm_nics`;
CREATE TABLE `idc_vm_nics` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `vm_id` BIGINT UNSIGNED NOT NULL COMMENT '虚拟机实例ID',
  `nic_index` INT NOT NULL DEFAULT 0 COMMENT '网卡序号 (net0, net1)',
  `model` VARCHAR(16) NOT NULL DEFAULT 'virtio' COMMENT '网卡硬件模拟模型: virtio, e1000, rtl8139',
  `bridge` VARCHAR(32) NOT NULL DEFAULT 'vmbr0' COMMENT '桥接网卡名称 (vmbr0, vmbr1)',
  `mac_address` VARCHAR(17) NOT NULL COMMENT 'MAC地址',
  `ip_pool_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '关联分配的IP池记录ID',
  `rate_limit_mbps` INT NOT NULL DEFAULT 0 COMMENT '端口限速(Mbps, 0为不限)',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_nics_mac` (`mac_address`),
  KEY `idx_vm_nics_vm` (`vm_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='虚拟机网卡配置表';

-- 虚拟机与安全组多对多关联表
DROP TABLE IF EXISTS `idc_vm_security_groups`;
CREATE TABLE `idc_vm_security_groups` (
  `vm_id` BIGINT UNSIGNED NOT NULL,
  `group_id` BIGINT UNSIGNED NOT NULL,
  PRIMARY KEY (`vm_id`, `group_id`),
  KEY `idx_vm_sec_group` (`group_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='虚拟机与安全组绑定表';

-- =========================================================
-- 6. 异步任务、审计日志、系统配置与备份记录
-- =========================================================

-- 异步任务进度表 (虚拟机开通/快照/重装/跨宿主机迁移)
DROP TABLE IF EXISTS `idc_async_tasks`;
CREATE TABLE `idc_async_tasks` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `uuid` VARCHAR(36) NOT NULL,
  `task_type` VARCHAR(32) NOT NULL COMMENT '任务类型: create_vm, rebuild_os, migrate_vm, snapshot, reset_pwd',
  `target_vm_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '目标VM实例ID',
  `target_node_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '目标节点ID',
  `status` VARCHAR(16) NOT NULL DEFAULT 'pending' COMMENT '状态: pending(等待), running(进行中), success(成功), failed(失败)',
  `progress_percent` INT NOT NULL DEFAULT 0 COMMENT '执行百分比 (0-100)',
  `payload` JSON DEFAULT NULL COMMENT '任务执行入参参数快照',
  `error_message` TEXT DEFAULT NULL COMMENT '执行失败原因详情',
  `started_at` DATETIME DEFAULT NULL,
  `finished_at` DATETIME DEFAULT NULL,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tasks_uuid` (`uuid`),
  KEY `idx_tasks_status` (`status`),
  KEY `idx_tasks_target_vm` (`target_vm_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='异步任务流跟踪表';

-- 系统操作与审计日志表
DROP TABLE IF EXISTS `idc_audit_logs`;
CREATE TABLE `idc_audit_logs` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `operator_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '操作人用户ID (系统触发时为NULL)',
  `operator_name` VARCHAR(64) DEFAULT 'System' COMMENT '操作人名称',
  `action` VARCHAR(64) NOT NULL COMMENT '动作代码 (如 vm.power_on, node.update, auth.login)',
  `resource_type` VARCHAR(32) NOT NULL COMMENT '操作对象类型 (vm, node, user, config)',
  `resource_id` VARCHAR(64) DEFAULT '' COMMENT '操作对象主键或标识',
  `client_ip` VARCHAR(45) NOT NULL DEFAULT '' COMMENT '来源IP',
  `user_agent` VARCHAR(255) DEFAULT '',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '1-成功 0-失败',
  `details` JSON DEFAULT NULL COMMENT '变更明细或参数对比',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_audit_operator` (`operator_id`),
  KEY `idx_audit_action` (`action`),
  KEY `idx_audit_created` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='系统操作审计日志表';

-- 系统全局配置表 (飞书配置 / QQ邮箱 / 智简魔方 / 运行模式)
DROP TABLE IF EXISTS `idc_system_configs`;
CREATE TABLE `idc_system_configs` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `config_key` VARCHAR(64) NOT NULL COMMENT '配置键名',
  `config_value` TEXT NOT NULL COMMENT '配置值 (对于密钥采用加密文本)',
  `category` VARCHAR(32) NOT NULL DEFAULT 'general' COMMENT '分类: general, lark, email, magicbox, backup, security',
  `is_secret` TINYINT NOT NULL DEFAULT 0 COMMENT '是否属于敏感机密数据 (前端脱敏展示): 1-是 0-否',
  `description` VARCHAR(255) DEFAULT '',
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_configs_key` (`config_key`),
  KEY `idx_configs_category` (`category`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='系统全局配置字典表';

-- 数据库备份记录表 (本地/七牛云/S3)
DROP TABLE IF EXISTS `idc_database_backups`;
CREATE TABLE `idc_database_backups` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `file_name` VARCHAR(128) NOT NULL COMMENT '备份文件全名',
  `file_size_bytes` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '文件大小(字节)',
  `storage_driver` VARCHAR(16) NOT NULL DEFAULT 'local' COMMENT '存储介质: local, qiniu, s3',
  `storage_path` VARCHAR(255) NOT NULL COMMENT '存储路径或对象Key',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '1-成功 0-失败',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='数据库备份记录表';

SET FOREIGN_KEY_CHECKS = 1;

-- =========================================================
-- 7. 基础初始化种子数据 (Seed Data)
-- =========================================================

-- 初始化超级管理员 (默认账号: admin / 初始密码: Admin@123456)
INSERT INTO `idc_users` (`id`, `uuid`, `username`, `password_hash`, `real_name`, `email`, `status`) VALUES
(1, '00000000-0000-0000-0000-000000000001', 'admin', '$2a$10$wT5H8lU7/qYq0h0kZg8J6.Z8aA2K1M7eXp4T6G8L2N9mO0P1Q2R3S', '超级管理员', 'admin@idc-console.local', 1);

-- 初始化系统角色
INSERT INTO `idc_roles` (`id`, `code`, `name`, `description`, `permissions`) VALUES
(1, 'super_admin', '超级管理员', '拥有系统全部管理权限', '["*"]'),
(2, 'operator', '机房运维员', '负责宿主机与实例巡检与故障处理', '["node:*", "vm:*", "ipam:*"]'),
(3, 'finance', '财务审计员', '负责套餐定价与客户账单流水查看', '["plan:*", "customer:read"]');

-- 关联管理员角色
INSERT INTO `idc_user_roles` (`user_id`, `role_id`) VALUES (1, 1);

-- 初始化系统全局基础配置
INSERT INTO `idc_system_configs` (`config_key`, `config_value`, `category`, `is_secret`, `description`) VALUES
('app_mode', 'mock', 'general', 0, '系统运行驱动模式: mock(演示模拟), real(真实生产)'),
('app_title', 'IDC Console 云计算管理平台', 'general', 0, '控制台展示标题'),
('lark_enabled', '0', 'lark', 0, '是否开启飞书通知与SSO'),
('lark_app_id', '', 'lark', 0, '飞书自建应用 AppID'),
('lark_app_secret', '', 'lark', 1, '飞书自建应用 AppSecret'),
('lark_webhook_url', '', 'lark', 0, '飞书群告警机器人 Webhook 地址'),
('email_enabled', '0', 'email', 0, '是否开启邮件通知'),
('email_smtp_host', 'smtp.qq.com', 'email', 0, 'QQ邮箱 SMTP 主机'),
('email_smtp_port', '465', 'email', 0, 'QQ邮箱 SSL 端口'),
('email_smtp_user', '', 'email', 0, '发信邮箱地址 (如 xxx@qq.com)'),
('email_smtp_pass', '', 'email', 1, 'QQ邮箱 SMTP 独立授权码'),
('email_from_name', 'IDC Console 通知中心', 'email', 0, '发件人显示别名');

-- 初始化操作系统分组
INSERT INTO `idc_os_groups` (`id`, `name`, `icon_svg`, `sort_order`) VALUES
(1, 'Ubuntu', 'Ubuntu.svg', 1),
(2, 'Debian', 'Debian.svg', 2),
(3, 'CentOS', 'CentOS.svg', 3),
(4, 'Rocky Linux', 'Rocky.svg', 4),
(5, 'AlmaLinux', 'AlmaLinux.svg', 5),
(6, 'Windows Server', 'Windows.svg', 6);
```
