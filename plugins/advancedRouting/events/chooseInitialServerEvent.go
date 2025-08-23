package events

import (
	"GateAdvanvedRouting/plugins/advancedRouting/Route"

	"go.minekube.com/gate/pkg/edition/java/proxy"
)

func ChooseInitialServerEvent(r *Route.Router, p *proxy.Proxy) func(*proxy.PlayerChooseInitialServerEvent) {
	return func(e *proxy.PlayerChooseInitialServerEvent) {
		targert, _ := r.GetRoute(Route.Route{}, p)
		e.SetInitialServer(targert)
	}
}
