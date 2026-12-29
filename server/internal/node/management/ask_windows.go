package management

import (
	"fmt"
	"sync"

	"github.com/yusufpapurcu/wmi"
)

type Service struct {
	mutex    sync.Mutex
	services *wmi.SWbemServices
}

func (s *Service) Ask(question string, answer any) error {
	services, err := s.connect()
	if err != nil {
		return err
	}
	if err := services.Query(question, answer); err != nil {
		return fmt.Errorf("ask the management of Windows: %w", err)
	}
	return nil
}

func (s *Service) connect() (*wmi.SWbemServices, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.services == nil {
		services, err := wmi.InitializeSWbemServices(&wmi.Client{})
		if err != nil {
			return nil, fmt.Errorf("connect to the management of Windows: %w", err)
		}
		s.services = services
	}
	return s.services, nil
}
