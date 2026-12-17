package main

import (
	"context"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os/signal"
	"syscall"
)

// Set at build time from the pipeline run's version.
var version = "dev"

func greeting(name string) string {
	if name == "" {
		name = "there"
	}
	return "Hello, " + name + "!"
}

var page = template.Must(template.New("page").Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Pipeline demo</title>
<style>
  body { margin: 0; min-height: 100vh; display: grid; place-items: center; font-family: system-ui, sans-serif;
    background: radial-gradient(circle at 70% 20%, #3b1d6e, #0b1226 60%); color: #f8fafc; }
  main { text-align: center; }
  h1 { font-size: 64px; margin: 0 0 24px; }
  .version { display: inline-block; padding: 10px 22px; border-radius: 999px; font-size: 28px; font-weight: 700;
    background: #a855f7; color: #fff; }
</style>
</head>
<body>
<main>
  <h1>{{.Greeting}}</h1>
  <span class="version" id="version">v{{.Version}}</span>
</main>
</body>
</html>`))

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		page.Execute(w, map[string]string{"Greeting": greeting(""), "Version": version})
	})
	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "ok %s\n", version)
	})
	srv := &http.Server{Addr: ":8080"}
	// Finish in-flight requests when a deploy retires this container.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		srv.Shutdown(context.Background())
	}()
	log.Printf("pipeline-demo %s listening on :8080", version)
	if err := srv.ListenAndServe(); err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
