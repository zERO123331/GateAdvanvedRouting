package config

import (
	"GateAdvanvedRouting/plugins/advancedRouting/Route"
	"GateAdvanvedRouting/plugins/advancedRouting/routingfunc"
	"GateAdvanvedRouting/plugins/advancedRouting/server"
	"net"

	"go.minekube.com/gate/pkg/util/netutil"
)

type RawNode struct {
	Children map[string]RawNode `yaml:"children,omitempty"`
	Servers  map[string]string  `yaml:"servers,omitempty"`
	Routing  string             `yaml:"routing,omitempty"`
}

func (r *RawNode) Decode() (*Route.Node, error) {
	node := Route.Node{}
	if routingfunc.RoutingFuncs[r.Routing].Name != "" {
		node.ChooseServerFunc = routingfunc.RoutingFuncs[r.Routing].Func
	} else {
		node.ChooseServerFunc = routingfunc.Random.Func
	}
	var err error
	node.ChildNodes = make(map[string]*Route.Node)
	if len(r.Children) > 0 {
		for k, v := range r.Children {
			node.ChildNodes[k], err = v.Decode()
			if err != nil {
				return nil, err
			}
		}
	}
	node.ChildServers = make(map[string]*server.Server)
	if len(r.Servers) > 0 {
		for k, v := range r.Servers {
			s := &server.Server{}
			s.SetName(k)
			_, port, err := net.SplitHostPort(v)
			if err != nil {
				return nil, err
			}
			address, err := netutil.Parse(v, port)
			if err != nil {
				return nil, err
			}
			s.SetAddr(address)
			node.ChildServers[k] = s
		}
	}
	return &node, nil
}

type Config struct {
	Root *RawNode `yaml:"root"`
}

func (c Config) Decode() (*Route.Router, error) {
	router := &Route.Router{}
	root, err := c.Root.Decode()
	if err != nil {
		return nil, err
	}
	router.Root = root
	return router, nil
}
