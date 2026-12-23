package main

import (
	"log"

	appconfig "maja/internal/config"
	"maja/internal/service"
	"maja/internal/store"
	apphttp "maja/internal/transport/http"
	appws "maja/internal/transport/ws"
)

func main() {
	cfg := appconfig.Load()

	var repo store.Repository
	if cfg.MySQLDSN != "" {
		openedRepo, err := store.OpenMySQL(cfg.MySQLDSN)
		if err != nil {
			log.Fatalf("mysql migrate: %v", err)
		}
		repo = openedRepo
		log.Print("mysql ready, tables migrated")
	}

	var userRepo store.UserRepository
	if repo != nil {
		if typed, ok := repo.(store.UserRepository); ok {
			userRepo = typed
		}
	}
	authService := service.NewAuthService(userRepo)
	if err := authService.RestoreFromRepository(); err != nil {
		log.Printf("auth restore warning: %v", err)
	}

	sessions := service.NewSessionService(repo)
	roomHub := appws.NewHub()
	roomService := service.NewRoomService(sessions, repo, roomHub)
	roomService.SetAuthService(authService)
	_ = roomService.RestoreFromRepository()
	roomService.StartExpiredRoomSweep()
	roomSocketHandler := appws.NewHandler(roomService, sessions, roomHub)
	router := apphttp.NewRouter(&apphttp.Dependencies{
		RoomService:       roomService,
		AuthService:       authService,
		RoomSocketHandler: roomSocketHandler.Handle,
		WSStats:           roomHub,
	})
	_ = router.Run(cfg.Port)
}
