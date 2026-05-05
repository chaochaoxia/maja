package main

import (
    appconfig "maja/internal/config"
    "maja/internal/service"
    apphttp "maja/internal/transport/http"
    appws "maja/internal/transport/ws"
    "maja/internal/store"
)

func main() {
    cfg := appconfig.Load()

    var repo store.Repository
    if cfg.MySQLDSN != "" {
        openedRepo, err := store.OpenMySQL(cfg.MySQLDSN)
        if err == nil {
            repo = openedRepo
        }
    }

    sessions := service.NewSessionService()
    roomHub := appws.NewHub()
    roomService := service.NewRoomService(sessions, repo, roomHub)
    roomSocketHandler := appws.NewHandler(roomService, sessions, roomHub)
    router := apphttp.NewRouter(&apphttp.Dependencies{
        RoomService:       roomService,
        RoomSocketHandler: roomSocketHandler.Handle,
    })
    _ = router.Run(cfg.Port)
}
