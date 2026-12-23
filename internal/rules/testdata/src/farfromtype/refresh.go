package farfromtype

func (s Service) Refresh() {} // want "constructor or method away from its type"

func (s *Service) refreshOne() {}

func NewService() (Service, error) {
	return Service{}, nil
}

type Clock struct{}

func NewClock() Clock {
	return Clock{}
}

func newer() Service {
	return Service{}
}
