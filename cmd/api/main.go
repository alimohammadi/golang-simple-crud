// main.go
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	//  "github.com/go-redis/redis/v8"

	app "github.com/wingo-bingo/streaming/internal/app"
	cfgpkg "github.com/wingo-bingo/streaming/internal/config"
	"github.com/wingo-bingo/streaming/internal/data"
	database "github.com/wingo-bingo/streaming/internal/database"
	internalHttp "github.com/wingo-bingo/streaming/internal/http"
	rediscfg "github.com/wingo-bingo/streaming/internal/redis"
	"github.com/wingo-bingo/streaming/internal/services"
)

/*
application struct:
- Encapsulates the application's dependencies, including:
  - `config`: The application's configuration settings.
  - `logger`: A logger instance to handle log messages.
*/
// type application struct {
// 	config cfgpkg.Config
// 	logger *log.Logger
// 	cache  *redis.Client // Redis client
// 	models *data.Models  // Your data/models layer
// }

func main() {
	cfg := cfgpkg.Load()
	logger := log.New(os.Stdout, "INFO\t", log.Ldate|log.Ltime)

	db, err := database.ConnectDB(database.DBConfig(cfg.DB))
	if err != nil {
		logger.Fatalf("Failed to connect to database: %s", err)
	}
	defer db.Close()

	redisClient, err := rediscfg.ConnectRedis(rediscfg.RedisConfig(cfg.Redis))
	if err != nil {
		logger.Fatalf("Failed to connect to Redis: %s", err)
	}
	defer redisClient.Close()

	app := &app.Application{
		Config: cfg,
		Logger: logger,
		Cache:  redisClient,
		Models: data.NewModels(db),
		Auth:   services.AuthService{Secret: []byte("your-secret-key")},
	}

	router := internalHttp.NewRouter(app)

	/*
	   Initialize the HTTP server
	   - Set the server's address to listen on the specified port.
	   - Assign the router as the handler.
	   - Configure timeouts for idle, read, and write operations.
	   - Set up an error logger to capture server errors.
	*/
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", app.Config.Port),
		Handler:      router,
		IdleTimeout:  time.Minute,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	app.Logger.Printf("Starting server on port %d in %s mode", app.Config.Port, app.Config.Env)

	err = srv.ListenAndServe()
	if err != nil {
		app.Logger.Fatalf("Could not start server: %s", err)
	}
}
