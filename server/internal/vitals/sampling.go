package vitals

import (
	"context"
	"math"
	"sync"
	"time"

	"tailscale.com/tstime"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	freshFor      = time.Second
	longestMean   = 2 * time.Minute
	wholePercent  = 100
	tenthsInOne   = 10
	millisInOne   = 1000
	wholeComputer = float64(wholePercent)
)

type asker func(ctx context.Context) (nodelink.Vitals, error)

type computer struct {
	mutex  sync.Mutex
	told   *nodelink.Vitals
	latest *ComputerVitals
}

func (c *computer) read(ctx context.Context, ask asker, now func() time.Time) (ComputerVitals, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if c.latest != nil && now().Sub(c.latest.MeasuredAt).Abs() < freshFor {
		return *c.latest, nil
	}
	told, err := ask(ctx)
	if err != nil {
		return ComputerVitals{}, err
	}
	before := c.told
	if before == nil || !canCompare(*before, told) {
		first := told
		if !tstime.Sleep(ctx, freshFor) {
			return ComputerVitals{}, ctx.Err()
		}
		if told, err = ask(ctx); err != nil {
			return ComputerVitals{}, err
		}
		before = &first
	}
	read := between(*before, told)
	read.MeasuredAt = now().UTC()
	c.told, c.latest = &told, &read
	return read, nil
}

func canCompare(before, after nodelink.Vitals) bool {
	passed := time.Duration(after.AtMillis-before.AtMillis) * time.Millisecond
	return before.CountedSince.Equal(after.CountedSince) && passed > 0 && passed <= longestMean
}

func between(before, after nodelink.Vitals) ComputerVitals {
	read := ComputerVitals{}
	if after.UptimeSeconds > 0 {
		read.UptimeSeconds = &after.UptimeSeconds
	}
	if after.Memory != nil {
		read.Memory = &MemoryVitals{UsedBytes: after.Memory.UsedBytes, TotalBytes: after.Memory.TotalBytes}
	}
	if warm := after.Temperature; warm != nil {
		read.Temperature = &TemperatureVitals{Celsius: tenths(warm.Celsius)}
		if warm.LimitCelsius > 0 {
			read.Temperature.LimitCelsius = &warm.LimitCelsius
		}
	}
	read.Graphics = graphicsOf(after.Graphics)
	if !canCompare(before, after) {
		return read
	}
	millis := after.AtMillis - before.AtMillis
	read.Seconds = float64(millis) / millisInOne
	if before.Processor != nil && after.Processor != nil {
		busy := after.Processor.BusyMillis - before.Processor.BusyMillis
		rested := after.Processor.RestedMillis - before.Processor.RestedMillis
		if busy >= 0 && rested >= 0 && busy+rested > 0 {
			share := wholeComputer * float64(busy) / float64(busy+rested)
			read.Processor = &ProcessorVitals{Count: after.Processor.Count, Percent: tenths(share)}
		}
	}
	if before.Network != nil && after.Network != nil {
		read.Network = &NetworkVitals{
			ReceivedPerSecond: perSecond(after.Network.ReceivedBytes-before.Network.ReceivedBytes, millis),
			SentPerSecond:     perSecond(after.Network.SentBytes-before.Network.SentBytes, millis),
		}
	}
	return read
}

func perSecond(bytes, millis int64) int64 {
	return int64(math.Round(float64(max(0, bytes)) * millisInOne / float64(millis)))
}

func tenths(value float64) float64 {
	return math.Round(value*tenthsInOne) / tenthsInOne
}
