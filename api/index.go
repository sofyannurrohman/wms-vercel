package handler

import (
	"net/http"
	"strings"
	"sync"

	"trading-barang-vercel/backend/router"

	"github.com/gin-gonic/gin"
)

var (
	engineOnce sync.Once
	engine     *gin.Engine
)

func getEngine() *gin.Engine {
	engineOnce.Do(func() {
		gin.SetMode(gin.ReleaseMode)
		engine = router.BuildEngineWithLazyDB()
	})
	return engine
}

// restoreRewrittenPath normalizes Vercel's rewrite path back to the original route
// while preserving all other query parameters.
func restoreRewrittenPath(r *http.Request) {
	q := r.URL.Query()
	if targetPath := q.Get("__path"); targetPath != "" {
		q.Del("__path")
		if !strings.HasPrefix(targetPath, "/") {
			targetPath = "/" + targetPath
		}
		r.URL.Path = targetPath
		r.URL.RawQuery = q.Encode()
		return
	}

	// Fallback if invoked directly under /api/index without __path
	if strings.HasPrefix(r.URL.Path, "/api/index") {
		trimmed := strings.TrimPrefix(r.URL.Path, "/api/index")
		if trimmed == "" {
			trimmed = "/"
		}
		r.URL.Path = trimmed
	}
}

// Handler is the entrypoint executed by Vercel's Go Serverless Runtime.
func Handler(w http.ResponseWriter, r *http.Request) {
	restoreRewrittenPath(r)
	getEngine().ServeHTTP(w, r)
}
