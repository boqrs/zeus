package pprof

import (
	"net/http"
	"net/http/pprof"
	"os"
	"os/signal"
	"syscall"

	ginx2 "codeup.aliyun.com/65b21d33076e069afe3d3253/zeus/ginx"
	"github.com/gin-gonic/gin"
)

var pprofAddr = ":9092"

func Setup() {
	go func() {
		pprofSignal := make(chan os.Signal, 1)
		// in alpine kill -12 $pid and in mac kill -31 $pid
		signal.Notify(pprofSignal, syscall.SIGUSR2)
		select {
		case <-pprofSignal:
			setup()
		}
	}()
}

func setup() {
	r := ginx2.NewZeroGinRouter()
	pprofGroup := r.Group("/debug/pprof")
	pprofGroup.Handle(http.MethodGet, "/", func(c *gin.Context) ginx2.Render {
		pprof.Index(c.Writer, c.Request)
		return nil
	})
	pprofGroup.Handle(http.MethodGet, "/cmdline", func(c *gin.Context) ginx2.Render {
		pprof.Cmdline(c.Writer, c.Request)
		return nil
	})
	pprofGroup.Handle(http.MethodGet, "/profile", func(c *gin.Context) ginx2.Render {
		pprof.Profile(c.Writer, c.Request)
		return nil
	})
	pprofGroup.Handle(http.MethodGet, "/symbol", func(c *gin.Context) ginx2.Render {
		pprof.Symbol(c.Writer, c.Request)
		return nil
	})
	pprofGroup.Handle(http.MethodGet, "/trace", func(c *gin.Context) ginx2.Render {
		pprof.Trace(c.Writer, c.Request)
		return nil
	})
	pprofGroup.Handle(http.MethodGet, "/allocs", func(c *gin.Context) ginx2.Render {
		pprof.Handler("allocs").ServeHTTP(c.Writer, c.Request)
		return nil
	})
	pprofGroup.Handle(http.MethodGet, "/block", func(c *gin.Context) ginx2.Render {
		pprof.Handler("block").ServeHTTP(c.Writer, c.Request)
		return nil
	})
	pprofGroup.Handle(http.MethodGet, "/goroutine", func(c *gin.Context) ginx2.Render {
		pprof.Handler("goroutine").ServeHTTP(c.Writer, c.Request)
		return nil
	})
	pprofGroup.Handle(http.MethodGet, "/heap", func(c *gin.Context) ginx2.Render {
		pprof.Handler("heap").ServeHTTP(c.Writer, c.Request)
		return nil
	})
	pprofGroup.Handle(http.MethodGet, "/mutex", func(c *gin.Context) ginx2.Render {
		pprof.Handler("mutex").ServeHTTP(c.Writer, c.Request)
		return nil
	})
	pprofGroup.Handle(http.MethodGet, "/threadcreate", func(c *gin.Context) ginx2.Render {
		pprof.Handler("threadcreate").ServeHTTP(c.Writer, c.Request)
		return nil
	})
	go func() {
		_ = http.ListenAndServe(pprofAddr, r.Handler())
	}()
}
