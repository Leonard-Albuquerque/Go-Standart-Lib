package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	// Importe o pacote model
	"go-rest-api/internal/model"
)

// TaskHandler é a função principal que roteia requisições para /tasks/
func TaskHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodGet:
		if r.URL.Path == "/tasks/" || r.URL.Path == "/tasks" {
			listTasks(w, r)
			return
		}
		getTaskByID(w, r)
	case http.MethodPost:
		createTask(w, r)
	default:
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
	}
}

// Implementação do GET /tasks
func listTasks(w http.ResponseWriter, r *http.Request) {
	if err := json.NewEncoder(w).Encode(model.Tasks); err != nil {
		http.Error(w, "Erro ao serializar JSON", http.StatusInternalServerError)
	}
}

// Implementação do GET /tasks/{id}
func getTaskByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Path[len("/tasks/"):]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	for _, task := range model.Tasks {
		if task.ID == id {
			if err := json.NewEncoder(w).Encode(task); err != nil {
				http.Error(w, "Erro ao serializar JSON", http.StatusInternalServerError)
			}
			return
		}
	}
	http.Error(w, "Tarefa não encontrada", http.StatusNotFound)
}

// Implementação do POST /tasks
func createTask(w http.ResponseWriter, r *http.Request) {
	var newTask model.Task

	if err := json.NewDecoder(r.Body).Decode(&newTask); err != nil {
		http.Error(w, "JSON inválido: "+err.Error(), http.StatusBadRequest)
		return
	}

	if newTask.Title == "" {
		http.Error(w, "O campo 'title' é obrigatório", http.StatusBadRequest)
		return
	}

	newTask.ID = model.NextID
	model.NextID++
	newTask.Completed = false
	model.Tasks = append(model.Tasks, newTask)

	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(newTask); err != nil {
		http.Error(w, "Erro ao serializar JSON", http.StatusInternalServerError)
	}
}
