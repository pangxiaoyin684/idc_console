import axios from 'axios'

export const client = axios.create({
  baseURL: '/api/v1',
  timeout: 10000,
})

client.interceptors.request.use((config) => {
  const token = localStorage.getItem('token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

client.interceptors.response.use(
  (response) => response.data,
  (error) => {
    if (error.response && error.response.status === 401) {
      localStorage.removeItem('token')
      if (window.location.pathname !== '/login') {
        window.location.href = '/login'
      }
    }
    return Promise.reject(error.response?.data || error)
  }
)

export const api = {
  // 认证
  login: (data: any) => client.post('/auth/login', data),
  getUserInfo: () => client.get('/auth/user'),

  // 概览
  getOverview: (params?: any) => client.get('/overview', { params }),

  // 虚拟机生命周期 & 硬件热调整 & 磁盘扩容
  getVMs: (params?: any) => client.get('/vms', { params }),
  getVMList: (params?: any) => client.get('/vms', { params }),
  getVMDetails: (vmid: number) => client.get(`/vms/${vmid}`),
  createVM: (data: any) => client.post('/vms', data),
  updateHardware: (vmid: number, data: any) => client.put(`/vms/${vmid}/hardware`, data),
  resizeDisk: (vmid: number, data: any) => client.post(`/vms/${vmid}/disks/resize`, data),
  attachDisk: (vmid: number, data: any) => client.post(`/vms/${vmid}/disks`, data),
  resetPassword: (vmid: number, data: any) => client.post(`/vms/${vmid}/reset-password`, data),
  controlVM: (vmid: number, action: string) => client.post(`/vms/${vmid}/control`, { action }),
  moveVMToRecycle: (vmid: number) => client.post(`/vms/${vmid}/recycle`),
  moveToRecycle: (vmid: number) => client.post(`/vms/${vmid}/recycle`),
  getRecycleVMs: () => client.get('/recycle/vms'),
  restoreRecycleVM: (vmid: number) => client.post(`/recycle/vms/${vmid}/restore`),
  restoreRecycle: (vmid: number) => client.post(`/recycle/vms/${vmid}/restore`),
  destroyVM: (vmid: number) => client.delete(`/recycle/vms/${vmid}`),
  destroyPermanently: (vmid: number) => client.delete(`/recycle/vms/${vmid}`),
  getVMSnapshots: (vmid: number) => client.get(`/vms/${vmid}/snapshots`),
  createVMSnapshot: (vmid: number, data: any) => client.post(`/vms/${vmid}/snapshots`, data),
  deleteVMSnapshot: (vmid: number, name: string) => client.delete(`/vms/${vmid}/snapshots/${name}`),
  getVMMetrics: (vmid: number, timeRange?: string) => client.get(`/vms/${vmid}/metrics`, { params: { time_range: timeRange } }),
  getVncTicket: (vmid: number) => client.get(`/vms/${vmid}/vnc`),

  // 宿主机节点与集群
  getNodes: () => client.get('/nodes'),
  getNodeDetails: (id: number) => client.get(`/nodes/${id}`),
  createNode: (data: any) => client.post('/nodes', data),
  testNodeConnection: (data: any) => client.post('/nodes/test-connection', data),
  getAreas: () => client.get('/areas'),
  createArea: (data: any) => client.post('/areas', data),
  deleteArea: (id: number) => client.delete(`/areas/${id}`),
  getNodeGroups: () => client.get('/node-groups'),
  createNodeGroup: (data: any) => client.post('/node-groups', data),
  deleteNodeGroup: (id: number) => client.delete(`/node-groups/${id}`),

  // IPAM 与网络 (一级网段列表、二级 IP 明细、批量生成、IP分组)
  getSubnets: (type?: string) => client.get('/ipam/subnets', { params: { type } }),
  getSubnetDetails: (id: number) => client.get(`/ipam/subnets/${id}`),
  getSubnetIPs: (id: number, params?: any) => client.get(`/ipam/subnets/${id}/ips`, { params }),
  createSubnet: (data: any) => client.post('/ipam/subnets', data),
  addSingleIP: (subnetId: number, data: any) => client.post(`/ipam/subnets/${subnetId}/ips`, data),
  updateIP: (id: number, data: any) => client.put(`/ipam/ips/${id}`, data),
  batchGenerateIPs: (subnetId: number, data: any) => client.post(`/ipam/subnets/${subnetId}/batch-generate`, data),
  deleteIP: (id: number) => client.delete(`/ipam/ips/${id}`),
  getIPGroups: () => client.get('/ipam/groups'),
  createIPGroup: (data: any) => client.post('/ipam/groups', data),
  deleteIPGroup: (id: number) => client.delete(`/ipam/groups/${id}`),

  // 镜像库与节点同步矩阵
  getISOs: () => client.get('/iso'),
  createISO: (data: any) => client.post('/iso', data),
  downloadISOToNode: (id: number, nodeId: number) => client.post(`/iso/${id}/download-node`, { node_id: nodeId }),
  toggleISOStatus: (id: number) => client.post(`/iso/${id}/toggle-status`),
  deleteISO: (id: number) => client.delete(`/iso/${id}`),

  // 安全组
  getSecurityGroups: () => client.get('/security-groups'),
  createSecurityGroup: (data: any) => client.post('/security-groups', data),
  getSecurityRules: (groupId: number) => client.get(`/security-groups/${groupId}/rules`),
  createSecurityRule: (groupId: number, data: any) => client.post(`/security-groups/${groupId}/rules`, data),
  deleteSecurityRule: (ruleId: number) => client.delete(`/security-rules/${ruleId}`),

  // 套餐
  getPackages: () => client.get('/packages'),
  createPackage: (data: any) => client.post('/packages', data),
  deletePackage: (id: number) => client.delete(`/packages/${id}`),

  // 日志 (用户操作、审计流水、底层任务)
  getUserLogs: (params?: any) => client.get('/logs/user-operations', { params }),
  getAuditLogs: (params?: any) => client.get('/logs/audit', { params }),
  getTaskLogs: (params?: any) => client.get('/logs/tasks', { params }),

  // 用户与权限
  getUsers: () => client.get('/users'),
  createUser: (data: any) => client.post('/users', data),
  deleteUser: (id: number) => client.delete(`/users/${id}`),

  // 系统设置与生态备份
  getSystemConfig: () => client.get('/system/config'),
  saveSystemConfig: (data: any) => client.post('/system/config', data),
  testLark: (data: any) => client.post('/system/test/lark', data),
  testEmail: (data: any) => client.post('/system/test/email', data),
  getBackups: () => client.get('/system/backups'),
  triggerBackup: () => client.post('/system/backups/trigger'),
}

export default client
