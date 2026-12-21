package teacher

type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) CreateStudent() string {
	return "create student: not implemented yet"
}

func (s *Service) CreateRoutine() string {
	return "create routine: not implemented yet"
}

func (s *Service) CreateExercise() string {
	return "create exercise: not implemented yet"
}

func (s *Service) AssignExerciseToRoutine() string {
	return "assign exercise to routine: not implemented yet"
}

func (s *Service) AssignRoutineToStudent() string {
	return "assign routine to student: not implemented yet"
}
