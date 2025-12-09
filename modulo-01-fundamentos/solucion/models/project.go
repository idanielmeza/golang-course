package models

import (
	"encoding/json"
	"errors"
)

type Project struct {
	BaseModel
	Name        string
	Description string
	OwnerID     string
	Owner       *User
	Tasks       []*Task
}

func (p *Project) Validate() error {
	if p.Name == "" {
		return errors.New("project name cannot be empty")
	}
	
	if len(p.Name) > 100 {
		return errors.New("project name cannot exceed 100 characters")
	}
	
	if p.OwnerID == "" {
		return errors.New("project must have an owner")
	}
	
	return nil
}

func (p *Project) AddTask(task *Task) error {
	if task == nil {
		return errors.New("cannot add nil task")
	}
	
	if err := task.Validate(); err != nil {
		return err
	}
	
	task.ProjectID = p.ID
	p.Tasks = append(p.Tasks, task)
	p.UpdateTimestamps()
	return nil
}

func (p *Project) RemoveTask(taskID string) error {
	for i, task := range p.Tasks {
		if task.ID == taskID {
			p.Tasks = append(p.Tasks[:i], p.Tasks[i+1:]...)
			p.UpdateTimestamps()
			return nil
		}
	}
	return errors.New("task not found in project")
}

func (p *Project) GetTasksByStatus(status TaskStatus) []*Task {
	var filteredTasks []*Task
	for _, task := range p.Tasks {
		if task.Status == status {
			filteredTasks = append(filteredTasks, task)
		}
	}
	return filteredTasks
}

func (p *Project) GetTasksByPriority(priority TaskPriority) []*Task {
	var filteredTasks []*Task
	for _, task := range p.Tasks {
		if task.Priority == priority {
			filteredTasks = append(filteredTasks, task)
		}
	}
	return filteredTasks
}

func (p *Project) ExportToJSON() ([]byte, error) {
	return json.MarshalIndent(p, "", "  ")
}

func (p *Project) CompletionRate() float64 {
	if len(p.Tasks) == 0 {
		return 0.0
	}
	
	completedCount := 0
	for _, task := range p.Tasks {
		if task.Status == StatusCompleted {
			completedCount++
		}
	}
	
	return float64(completedCount) / float64(len(p.Tasks)) * 100
}