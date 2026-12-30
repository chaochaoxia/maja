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
	userHub := appws.NewUserHub(authService)
	var socialRepo store.SocialRepository
	if repo != nil {
		if typed, ok := repo.(store.SocialRepository); ok {
			socialRepo = typed
		}
	}
	socialService := service.NewSocialService(authService, roomService, socialRepo, userHub)
	if err := socialService.RestoreFromRepository(); err != nil {
		log.Printf("social restore warning: %v", err)
	}
	router := apphttp.NewRouter(&apphttp.Dependencies{
		RoomService:       roomService,
		AuthService:       authService,
		SocialService:     socialService,
		RoomSocketHandler: roomSocketHandler.Handle,
		UserSocketHandler: userHub.Handle,
		WSStats:           roomHub,
	})
	_ = router.Run(cfg.Port)
}
