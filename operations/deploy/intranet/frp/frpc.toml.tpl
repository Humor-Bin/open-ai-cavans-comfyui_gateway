serverAddr = "39.97.254.223"
serverPort = 6000
loginFailExit = false

auth.method = "token"
auth.token = "__FRP_TOKEN__"

transport.protocol = "tcp"
transport.tls.enable = true
transport.poolCount = 5
transport.heartbeatInterval = 10
transport.heartbeatTimeout = 30

[[proxies]]
name = "open-ai-canvas-web"
type = "tcp"
localIP = "127.0.0.1"
localPort = 3000
remotePort = 3100

healthCheck.type = "http"
healthCheck.path = "/api/health"
healthCheck.intervalSeconds = 10
healthCheck.timeoutSeconds = 3
healthCheck.maxFailed = 3
