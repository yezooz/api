package helpers

import (
	"strconv"
	"time"
)

func TimeFromTimestamp(timestamp int64) time.Time {
	return time.Unix(timestamp/1000, 0)
}

func TimeFromTimestampString(timestampString string) time.Time {
	timestamp, err := strconv.ParseInt(timestampString, 10, 64)
	if err != nil {
		panic(err)
	}

	return TimeFromTimestamp(timestamp)
}
