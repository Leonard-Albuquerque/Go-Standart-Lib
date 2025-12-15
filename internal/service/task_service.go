package service

import (
	"go-rest-api/internal/model"
	"go-rest-api/internal/repository"
)

// TaskService é a interface que define as operações de negócio
type TaskService interface {
	GetAllTasks() []model.Task
	GetTaskByID(id int) (model.Task, bool)
	CreateNewTask(task model.Task) (model.Task, error)
	// Futuramente: CompleteTask(id)
}

// taskService é a implementação que armazena a dependência do repositório
type taskService struct {
	repo repository.TaskRepository // Dependência
}

// NewTaskService cria e injeta a dependência do repositório
func NewTaskService(r repository.TaskRepository) *taskService {
	return &taskService{repo: r}
}

// Implementação dos métodos da interface:

func (s *taskService) GetAllTasks() []model.Task {
	return s.repo.FindAll()
}

func (s *taskService) GetTaskByID(id int) (model.Task, bool) {
	return s.repo.FindByID(id)
}

func (s *taskService) CreateNewTask(task model.Task) (model.Task, error) {
	// 💡 Lógica de Negócio: Por exemplo, validar se o título é longo o suficiente
	if len(task.Title) < 3 {
		// Você poderia retornar um erro de negócio aqui,
		// mas vamos simplificar a validação para o Handler.
	}

	// Configura valores padrão que a lógica de negócio define
	task.Completed = false

	// Chama o repositório para salvar os dados
	createdTask := s.repo.Save(task)
	return createdTask, nil // Retorna a tarefa com o ID gerado
}
