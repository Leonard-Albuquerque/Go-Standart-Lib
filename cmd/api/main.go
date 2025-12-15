package main

import (
	"fmt"
	"log"
	"net/http"

	"go-rest-api/internal/handler"
	"go-rest-api/internal/repository"
	"go-rest-api/internal/service"
)

func rootHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "API de Tarefas iniciada (3-Camadas). Use o endpoint /tasks.")
}

func main() {
	// --- Configuração da Injeção de Dependência (Composição) ---

	// 1. Inicializa o Repositório (Camada de Dados)
	taskRepo := repository.NewInMemoryRepository()

	// 2. Inicializa o Serviço, INJETANDO o Repositório
	taskService := service.NewTaskService(taskRepo)

	// 3. Inicializa o Handler, INJETANDO o Serviço
	taskHandler := handler.NewTaskHandler(taskService)

	// --- Roteamento ---
	// Usamos o método .ServeHTTP do struct TaskHandler,
	// então ele pode ser registrado diretamente.
	http.Handle("/tasks/", taskHandler)
	http.Handle("/tasks", taskHandler)

	http.HandleFunc("/", rootHandler)

	port := ":8080"
	log.Printf("🔥 Servidor iniciado em http://localhost%s", port)

	err := http.ListenAndServe(port, nil)
	if err != nil {
		log.Fatalf("Erro ao iniciar o servidor: %v", err)
	}
}
