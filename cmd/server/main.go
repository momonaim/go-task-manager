package main

import (
	"fmt"
	"go_task_manager/internal/handlers"
	"go_task_manager/internal/store"
	"html/template"
	"log"
	"net/http"
)

func main() {
	// Initialize store
	taskStore := store.NewTaskStore()

	// Initialize handler
	taskHandler := handlers.NewTaskHandler(taskStore)

	// Create router
	mux := http.NewServeMux()

	// Serve static files
	fs := http.FileServer(http.Dir("static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	// Serve HTML page (use '/' instead of 'GET /' for compatibility)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles("static/templates/index.html")
		if err != nil {
			http.Error(w, "Template not found", http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, nil)
	})

	// Task routes
	mux.HandleFunc("POST /tasks", taskHandler.CreateTask)
	mux.HandleFunc("GET /tasks", taskHandler.GetTasks)
	mux.HandleFunc("GET /tasks/{id}", taskHandler.GetTask)
	mux.HandleFunc("PUT /tasks/{id}", taskHandler.UpdateTask)
	mux.HandleFunc("DELETE /tasks/{id}", taskHandler.DeleteTask)

	// Health check
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, `{"status": "healthy"}`)
	})

	// Wrap with middleware
	// Apply JSONMiddleware only to API routes
	apiMux := http.NewServeMux()
	apiMux.HandleFunc("POST /tasks", taskHandler.CreateTask)
	apiMux.HandleFunc("GET /tasks", taskHandler.GetTasks)
	apiMux.HandleFunc("GET /tasks/{id}", taskHandler.GetTask)
	apiMux.HandleFunc("PUT /tasks/{id}", taskHandler.UpdateTask)
	apiMux.HandleFunc("DELETE /tasks/{id}", taskHandler.DeleteTask)
	apiMux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, `{"status": "healthy"}`)
	})
	apiHandler := handlers.LoggingMiddleware(handlers.JSONMiddleware(apiMux))

	// Main mux: serve static, HTML, and mount API under /api
	mainMux := http.NewServeMux()
	mainMux.Handle("/static/", http.StripPrefix("/static/", fs))
	mainMux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles("static/templates/index.html")
		if err != nil {
			http.Error(w, "Template not found", http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, nil)
	})
	// Mount API routes
	mainMux.Handle("/tasks", apiHandler)
	mainMux.Handle("/tasks/", apiHandler)
	mainMux.Handle("/health", apiHandler)

	// Start server
	port := ":8080"
	log.Printf("Server starting on http://localhost%s", port)
	log.Fatal(http.ListenAndServe(port, mainMux))
}
