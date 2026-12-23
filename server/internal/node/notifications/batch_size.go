package notifications

const trustAfter = 8

type batchSize struct {
	next    int
	limit   int
	arrived int
	inARow  int
}

func newBatchSize() *batchSize {
	return &batchSize{next: mostInBatch, limit: mostInBatch}
}

func (s *batchSize) worked(count int) {
	s.arrived = count
	s.inARow++
	if s.inARow == trustAfter {
		s.inARow = 0
		s.limit = min(s.limit*2, mostInBatch)
	}
	s.next = min(s.next*2, s.limit)
}

func (s *batchSize) wasTooLarge(count int) {
	if s.arrived > 0 && s.arrived < count {
		s.limit, s.next = s.arrived, s.arrived
	} else {
		s.takeApart(count)
	}
	s.arrived, s.inARow = 0, 0
}

func (s *batchSize) takeApart(count int) {
	s.next = max(count/2, 1)
}
