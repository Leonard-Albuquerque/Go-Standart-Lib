package main

import (
	"fmt"
	"log"
	"net/http"

	"go-rest-api/internal/handler"
)

//Vai pra model
//type Task struct {
//	ID        int    `json:"id"`
//	Title     string `json:"title"`
//	Completed bool   `json:"completed"`
//}
//
//// Armazenamento em memória (simulando um banco de dados)
//var tasks = []Task{
//	{ID: 1, Title: "Task 1", Completed: false},
//	{ID: 2, Title: "Task 2", Completed: true},
//}
//
//var nextID = 3

//Vai para o Handler
//func taskHandler(w http.ResponseWriter, r *http.Request) {
//	w.Header().Set("Content-Type", "application/json; charset=utf-8")
//
//	switch r.Method {
//	case http.MethodGet:
//		// Se o caminho for exatamente /tasks, lista todos
//		if r.URL.Path == "/tasks" {
//			listTasks(w, r)
//			return
//		}
//		getTaskById(w, r)
//	case http.MethodPost:
//		createTask(w, r)
//	default:
//		w.Header().Set("Allow", "GET, POST")
//		http.Error(w, "Metodo não permitido", http.StatusMethodNotAllowed)
//	}
//
//}
//
//func rootHandler(w http.ResponseWriter, r *http.Request) {
//	w.WriteHeader(http.StatusOK)
//	fmt.Fprint(w, "Api de tarefas Iniciada.")
//}
//
//func listTasks(w http.ResponseWriter, r *http.Request) {
//	// Codifica a slice 'tasks' em JSON e escreve diretamente no ResponseWriter
//	if err := json.NewEncoder(w).Encode(tasks); err != nil {
//		http.Error(w, err.Error(), http.StatusInternalServerError)
//	}
//	// O status 200 OK é o padrão, então não precisamos chamá-lo explicitamente.
//}
//
//func getTaskById(w http.ResponseWriter, r *http.Request) {
//	// 1. Extrair o ID do Path (ex: "/tasks/1" -> "1")
//	// O URL.Path é "/tasks/ID". Vamos remover "/tasks/" para obter o ID.
//	idStr := r.URL.Path[len("/tasks/"):]
//
//	id, err := strconv.Atoi(idStr)
//	if err != nil {
//		http.Error(w, "Id invalido", http.StatusBadRequest)
//	}
//
//	for _, task := range tasks {
//		if task.ID == id {
//			if err := json.NewEncoder(w).Encode(task); err != nil {
//				http.Error(w, "Erro ao serializar o json", http.StatusInternalServerError)
//			}
//			return
//		}
//	}
//	http.Error(w, "Id invalido", http.StatusNotFound)
//}
//
//// C. CRIAR NOVA TAREFA (POST /tasks)
//func createTask(w http.ResponseWriter, r *http.Request) {
//	var newTask Task
//
//	// 1. Decodificar (Desserializar) o JSON do corpo da requisição
//	// O json.NewDecoder lê do corpo (r.Body) e armazena na variável &newTask
//	err := json.NewDecoder(r.Body).Decode(&newTask)
//	if err != nil {
//		// Se o JSON estiver malformado, retorna 400 Bad Request
//		http.Error(w, "JSON inválido: "+err.Error(), http.StatusBadRequest)
//		return
//	}
//
//	// 2. Validar o dado (opcional, mas recomendado)
//	if newTask.Title == "" {
//		http.Error(w, "O campo 'title' é obrigatório", http.StatusBadRequest)
//		return
//	}
//
//	// 3. Atribuir o próximo ID e adicionar à lista
//	newTask.ID = nextID
//	nextID++
//	newTask.Completed = false // Garante que a tarefa nova não está completa
//	tasks = append(tasks, newTask)
//
//	// 4. Responder com Status 201 Created e a nova tarefa
//	w.WriteHeader(http.StatusCreated)
//	if err := json.NewEncoder(w).Encode(newTask); err != nil {
//		http.Error(w, "Erro ao serializar JSON", http.StatusInternalServerError)
//	}
//}

func rootHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "API de Tarefas iniciada. Use o endpoint /tasks.")
}

func main() {
	http.HandleFunc("/tasks", handler.TaskHandler)
	http.HandleFunc("/tasks/", handler.TaskHandler)
	http.HandleFunc("/", rootHandler)

	port := ":8080"
	log.Printf("Serving on port %s", port)

	err := http.ListenAndServe(port, nil)
	if err != nil {
		log.Fatalf("Erro ao  iniciar servidor: %v", err)
	}
}
