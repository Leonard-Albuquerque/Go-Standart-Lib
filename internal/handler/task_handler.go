package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"go-rest-api/internal/model"
	"go-rest-api/internal/service" // Importe o pacote Service
)

// TaskHandler struct armazena a dependência do serviço
type TaskHandler struct {
	svc service.TaskService // Dependência
}

// NewTaskHandler cria e injeta a dependência do serviço
func NewTaskHandler(s service.TaskService) *TaskHandler {
	return &TaskHandler{svc: s}
}

// ServeHTTP faz o roteamento dentro do Handler (Implementa a interface http.Handler)
func (h *TaskHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodGet:
		// Se o path for /tasks/ ou /tasks, chama a lista
		if r.URL.Path == "/tasks/" || r.URL.Path == "/tasks" {
			h.listTasks(w, r)
			return
		}
		h.getTaskByID(w, r)
	case http.MethodPost:
		h.createTask(w, r)
	default:
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
	}
}

// listTasks agora chama o Serviço
func (h *TaskHandler) listTasks(w http.ResponseWriter, r *http.Request) {
	tasks := h.svc.GetAllTasks() // Chama o serviço!
	if err := json.NewEncoder(w).Encode(tasks); err != nil {
		http.Error(w, "Erro ao serializar JSON", http.StatusInternalServerError)
	}
}

// getTaskByID agora chama o Serviço
func (h *TaskHandler) getTaskByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Path[len("/tasks/"):]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	task, found := h.svc.GetTaskByID(id) // Chama o serviço!
	if !found {
		http.Error(w, "Tarefa não encontrada", http.StatusNotFound)
		return
	}

	if err := json.NewEncoder(w).Encode(task); err != nil {
		http.Error(w, "Erro ao serializar JSON", http.StatusInternalServerError)
	}
}

// createTask agora chama o Serviço
func (h *TaskHandler) createTask(w http.ResponseWriter, r *http.Request) {
	var newTask model.Task

	if err := json.NewDecoder(r.Body).Decode(&newTask); err != nil {
		http.Error(w, "JSON inválido: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Validação de Handler (input validation)
	if newTask.Title == "" {
		http.Error(w, "O campo 'title' é obrigatório", http.StatusBadRequest)
		return
	}

	createdTask, err := h.svc.CreateNewTask(newTask) // Chama o serviço!
	if err != nil {
		// Se o serviço retornar um erro de negócio
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(createdTask); err != nil {
		http.Error(w, "Erro ao serializar JSON", http.StatusInternalServerError)
	}
}
