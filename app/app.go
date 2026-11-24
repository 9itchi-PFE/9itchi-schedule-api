package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"9itchi-schedule-api/repositories"
	"9itchi-schedule-api/router"
	"9itchi-schedule-api/services"
	"9itchi-schedule-api/utils"

	"github.com/gin-gonic/gin"
)

type App struct {
	Config utils.AppConfig
	Router *gin.Engine
	Repos  *repositories.Repositories
	Runner *services.Runner
	// Periodic starts the offer collections and the daily cleanup of expired offers.
	Periodic *services.Periodic
}

func New() *App {
	app := &App{}
	app.setup()
	return app
}

// setup order: config -> repositories (connect + migrate) -> services -> router.
func (app *App) setup() {
	config := utils.LoadConfig()
	if err := config.Validate(); err != nil {
		log.Fatalf("invalid configuration: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	repos, err := repositories.InitRepositories(ctx, config)
	if err != nil {
		log.Fatalf("repositories: %v", err)
	}

	servicesWrapper := services.InitServices(config, repos)

	app.Config = config
	app.Repos = repos
	app.Runner = servicesWrapper.Runner
	app.Periodic = servicesWrapper.Periodic
	app.Router = router.InitializeRouter(servicesWrapper)
}

// Run serves until SIGINT/SIGTERM, then drains requests and closes the database pool.
func (app *App) Run() {
	workerCtx, stopWorker := context.WithCancel(context.Background())
	runnerDone := make(chan error, 1)
	go func() {
		runnerDone <- app.Runner.Run(workerCtx, app.Config.SchedulerInterval)
	}()
	go app.Periodic.Run(workerCtx, app.Config.CollectInterval)

	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", app.Config.Port),
		Handler:           app.Router,
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	stopWorker()
	_ = srv.Shutdown(ctx)
	select {
	case err := <-runnerDone:
		if err != nil {
			log.Printf("scheduler: %v", err)
		}
	case <-ctx.Done():
		log.Printf("scheduler shutdown timed out")
	}
	app.Repos.Close()
}
