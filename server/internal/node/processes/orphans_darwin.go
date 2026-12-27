package processes

const firstProcess = 1

type orphans struct {
	since  int64
	looked map[int]int64
}

func (o *orphans) of(mark string, processes []member) []member {
	if mark == "" {
		return nil
	}
	var found []member
	looked := map[int]int64{}
	for _, process := range processes {
		if process.parent != firstProcess || process.started < o.since {
			continue
		}
		if o.looked[process.id] != process.started {
			told, err := readMark(process.id)
			if err != nil {
				continue
			}
			if told == mark {
				found = append(found, process)
			}
		}
		looked[process.id] = process.started
	}
	o.looked = looked
	return found
}
