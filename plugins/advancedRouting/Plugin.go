package advancedRouting

import (
	"GateAdvanvedRouting/plugins/advancedRouting/config"
	"context"
	"os"

	"github.com/go-logr/logr"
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

	var config config.Config
	err = decoder.Decode(&config)
	if err != nil {
		log.Error(err, "Failed to decode routeConfig.yml")
		return err
	}
	router, err := config.Decode()
	if err != nil {
		log.Error(err, "Failed to decode routeConfig.yml")
		return err
	}
	err = router.SetupRoutes(p)
	if err != nil {
		log.Error(err, "Failed to setup routes")
		return err
	}

	return nil
}
