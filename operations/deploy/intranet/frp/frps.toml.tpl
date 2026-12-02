bindAddr = "0.0.0.0"
bindPort = 6000
proxyBindAddr = "0.0.0.0"

auth.method = "token"
auth.token = "__FRP_TOKEN__"

allowPorts = [
  { start = 3100, end = 3100 },
]

transport.tls.force = false
transport.maxPoolCount = 5
log.to = "console"
log.level = "info"
