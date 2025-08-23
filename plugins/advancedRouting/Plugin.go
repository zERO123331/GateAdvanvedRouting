package advancedRouting

import (
	"GateAdvanvedRouting/plugins/advancedRouting/config"
	"GateAdvanvedRouting/plugins/advancedRouting/events"
	"context"
	"os"

	"github.com/go-logr/logr"
	"github.com/robinbraemer/event"
	"go.minekube.com/brigodier"
	"go.minekube.com/gate/pkg/command"
	"go.minekube.com/gate/pkg/edition/java/proxy"
	"gopkg.in/yaml.v3"
)

var Plugin = proxy.Plugin{
	Name: "advancedRouting",
	Init: Init,
}

func Init(ctx context.Context, p *proxy.Proxy) error {
	log := logr.FromContextOrDiscard(ctx)
	log.Info(
		"Initializing advancedRouting plugin",
	)

	log.Info("Loading routeConfig.yml")
	file, err := os.Open("routeConfig.yml")
	if err != nil {
		log.Error(err, "Failed to open routeConfig.yml")
		return err
	}
	defer file.Close()
	decoder := yaml.NewDecoder(file)

	var cfg config.Config
	err = decoder.Decode(&cfg)
	if err != nil {
		log.Error(err, "Failed to decode routeConfig.yml")
		return err
	}
	router, err := cfg.Decode()
	if err != nil {
		log.Error(err, "Failed to decode routeConfig.yml")
		return err
	}
	err = router.SetupRoutes(p)
	if err != nil {
		log.Error(err, "Failed to setup routes")
		return err
	}

	log.Info("Successfully loaded routeConfig.yml")
	log.Info("Registering Events...")
	event.Subscribe(p.Event(), 0, events.ChooseInitialServerEvent(router, p))
	log.Info("Events registered")

	p.Command().Register(brigodier.Literal("treeswitcher").Then(brigodier.Argument("path", brigodier.String).Executes(command.Command(func(c *command.Context) error {
		return router.RouteCommand(c, p)
	}))))
	p.Command().Register(brigodier.Literal("relative").Then(brigodier.Argument("path", brigodier.String).Executes(command.Command(func(c *command.Context) error {
		return router.RelativeRouteCommand(c, p)
	}))))

	return nil
}
