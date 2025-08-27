package service

import (
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/rogeecn/gosub/config"
	"github.com/rogeecn/gosub/service/subscriber"
	"github.com/rogeecn/gosub/service/utils"
	"github.com/samber/lo"
	log "github.com/sirupsen/logrus"
)

func Serve() error {
	app := fiber.New()

	app.Get("/", func(ctx fiber.Ctx) error {
		return ctx.SendString(FetchSubscribers())
	})

	log.Infof("Starting server on %s", config.C.Listen())
	return app.Listen(config.C.Listen())
}

func FetchSubscribers() string {
	nodes := []subscriber.Node{}
	for _, sub := range config.C.Subscribers {
		logger := log.WithField("channel", sub.Name)
		logger.Infof("fetching link %s", sub.URL)
		if err := sub.Fetch(); err != nil {
			log.Errorf("Failed to fetch subscriber data: %v", err)
			continue
		}

		if err := sub.Parse(); err != nil {
			logger.Errorf("failed to parse data %s: %v", sub.Name, err)
			continue
		}
		logger.Infof("[%s] fetched %d nodes ", sub.Name, len(sub.Nodes()))
		nodes = append(nodes, sub.Nodes()...)
	}

	urls := lo.FilterMap(nodes, func(n subscriber.Node, _ int) (string, bool) {
		log.Infof("node: %s", n.GetName())
		u, err := n.URL()
		if err != nil {
			return "", false
		}
		return u, true
	})

	log.Infof("total %d nodes", len(urls))
	content := strings.Join(urls, "\n")
	return utils.Base64Encode([]byte(content))
}
