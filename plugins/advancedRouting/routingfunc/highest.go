package routingfunc

import (
	"GateAdvanvedRouting/plugins/advancedRouting/Route"
	"GateAdvanvedRouting/plugins/advancedRouting/server"

	"go.minekube.com/gate/pkg/edition/java/proxy"
)

var Highest = RoutingFunc{
	Name: "highest",
	Func: func(proxy *proxy.Proxy, node *Route.Node) *server.Server {
		serverSlice := make([]server.Server, len(node.ChildServers))
		for _, v := range node.ChildServers {
			serverSlice = append(serverSlice, *v)
		}
		highest := 0
		var highestServer *server.Server
		for _, server := range serverSlice {
			registeredServer := proxy.Server(server.Name())
			if registeredServer.Players().Len() > highest {
				highest = registeredServer.Players().Len()
				highestServer = &server
			}
		}
		return highestServer
	},
}
