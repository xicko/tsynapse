package agents

import "time"

func AnswerWithin(service *Service, window time.Duration) {
	service.longestAnswer = window
}

func LetWorkFinishLater() {
	finishTimeout *= 10
}
