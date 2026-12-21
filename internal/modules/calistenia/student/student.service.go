package student

type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) GetRoutines() string {
	return "get routines: not implemented yet"
}
