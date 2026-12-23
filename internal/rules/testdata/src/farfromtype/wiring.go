package farfromtype

func newService() *Service { // want "constructor or method away from its type"
	return &Service{}
}
