package agents

import "time"

func AnswerWithin(service *Service, window time.Duration) {
	service.answerWindow = window
}
