package repository

import (
	"ai-task-manager/internal/database"
	"ai-task-manager/internal/models"

	"gorm.io/gorm"
)

type TaskRepository struct {
	db *gorm.DB
}

func NewTaskRepository() *TaskRepository {
	return &TaskRepository{db: database.DB}
}

func (r *TaskRepository) CreateTask(task *models.Task) error {
	return r.db.Create(task).Error
}

func (r *TaskRepository) GetTasksByUserID(userID string, page, limit int) ([]models.Task, error) {
	var tasks []models.Task
	offset := (page - 1) * limit
	if err := r.db.Where("user_id = ?", userID).Offset(offset).Limit(limit).Find(&tasks).Error; err != nil {
		return nil, err
	}
	return tasks, nil
}

func (r *TaskRepository) GetTaskByID(id string, userID string) (*models.Task, error) {
	var task models.Task
	if err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&task).Error; err != nil {
		return nil, err
	}
	return &task, nil
}

func (r *TaskRepository) UpdateTask(task *models.Task) error {
	return r.db.Save(task).Error
}

func (r *TaskRepository) DeleteTask(id string, userID string) error {
	return r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&models.Task{}).Error
}

func (r *TaskRepository) SearchTasks(userID string, filters models.TaskFilters) ([]models.Task, error) {
	var tasks []models.Task
	query := r.db.Where("user_id = ?", userID)

	if len(filters.Status) > 0 {
		query = query.Where("status IN (?)", filters.Status)
	}
	if len(filters.Priority) > 0 {
		query = query.Where("priority IN (?)", filters.Priority)
	}
	if filters.StartDate != nil {
		query = query.Where("due_date >= ?", filters.StartDate)
	}
	if filters.EndDate != nil {
		query = query.Where("due_date <= ?", filters.EndDate)
	}
	if filters.Keywords != "" {
		query = query.Where("title ILIKE ? OR description ILIKE ?", "%"+filters.Keywords+"%", "%"+filters.Keywords+"%")
	}

	if err := query.Find(&tasks).Error; err != nil {
		return nil, err
	}
	return tasks, nil
}
