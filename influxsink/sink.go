package influxsink

import (
	"time"

	"github.com/andreykaipov/goobs/api/requests/general"
	influxdb "github.com/influxdata/influxdb-client-go/v2"
)

func Sink(address string, token string, org string, bucket string, name string, stats chan *general.GetStatsResponse) error {

	c := influxdb.NewClient(address, token)
	w := c.WriteAPI(org, bucket)

	tags := map[string]string{
		"name": name,
	}

	for {
		stat := <-stats
		point := influxdb.NewPoint("stats", tags, map[string]interface{}{
			"activefps":              stat.ActiveFps,
			"availablediskspace":     stat.AvailableDiskSpace,
			"averageframerendertime": stat.AverageFrameRenderTime,
			"cpuusage":               stat.CpuUsage,
			"memoryusage":            stat.MemoryUsage,
			"outputskippedframes":    stat.OutputSkippedFrames,

			"outputtotalframes":   stat.OutputTotalFrames,
			"renderskippedframes": stat.RenderSkippedFrames,
			"rendertotalframes":   stat.RenderTotalFrames,

			"websocketincomingmessages": stat.WebSocketSessionIncomingMessages,

			"websocketsesionoutgoingmessages": stat.WebSocketSessionOutgoingMessages,
		}, time.Now())
		w.WritePoint(point)
	}

}
