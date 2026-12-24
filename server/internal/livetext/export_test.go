package livetext

func (b *Board) Kept() (blocks, bytes int) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	for _, known := range b.blocks {
		bytes += len(known.text)
	}
	return len(b.blocks), bytes
}

func AllowanceOf(kind string) (open, bytes int) {
	return allowances[kind].open, allowances[kind].bytes
}
