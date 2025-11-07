package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type CacheResponse struct {
	Data        []byte
	StatusCode  int
	ContentType string
	ExpireAt    int64
}

var cache = make(map[string]CacheResponse)

func main() {

	port := flag.Int("port", 8000, "Port to run the proxy on!")
	orgin := flag.String("origin", "", "Origin to be forwarded to")
	clearCache := flag.Bool("clear-cache", false, "Clear cache")
	flag.Parse()
	cacheTTL := 60

	if *clearCache {
		cache = make(map[string]CacheResponse)
	}

	if *orgin == "" {
		fmt.Println("Origin is required!")
		return
	}

	router := gin.Default()
	router.Any("/*path", func(context *gin.Context) {
		path := context.Param("path")
		url := *orgin + path

		item, ok := cache[url]

		if ok && item.ExpireAt > time.Now().Unix() {
			context.Header("X-Cache", "HIT")
			context.Data(item.StatusCode, item.ContentType, item.Data)
			return
		}

		resp, err := http.Get(url)
		if err != nil {

			context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		cache[url] = CacheResponse{
			Data:        body,
			StatusCode:  resp.StatusCode,
			ContentType: resp.Header.Get("Content-Type"),
			ExpireAt:    time.Now().Unix() + int64(cacheTTL),
		}
		context.Header("X-Cache", "MISS")
		context.Data(resp.StatusCode, resp.Header.Get("Content-Type"), body)

	})
	portStr := strconv.Itoa(*port)
	router.Run(":" + portStr)

}
