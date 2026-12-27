package processes

type orphans struct{ since int64 }

func (*orphans) of(string, []member) []member { return nil }
