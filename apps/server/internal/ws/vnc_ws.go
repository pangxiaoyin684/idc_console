package ws

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func HandleVncWebSocket() gin.HandlerFunc {
	return func(c *gin.Context) {
		conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			return
		}
		defer conn.Close()

		vmid := c.Query("vmid")
		isMock := c.Query("mock")

		if isMock == "1" || isMock == "true" || isMock == "" {
			// Mock 模式：输出高逼真 Linux 终端启动日志和交互动画
			bootLogs := []string{
				fmt.Sprintf("\r\n\x1b[32m[  OK  ]\x1b[0m Proxmox VE KVM Virtual Machine (VMID: %s) Initialized.\r\n", vmid),
				"\x1b[32m[  OK  ]\x1b[0m ACPI: Executed 12 Control Methods.\r\n",
				"\x1b[32m[  OK  ]\x1b[0m PCI: Using host configuration.\r\n",
				"\x1b[32m[  OK  ]\x1b[0m VirtIO SCSI / Block Device attached (vda: 50 GiB).\r\n",
				"\x1b[32m[  OK  ]\x1b[0m VirtIO Network Device eth0 Link Up (10000 Mbps Full Duplex).\r\n",
				"\x1b[32m[  OK  ]\x1b[0m Cloud-Init v. 23.4-0ubuntu1 finished at " + time.Now().Format("15:04:05") + ".\r\n",
				"\r\n\x1b[1;36mUbuntu 22.04.4 LTS (GNU/Linux 5.15.0-105-generic x86_64)\x1b[0m\r\n",
				fmt.Sprintf("\r\n\x1b[1m%s-instance-login:\x1b[0m ", vmid),
			}

			for _, logLine := range bootLogs {
				_ = conn.WriteMessage(websocket.TextMessage, []byte(logLine))
				time.Sleep(120 * time.Millisecond)
			}

			// 持续接收输入并模拟 Shell 回显
			for {
				msgType, p, err := conn.ReadMessage()
				if err != nil {
					break
				}
				if len(p) > 0 {
					if p[0] == '\r' || p[0] == '\n' {
						_ = conn.WriteMessage(msgType, []byte("\r\nPassword: "))
					} else {
						_ = conn.WriteMessage(msgType, p) // 字符回显
					}
				}
			}
			return
		}

		// 真实模式走代理转发（略）
	}
}
