package model

// Task representa o modelo de dados de uma tarefa.
type Task struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

// Simulação de "banco de dados" (a ser movido futuramente para uma camada de serviço/repository)
var Tasks = []Task{
	{ID: 1, Title: "Aprender Go", Completed: false},
	{ID: 2, Title: "Criar API Standard Lib", Completed: true},
}

var NextID = 3
