package repository

import (
	"go-rest-api/internal/model"
	"sync"
)

// O sync.RWMutex é usado para garantir segurança de concorrência em ambiente multi-thread (produção)
var (
	tasks  = model.Tasks
	nextID = model.NextID
	mu     sync.RWMutex // Mutex para proteger a variável 'tasks' de corridas de dados
)

// TaskRepository define os métodos de acesso a dados (a interface)
type TaskRepository interface {
	FindAll() []model.Task
	FindByID(id int) (model.Task, bool)
	Save(task model.Task) model.Task
	// Futuramente: Update(id, task) e Delete(id)
}

// InMemoryRepository é a implementação real da interface
type InMemoryRepository struct{}

// NewInMemoryRepository cria uma nova instância do repositório
func NewInMemoryRepository() *InMemoryRepository {
	return &InMemoryRepository{}
}

// Implementação dos métodos da interface:

func (r *InMemoryRepository) FindAll() []model.Task {
	mu.RLock() // Leitura (Read Lock)
	defer mu.RUnlock()
	return tasks
}

func (r *InMemoryRepository) FindByID(id int) (model.Task, bool) {
	mu.RLock()
	defer mu.RUnlock()
	for _, task := range tasks {
		if task.ID == id {
			return task, true
		}
	}
	return model.Task{}, false
}

func (r *InMemoryRepository) Save(task model.Task) model.Task {
	mu.Lock() // Escrita (Write Lock)
	defer mu.Unlock()

	// Se a tarefa não tem ID, é uma nova tarefa
	if task.ID == 0 {
		task.ID = nextID
		nextID++
		tasks = append(tasks, task)
		return task
	}

	// Lógica de update simplificada
	for i, t := range tasks {
		if t.ID == task.ID {
			tasks[i] = task
			return task
		}
	}

	return model.Task{} // Se tentou salvar algo com ID, mas não existe
}
