package cmd

import (
	"context"
	"net/http"
	"os"
	"sync"

	ginx2 "codeup.aliyun.com/65b21d33076e069afe3d3253/zeus/ginx"
	"codeup.aliyun.com/65b21d33076e069afe3d3253/zeus/log"
	"github.com/gin-gonic/gin"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

const (
	WebServerAddr      = "DefaultAddress"
	GinUse             = "gin"
	healthGroupPath    = "/healthx"
	healthLivenessPath = "/liveness"
)

var (
	defaultWebServerAddr = ":8080"
	livenessStatus       = true
)

type ginCommand struct {
	ginx2.ZeroGinRouter
	cmd           *cobra.Command
	server        *http.Server
	addr          string
	once          sync.Once
	shutdownSteps []StopStep
}

func NewGinCommand(opts ...ginx2.GinOption) *ginCommand {
	return &ginCommand{
		ZeroGinRouter: ginx2.NewZeroGinRouter(opts...),
		cmd:           &cobra.Command{Use: GinUse, Short: "Run as go-zero server"},
		server:        &http.Server{},
		shutdownSteps: []StopStep{},
	}
}

func (t *ginCommand) GetCmd() *cobra.Command {
	t.once.Do(func() {
		if envAddr := os.Getenv(WebServerAddr); envAddr != "" {
			defaultWebServerAddr = envAddr
		}
	})

	t.server.Addr = defaultWebServerAddr
	t.cmd.RunE = func(cmd *cobra.Command, args []string) error {
		t.registerHealth()
		t.startServer()
		return nil
	}

	return t.cmd
}

func (t *ginCommand) RegShutdownFunc(stopSteps ...StopStep) {
	t.shutdownSteps = append(t.shutdownSteps, stopSteps...)
}

func (t *ginCommand) RegFlagSet(set *pflag.FlagSet) {
	t.cmd.Flags().AddFlagSet(set)
}

func (t *ginCommand) Flags() *pflag.FlagSet {
	return t.cmd.Flags()
}

func (g *ginCommand) startServer() {
	log.Infof("[Zeus] Engine setting with address %v", g.server.Addr)
	g.server.Handler = g.Handler()
	/*if opentelemetry.TracerIsEnable() {
		log.Infof("[Dio] Engine use opentelemetry trace")
		g.server.Handler = opentelemetry.InitHttpHandler(g.server.Handler)

	}*/

	if err := g.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Infof("listen: %s\n", err)
		os.Exit(1)
	}
}

func (g *ginCommand) registerHealth() {
	healthxGroup := g.Group(healthGroupPath)
	healthxGroup.Handle(http.MethodGet, healthLivenessPath, func(c *gin.Context) ginx2.Render {
		if !livenessStatus {
			c.JSON(http.StatusInternalServerError, "livenesss is closed")
			return nil
		}
		return ginx2.Success("ok")
	})
}

func (g *ginCommand) stopServer() {
	log.Infof("[info] Server exiting")
	if err := g.server.Shutdown(context.TODO()); err != nil {
		log.Infof("[error] Server forced to shutdown:", err)
		os.Exit(1)
	}
}

func (g *ginCommand) GetShutdownFunc() StopFunc {
	return func() {
		for _, stopSteps := range g.shutdownSteps {
			log.Infof("run shutdown %v", stopSteps.StepName)
			stopSteps.StopFn()
		}
		g.stopServer()
	}
}
