package main

import (
	"flag"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kydenul/log"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/viper"

	"github.com/kydenul/mcp-svr/internal/sse"
)

var httpAddr = flag.String("http", ":8080", "use SSE HTTP at this address (default :8080)")

func init() {
	viper.AddConfigPath(filepath.Join(".", "etc"))

	viper.SetConfigType("yaml")
	viper.SetConfigName("config")

	// Read matched environment variables
	viper.AutomaticEnv()
	viper.SetEnvPrefix("MCP_SVR")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// Read config file.
	// If a config file is specified, use it. Otherwise, search in defaultConfigDir.
	if err := viper.ReadInConfig(); err != nil {
		panic(fmt.Sprintf("Failed to read viper config file: %v", err))
	}

	log.ReplaceLogger(
		log.NewLogger(
			log.NewOptions().
				WithPrefix(viper.GetString("log.prefix")).
				WithDirectory(viper.GetString("log.directory")).
				WithLevel(viper.GetString("log.level")).
				WithTimeLayout(viper.GetString("log.time-layout")).
				WithFormat(viper.GetString("log.format")).
				WithDisableCaller(viper.GetBool("log.disable-caller")).
				WithDisableStacktrace(viper.GetBool("log.disable-stacktrace")).
				WithDisableSplitError(viper.GetBool("log.disable-split-error")).
				WithMaxSize(viper.GetInt("log.max-size")).
				WithMaxBackups(viper.GetInt("log.max-backups")).
				WithCompress(viper.GetBool("log.compress")),
		),
	)
}

// ginLoggerMiddleware 将 kydenul/log 作为 Gin 中间件
func ginLoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		// 处理请求
		c.Next()

		// 记录日志
		latency := time.Since(start)
		clientIP := c.ClientIP()
		method := c.Request.Method
		statusCode := c.Writer.Status()
		bodySize := c.Writer.Size()

		if raw != "" {
			path = path + "?" + raw
		}

		log.Infof("[GIN] %3d | %13v | %15s | %-7s %s",
			statusCode,
			latency,
			clientIP,
			method,
			path,
		)

		if len(c.Errors) > 0 {
			log.Errorf("Request errors: %v", c.Errors.String())
		}

		if bodySize >= 0 {
			log.Debugf("Response body size: %d bytes", bodySize)
		}
	}
}

func main() {
	flag.Parse()

	if httpAddr == nil || *httpAddr == "" {
		log.Fatal("http address not set")
	}

	server1 := mcp.NewServer(&mcp.Implementation{Name: "greeter1"}, nil)
	mcp.AddTool(server1, &mcp.Tool{Name: "greet1", Description: "say hi"}, sse.SayHi)

	// Create MCP SSE handler
	mcpHandler := mcp.NewSSEHandler(func(request *http.Request) *mcp.Server {
		url := request.URL.Path
		log.Infof("Handling request for URL %s\n", url)
		switch url {
		case "/api/greet-v1":
			// Map /api/greet-v1 to greeter1 server
			log.Infof("Mapping /api/greet-v1 to greeter1 server")
			return server1
		default:
			log.Warnf("Unknown URL path: %s, returning nil", url)
			return nil
		}
	})

	// Setup Gin router
	r := gin.New()

	// 使用自定义的日志中间件
	r.Use(ginLoggerMiddleware())
	r.Use(gin.Recovery())

	// Add routes for MCP servers
	r.Any("/api/greet-v1", gin.WrapH(mcpHandler))

	log.Infof("MCP servers serving at %s", *httpAddr)
	if err := r.Run(*httpAddr); err != nil {
		log.Fatal("Failed to start server: %v", err)
	}
}
