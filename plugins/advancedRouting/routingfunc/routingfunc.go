package routingfunc

import (
	"GateAdvanvedRouting/plugins/advancedRouting/Route"
	"GateAdvanvedRouting/plugins/advancedRouting/server"

	"go.minekube.com/gate/pkg/edition/java/proxy"
)

type RoutingFunc struct {
	Name string
	Func func(proxy *proxy.Proxy, node *Route.Node) *server.Server
}

var RoutingFuncs = map[string]RoutingFunc{
	"random":  Random,
	"highest": Highest,
}
