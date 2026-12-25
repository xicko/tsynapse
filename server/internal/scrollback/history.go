package scrollback

const Size = 256 << 10

type Replay struct {
	Bytes    int
	Complete bool
	Modes    string
	Skipped  int64
}

type History struct {
	kept   []byte
	end    int64
	next   int64
	seen   int64
	before modes
}

func (h *History) start() int64 {
	return h.end - int64(len(h.kept))
}

func (h *History) newest() int64 {
	return max(h.start(), h.end-Size)
}

func (h *History) End() int64 {
	return h.end
}

func (h *History) Next() int64 {
	return h.next
}

func (h *History) Seen() int64 {
	return h.seen
}

func (h *History) Unread() int {
	return int(h.end - h.next)
}

func (h *History) Append(output []byte) {
	h.kept = append(h.kept, output...)
	h.end += int64(len(output))
	h.trim()
}

func (h *History) Peek(buffer []byte) int {
	return copy(buffer, h.kept[h.next-h.start():])
}

func (h *History) Advance(count int) {
	h.next += int64(count)
	h.trim()
}

func (h *History) MarkSeen() {
	h.seen = max(h.seen, h.next)
}

func (h *History) Skip() bool {
	if h.next >= h.newest() {
		return false
	}
	h.next = h.newest()
	h.trim()
	return true
}

func (h *History) MoveTo(position int64) bool {
	if position < h.start() || position > h.end {
		h.next = h.newest()
		return false
	}
	h.next = position
	return true
}

func (h *History) Shift(by, seen int64) {
	h.end += by
	h.next += by
	h.seen = by + seen
}

func (h *History) Modes() string {
	modes := h.before.clone()
	skipped := h.next - h.start()
	modes.follow(h.kept[:skipped])
	h.next += int64(modes.finish(h.kept[skipped:]))
	return modes.String()
}

func (h *History) Rewind() Replay {
	h.next = min(h.next, h.newest())
	modes := h.Modes()
	return Replay{
		Bytes:    int(max(0, h.seen-h.next)),
		Complete: h.next == 0,
		Modes:    modes,
		Skipped:  max(0, h.next-h.seen),
	}
}

func (h *History) RestartAt(position, seen int64, before string) {
	*h = History{end: position, next: position, seen: seen}
	h.before.follow([]byte(before))
}

func (h *History) trim() {
	surplus := min(h.next, h.end-Size) - h.start()
	if surplus >= Size {
		h.before.follow(h.kept[:surplus])
		h.kept = append(h.kept[:0], h.kept[surplus:]...)
	}
}
