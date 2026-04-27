package health

type Service struct {
	version     string
	environment string
}

func NewService(version, environment string) *Service {
	return &Service{
		version:     version,
		environment: environment,
	}
}

func (s *Service) Check() Status {
	return Status{
		Status:      "OK",
		Environment: s.environment,
		Version:     s.version,
	}
}
