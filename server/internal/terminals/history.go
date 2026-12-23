package terminals

const replaySize = 256 << 10

type replay struct {
	Bytes    int    `json:"bytes"`
	Complete bool   `json:"complete"`
	Modes    string `json:"modes"`
}

type history struct {
	kept   []byte
	end    int
	next   int
	before modes
}

func (h *history) start() int {
	return h.end - len(h.kept)
}

func (h *history) unseen() int {
	return h.end - h.next
}

func (h *history) append(output []byte) {
	h.kept = append(h.kept, output...)
	h.end += len(output)
	h.trim()
}

func (h *history) peek(buffer []byte) int {
	return copy(buffer, h.kept[h.next-h.start():])
}

func (h *history) advance(count int) {
	h.next += count
	h.trim()
}

func (h *history) rewind() replay {
	seen := h.next
	h.next = min(h.next, max(h.start(), h.end-replaySize))
	modes := h.before.clone()
	skipped := h.next - h.start()
	modes.follow(h.kept[:skipped])
	rest := modes.finish(h.kept[skipped:])
	h.next += rest
	return replay{Bytes: max(0, seen-h.next), Complete: h.next == 0, Modes: modes.String()}
}

func (h *history) trim() {
	surplus := min(h.next, h.end-replaySize) - h.start()
	if surplus >= replaySize {
		h.before.follow(h.kept[:surplus])
		h.kept = append(h.kept[:0], h.kept[surplus:]...)
	}
}
