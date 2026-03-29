package obs

import (
	"fmt"
	"time"

	"github.com/andreykaipov/goobs"
	"github.com/andreykaipov/goobs/api/requests/general"
)

type Instance struct {
	client    *goobs.Client
	statsChan chan<- *general.GetStatsResponse
	name      string
}

func NewInstance(name string, host string, password string, statsChan chan<- *general.GetStatsResponse) (*Instance, error) {
	c, err := goobs.New(host, goobs.WithPassword(password))
	if err != nil {
		return nil, fmt.Errorf("could not create obs client: %w", err)
	}
	i := &Instance{
		client: c,
		name:   name,
	}
	i.reportLoop(statsChan)
	return i, nil
}

func (i *Instance) reportLoop(c chan<- *general.GetStatsResponse) {
	for {
		ticker := time.NewTicker(time.Second)
		select {
		case <-ticker.C:
			stats, err := i.client.General.GetStats()
			if err != nil {
				fmt.Printf("failed to  poll for stats")
			}

			c <- stats
		}
	}
}
