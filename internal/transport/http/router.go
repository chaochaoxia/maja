package http

import "github.com/gin-gonic/gin"

func NewRouter(_ any) *gin.Engine {
    router := gin.New()
    router.GET("/health", func(c *gin.Context) {
        c.String(200, "ok")
    })
    return router
}
