package task

type Repository interface {
	Create(t Task) (Task, error)
	Get(id int) (Task, error)
	List() ([]Task, error)
	Update(t Task) error
	Delete(id int) error
}
