package constants

type AppType string

const (
	APPHTTP  AppType = "http"
	APPHTTPS AppType = "https"
	APPSSH   AppType = "ssh"
)

type ProxyType string

const (
	PROXYTCP    ProxyType = "tcp"
	PROXYUDP    ProxyType = "udp"
	PROXYHTTP   ProxyType = "http"
	PROXYHTTPS  ProxyType = "https"
	PROXYTCPMUX ProxyType = "tcpmux"
	PROXYSTCP   ProxyType = "stcp"
	PROXYSUDP   ProxyType = "sudp"
	PROXYXTCP   ProxyType = "xtcp"
)

type Multiplexer string

const (
	MUXHTTPCONNECT Multiplexer = "httpconnect"
)

type PortType string

const (
	PORTTYPEBIND              PortType = "bind"
	PORTTYPEVHOSTHTTP         PortType = "vhost_http"
	PORTTYPEVHOSTHTTPS        PortType = "vhost_https"
	PORTTYPETCPMUXHTTPCONNECT PortType = "tcpmux_http_connect"
)

const (
	ServerToBeDeploy = 0
	ServerDeployed   = 1
)

const AUTHMETHOD = "token"
