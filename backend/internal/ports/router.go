package ports

import (
    "context"
    "fmt"
    "net/http"
    "strconv"
    "time"

    "github.com/gin-contrib/cors"
    "github.com/gin-gonic/gin"

    "github.com/andres/stocks-recommender/backend/internal/repo"
    "github.com/andres/stocks-recommender/backend/internal/service"
)

func parseInt(s string) int { n, _ := strconv.Atoi(s); return n }

func NewRouter(svc *service.StockService, r *repo.Repository) *gin.Engine {
    g := gin.Default()

    g.Use(cors.New(cors.Config{
        AllowOrigins:  []string{"http://localhost:5173","http://127.0.0.1:5173"},
        AllowMethods:  []string{"GET","POST","OPTIONS"},
        AllowHeaders:  []string{"Origin","Content-Type","Authorization"},
        ExposeHeaders: []string{"Content-Length"},
        MaxAge:        12 * time.Hour,
    }))

    g.GET("/api/health", func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{"ok": true})
    })

    g.GET("/api/stocks", func(c *gin.Context) {
        q := c.Query("q")
        limit := parseInt(c.DefaultQuery("limit","50"))
        offset := parseInt(c.DefaultQuery("offset","0"))
        items, err := r.ListStocks(c.Request.Context(), q, limit, offset)
        if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
        c.JSON(http.StatusOK, gin.H{"items": items})
    }) 
    
    g.POST("/api/refresh", func(c *gin.Context) {
        if svc.IsRefreshing() { // ahora existe
            c.JSON(http.StatusConflict, gin.H{"status":"already_running"})
            return
        }
        c.JSON(http.StatusAccepted, gin.H{"status":"scheduled"})
        go func() {
            ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
            defer cancel()
            start := time.Now()
            if err := svc.Refresh(ctx); err != nil {
                fmt.Printf("[refresh] ERROR after %v: %v\n", time.Since(start), err)
                return
            }
            fmt.Printf("[refresh] OK in %v\n", time.Since(start))
        }()
    })
    g.GET("/api/recommendation", func(c *gin.Context) {
        items, err := r.ListStocks(c.Request.Context(), "", 200, 0)
        if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}); return }
        best, score, reason := service.RecommendBestWithReason(items)
        if best == nil { c.JSON(http.StatusNotFound, gin.H{"error":"no data"}); return }
        c.JSON(http.StatusOK, gin.H{"item": best, "score": score, "reason": reason})
    })

    return g
}
