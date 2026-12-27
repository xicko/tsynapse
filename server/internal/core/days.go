package core

import (
	"time"

	"github.com/danielgtaylor/huma/v2"
)

type DaysInput struct {
	Days     int    `query:"days" minimum:"1" maximum:"31" default:"7" doc:"How many days, with today as the last one"`
	TimeZone string `query:"timeZone" maxLength:"64" default:"UTC" doc:"The IANA time zone in which the days begin"`
}

func (i *DaysInput) Resolve(huma.Context) []error {
	if _, err := time.LoadLocation(i.TimeZone); err != nil {
		return []error{&huma.ErrorDetail{Location: "query.timeZone", Value: i.TimeZone, Message: "this time zone is not known"}}
	}
	return nil
}

func (i *DaysInput) Began(now time.Time) ([]time.Time, error) {
	zone, err := time.LoadLocation(i.TimeZone)
	if err != nil {
		return nil, err
	}
	year, month, day := now.In(zone).Date()
	began := make([]time.Time, 0, i.Days)
	for ago := i.Days - 1; ago >= 0; ago-- {
		began = append(began, time.Date(year, month, day-ago, 0, 0, 0, 0, zone).UTC())
	}
	return began, nil
}
