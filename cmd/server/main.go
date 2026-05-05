package main

import (
    appconfig "maja/internal/config"
    apphttp "maja/internal/transport/http"
)

func main() {
    cfg := appconfig.Load()
    router := apphttp.NewRouter(nil)
    _ = router.Run(cfg.Port)
}
