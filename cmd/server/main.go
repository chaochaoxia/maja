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

	sessions := service.NewSessionService(repo)
	roomHub := appws.NewHub()
	roomService := service.NewRoomService(sessions, repo, roomHub)
	_ = roomService.RestoreFromRepository()
	roomService.StartExpiredRoomSweep()
	roomSocketHandler := appws.NewHandler(roomService, sessions, roomHub)
	router := apphttp.NewRouter(&apphttp.Dependencies{
		RoomService:       roomService,
		RoomSocketHandler: roomSocketHandler.Handle,
	})
	_ = router.Run(cfg.Port)
}
