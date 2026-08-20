package ginx

import (
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/render"
	"go.opentelemetry.io/otel/trace"
	"strings"
)

// GinHandler gin.HandleFunc with Render interface
type GinHandler func(c *gin.Context) Render

// GinRouters register route
type GinRouters interface {
	// Use resgister middleware
	Use(handler ...gin.HandlerFunc) GinRouters
	// Handle use GinHandler to register route
	Handle(method, path string, handler GinHandler) GinRouters
}

type ginGroup struct {
	g gin.IRoutes
}

func (r *ginGroup) Use(handler ...gin.HandlerFunc) GinRouters {
	g := r.g.Use(handler...)
	return &ginGroup{g: g}
}

func (r *ginGroup) Handle(method, path string, handler GinHandler) GinRouters {
	g := r.g.Handle(method, path, buildGinHandler(handler))
	return &ginGroup{g: g}
}

func buildGinHandler(handler GinHandler) gin.HandlerFunc {
	return func(c *gin.Context) {
		if r := handler(c); r != nil {
			r = injectTraceIDIntoRender(c, r)
			c.Render(c.Writer.Status(), r)
		}
	}
}

func injectTraceIDIntoRender(c *gin.Context, r Render) Render {
	j, ok := r.(render.JSON)
	if !ok {
		return r
	}

	resp, ok := j.Data.(Response)
	if !ok {
		if pr, ok := j.Data.(*Response); ok && pr != nil {
			resp = *pr
		} else {
			return r
		}
	}

	tid := currentTraceIDFromGin(c)
	if tid == "" {
		return r
	}

	// Always include top-level traceID.
	resp.TraceID = tid

	// Best-effort: also inject into data if it's a JSON object map.
	if m, ok := resp.Data.(map[string]any); ok {
		if _, exists := m["traceID"]; !exists {
			m["traceID"] = tid
		}
		resp.Data = m
	}

	j.Data = resp
	return j
}

func currentTraceIDFromGin(c *gin.Context) string {
	if sc := trace.SpanFromContext(c.Request.Context()).SpanContext(); sc.IsValid() {
		if tid := sc.TraceID().String(); tid != "" {
			return tid
		}
	}
	for _, k := range []string{"X-Trace-Id", "X-Trace-ID", "X-Request-Id", "X-Request-ID", "Trace-Context"} {
		if v := strings.TrimSpace(c.GetHeader(k)); v != "" {
			return v
		}
	}
	return ""
}
