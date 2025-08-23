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
type RelativeRoute Route

func (r Route) String() string {
	var s string
	for _, v := range r {
		s += v + " "
	}
	return s
}

type RouterServer struct {
	Server *server.Server
	Route  Route
}

type Node struct {
	Name             string                    `yaml:"-"`
	Parent           *Node                     `yaml:"-"`
	Path             Route                     `yaml:"-"`
	ChildNodes       map[string]*Node          `yaml:"children,omitempty"`
	ChildServers     map[string]*server.Server `yaml:"servers,omitempty"`
	ChooseServerFunc func(*proxy.Proxy, *Node) *server.Server
}

func (n *Node) ChooseServer(proxy2 *proxy.Proxy) *server.Server {
	return n.ChooseServerFunc(proxy2, n)
}

func (n *Node) GetServers() map[string]*RouterServer {
	childNodeServers := make(map[string]*RouterServer)
	for k, v := range n.ChildNodes {
		v.Name = k
		v.Parent = n
		v.Path = append(Route{n.Name}, v.Path...)
		childNodeServersReceived := v.GetServers()
		for k, v := range childNodeServersReceived {
			childNodeServers[k] = v
		}
	}
	for k, v := range n.ChildServers {
		current := n
		var path Route
		if n.Parent != nil {
			for current.Parent != nil {
				path = append(Route{current.Name}, path...)
				current = current.Parent
			}
			path = append([]string{"root"}, path...)
			path = append(path, k)
		} else {
			path = append(path, "root", k)
		}
		childNodeServers[k] = &RouterServer{
			Server: v,
			Route:  path,
		}
	}
	return childNodeServers
}

type Router struct {
	Root    *Node
	Servers map[string]*RouterServer
}

func (r *Router) VerifyRoute(route Route) error {
	current := r.Root
	if route[0] == "root" {
		route = route[1:]
	}
	for _, v := range route {
		if current.ChildNodes[v] == nil && current.ChildServers[v] == nil {
			return fmt.Errorf("route %v does not exist", route)
		}
		current = current.ChildNodes[v]
	}
	return nil
}

func (r *Router) SetupRoutes(p *proxy.Proxy) error {
	r.Root.Name = "Root"
	r.Servers = make(map[string]*RouterServer)
	for k, v := range r.Root.GetServers() {
		r.Servers[k] = v
	}
	for _, v := range r.Servers {
		_, err := p.Register(v.Server)
		if err != nil {
			return err
		}
	}
	for _, v := range r.Servers {
		fmt.Printf("%s: %s\n", v.Server.Name(), v.Route)
	}
	return nil
}

// GetRoute returns the server that the player should be connected to based on the route and true if the route points to a server instead of a node
func (r *Router) GetRoute(Route Route, proxy *proxy.Proxy) (proxy.RegisteredServer, bool) {
	if len(Route) == 0 {
		name := r.Root.ChooseServer(proxy).Name()
		return proxy.Server(name), true
	}
	if Route[0] == "root" {
		Route = Route[1:]
	}
	current := r.Root
	var previous *Node
	Route = append(Route, "")
	for _, v := range Route {
		previous = current
		current = current.ChildNodes[v]
		if current == nil {
			if previous.ChildServers[v] != nil {
				return proxy.Server(v), true
			}
			chosenServer := previous.ChooseServer(proxy)
			return proxy.Server(chosenServer.Name()), false
		}
	}
	return nil, false
}

func (r *Router) Route(Route Route, player proxy.Player, proxy *proxy.Proxy) error {
	err := r.VerifyRoute(Route)
	if err != nil {
		return err
	}
	target, _ := r.GetRoute(Route, proxy)
	if target == player.CurrentServer().Server() {
		player.SendMessage(&component.Text{
			Content: "Already on that server",
		})
		return nil
	}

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

func (r *Router) GetPlayerRoute(player proxy.Player, proxy *proxy.Proxy) Route {
	currentServer := player.CurrentServer().Server()

	return r.Servers[currentServer.ServerInfo().Name()].Route
}

func (r *Router) RelativeRoute(Route RelativeRoute, player proxy.Player, proxy *proxy.Proxy) error {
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
		return err
	}
	return nil
}

func (r *Router) RelativeRouteCommand(c *command.Context, p *proxy.Proxy) error {
	stringPath := c.Arguments["path"].Result.(string)
	var path Route = strings.Split(stringPath, "/")

	player := p.PlayerByName(fmt.Sprint(c.Source))
	var err error

	playerRoute := r.GetPlayerRoute(player, p)
	playerRoute = playerRoute[:len(playerRoute)-1]
	for _, v := range path {
		playerRoute, err = r.step(v, playerRoute)
		if err != nil {
			c.Source.SendMessage(&component.Text{
				Content: "Failed to route to " + stringPath + "",
			})
			return err
		}
	}

	err = r.Route(playerRoute, player, p)
	if err != nil {
		c.Source.SendMessage(&component.Text{
			Content: "Failed to route to " + stringPath + "",
		})
		return err
	}
	return nil
}

func (r *Router) step(step string, path Route) (Route, error) {
	switch step {
	case "..":
		if len(path) == 1 {
			return path, fmt.Errorf("cannot step up from root")
		}
		return path[:len(path)-1], nil
	case ".":
		return path, nil
	default:
		if r.VerifyRoute(append(path, step)) != nil {
			return path, fmt.Errorf("route '%v' does not exist", path)
		}
		return append(path, step), nil
	}
}
