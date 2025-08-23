package Route

import (
	"GateAdvanvedRouting/plugins/advancedRouting/server"
	"fmt"
	"strings"

	"go.minekube.com/common/minecraft/component"
	"go.minekube.com/gate/pkg/command"
	"go.minekube.com/gate/pkg/edition/java/proxy"
)

type Route []string

func (r Route) String() string {
	var s string
	for _, v := range r {
		s += v + " "
	}
	return s
}

type Node struct {
	ChildNodes       map[string]*Node          `yaml:"children,omitempty"`
	ChildServers     map[string]*server.Server `yaml:"servers,omitempty"`
	ChooseServerFunc func(*proxy.Proxy, *Node) *server.Server
}

func (n *Node) ChooseServer(proxy2 *proxy.Proxy) *server.Server {
	return n.ChooseServerFunc(proxy2, n)
}

func (n *Node) GetServers() map[string]*server.Server {
	childNodeServers := make(map[string]*server.Server)
	for _, v := range n.ChildNodes {
		childNodeServersReceived := v.GetServers()
		for k, v := range childNodeServersReceived {
			childNodeServers[k] = v
		}
	}
	for k, v := range n.ChildServers {
		childNodeServers[k] = v
	}
	return childNodeServers
}

type Router struct {
	Root    *Node
	Servers map[string]*server.Server
}

func (r *Router) VerifyRoute(Route Route) error {
	current := r.Root
	for _, v := range Route {
		if current.ChildNodes[v] == nil && current.ChildServers[v] == nil {
			return fmt.Errorf("route %v does not exist", Route)
		}
		current = current.ChildNodes[v]
	}
	return nil
}

func (r *Router) SetupRoutes(p *proxy.Proxy) error {
	r.Servers = make(map[string]*server.Server)
	r.Servers = r.Root.GetServers()
	for _, v := range r.Servers {
		_, err := p.Register(v)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *Router) GetRoute(Route Route, proxy *proxy.Proxy) proxy.RegisteredServer {
	if len(Route) == 0 {
		name := r.Root.ChooseServer(proxy).Name()
		return proxy.Server(name)
	}
	current := r.Root
	var previous *Node
	Route = append(Route, "")
	for _, v := range Route {
		previous = current
		current = current.ChildNodes[v]
		if current == nil {
			if previous.ChildServers[v] != nil {
				return proxy.Server(v)
			}
			chosenServer := previous.ChooseServer(proxy)
			return proxy.Server(chosenServer.Name())
		}
	}
	return nil
}

func (r *Router) Route(Route Route, player proxy.Player, proxy *proxy.Proxy) error {
	err := r.VerifyRoute(Route)
	if err != nil {
		return err
	}
	target := r.GetRoute(Route, proxy)
	context := player.Context()
	req := player.CreateConnectionRequest(target)
	res, err := req.Connect(context)
	if err != nil {
		fmt.Println(res)
		fmt.Println(err)
		return err
	}
	return nil
}

func (r *Router) RouteCommand(c *command.Context, p *proxy.Proxy) error {
	stringPath := c.Arguments["path"].Result.(string)
	var path Route = strings.Split(stringPath, "/")
	player := fmt.Sprint(c.Source)

	err := r.Route(path, p.PlayerByName(player), p)
	if err != nil {
		err := c.Source.SendMessage(&component.Text{
			Content: "Failed to route to " + stringPath + "",
		})
		if err != nil {
			return err
		}
		return err
	}
	return nil
}
