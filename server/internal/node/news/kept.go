package news

import "context"

type knownPage struct {
	page[notification]
	Known string   `json:"known"`
	Order []string `json:"order"`
}

func (k knownPage) after(before knownPage) (knownPage, bool) {
	if k.Order == nil {
		return k, true
	}
	found := map[string]notification{}
	for _, item := range before.Items {
		found[item.ID] = item
	}
	for _, item := range k.Items {
		found[item.ID] = item
	}
	k.Items = make(items[notification], 0, len(k.Order))
	for _, id := range k.Order {
		item, isKnown := found[id]
		if !isKnown {
			return knownPage{}, false
		}
		k.Items = append(k.Items, item)
	}
	k.Order = nil
	return k, true
}

func newestNotifications(hub hub) func(context.Context) (page[notification], error) {
	var last knownPage
	ask := func(ctx context.Context, known string) (answered knownPage, err error) {
		query := newestItems()
		if known != "" {
			query.Set("known", known)
		}
		err = hub.Read(ctx, "/notifications", query, &answered)
		return answered, err
	}
	return func(ctx context.Context) (page[notification], error) {
		answered, err := ask(ctx, last.Known)
		if err != nil {
			return page[notification]{}, err
		}
		whole, isWhole := answered.after(last)
		if !isWhole {
			if whole, err = ask(ctx, ""); err != nil {
				return page[notification]{}, err
			}
		}
		last = whole
		return last.page, nil
	}
}
