package main

import (
	"GateAdvanvedRouting/plugins/advancedRouting"

	"go.minekube.com/gate/cmd/gate"
	"go.minekube.com/gate/pkg/edition/java/proxy"
)

func main() {
	proxy.Plugins = append(proxy.Plugins, advancedRouting.Plugin)
	gate.Execute()
}
