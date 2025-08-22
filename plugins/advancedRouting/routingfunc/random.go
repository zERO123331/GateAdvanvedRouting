package routingfunc

import (
	"GateAdvanvedRouting/plugins/advancedRouting/Route"
	"GateAdvanvedRouting/plugins/advancedRouting/server"
	"math/rand"

	"go.minekube.com/gate/pkg/edition/java/proxy"
)

var Random = RoutingFunc{
	Name: "random",
	Func: func(proxy *proxy.Proxy, node *Route.Node) *server.Server {
		serverSlice := make([]server.Server, len(node.ChildServers))
		for _, v := range node.ChildServers {
			serverSlice = append(serverSlice, *v)
		}
		return &serverSlice[rand.Intn(len(serverSlice))]
	},
}
