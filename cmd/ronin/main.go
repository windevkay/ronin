package ronin

import (
	"fmt"
	"net/http"
	"time"
)

type application struct {
	cfg config
}

func main() {
	app := setup()

	health := http.NewServeMux()

	health.HandleFunc("GET /status", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	router := http.NewServeMux()

	router.Handle("/health/", http.StripPrefix("/health", health))

	srv := http.Server{
		Addr:         fmt.Sprintf(":%v", app.cfg.port),
		ReadTimeout:  time.Duration(app.cfg.rTimeout) * time.Second,
		WriteTimeout: time.Duration(app.cfg.wTimeout) * time.Second,
		IdleTimeout:  time.Duration(app.cfg.iTimeout) * time.Second,
		Handler:      router,
	}

	err := srv.ListenAndServe()
	if err != nil {
		if err != http.ErrServerClosed {
			panic(err)
		}
	}
}
