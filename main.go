package main

import (
	"fmt"
	"os"
	"time"

	"github.com/andreykaipov/goobs/api/requests/general"
	"github.com/sirsquidness/obs-dashboard/config"
	"github.com/sirsquidness/obs-dashboard/influxsink"
	"github.com/sirsquidness/obs-dashboard/obs"
)

func main() {

	if err := mainE(); err != nil {
		fmt.Printf("Aborted because: ", err)
		os.Exit(1)
	}
}

func mainE() error {
	cfg, err := config.ReadConfig("config.example.yaml")
	if err != nil {
		return err
	}

	for _, instance := range cfg.Instances {

		sinkChan := make(chan *general.GetStatsResponse)
		go influxsink.Sink(
			cfg.Influx.Address,
			cfg.Influx.Token,
			cfg.Influx.Org,
			cfg.Influx.Bucket,
			instance.Name,
			sinkChan,
		)
		_, err := obs.NewInstance(instance.Name, instance.Address, instance.Password, sinkChan)
		if err != nil {
			fmt.Printf("could not start instance %s because %s", instance.Name, err)
		}
	}

	// TODO: context/waitgroup
	time.Sleep(time.Minute)
	return nil
}
