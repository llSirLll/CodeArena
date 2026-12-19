package main

import (
	"codearena/database"
	"codearena/handlers"
	"codearena/models"
	"context"
	"embed"
	"html/template"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"
)

//go:embed templates/*.html static/style.css
var files embed.FS

func main() {
	db, err := database.Open()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	views := template.Must(template.New("").Funcs(template.FuncMap{"rank": models.Rank}).ParseFS(files, "templates/*.html"))
	app := handlers.App{DB: db, Views: views}
	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.FileServerFS(files))
	app.Routes(mux)
	server := http.Server{Addr: "127.0.0.1:18089", Handler: http.NewCrossOriginProtection().Handler(mux), ReadTimeout: 15 * time.Second, WriteTimeout: 20 * time.Second, IdleTimeout: 60 * time.Second}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	go func() {
		log.Println("CodeArena   http://127.0.0.1:18089")
		if err := server.ListenAndServe(); err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Println(err)
	}
}
