package routingfunc

import (
	"GateAdvanvedRouting/plugins/advancedRouting/Route"
	"GateAdvanvedRouting/plugins/advancedRouting/server"

	"go.minekube.com/gate/pkg/edition/java/proxy"
)

var Highest = RoutingFunc{
	Name: "highest",
	Func: func(p *proxy.Proxy, node *Route.Node) *server.Server {
		serverSlice := make([]server.Server, len(node.ChildServers))
		for _, v := range node.ChildServers {
			serverSlice = append(serverSlice, *v)
		}
		highest := 0
		var highestServer proxy.RegisteredServer
		var registeredServers []proxy.RegisteredServer
		for _, server := range serverSlice {
			for _, registeredServer := range p.Servers() {
				if server.Name() == registeredServer.ServerInfo().Name() {
					registeredServers = append(registeredServers, registeredServer)
				}
			}
		}

		for _, server := range registeredServers {
			if server.Players().Len() == 0 {
				if highest > 0 {
					continue
				}
				highestServer = server
				continue
			}
			if server.Players().Len() > highest {
				highest = server.Players().Len()
				highestServer = server
			}
		}
		for _, server := range serverSlice {
			if server.Name() == highestServer.ServerInfo().Name() {
				return &server
			}
		}
		return nil
	},
}
