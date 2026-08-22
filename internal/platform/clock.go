package platform

import "time"

type UTCSource func() time.Time

func (source UTCSource) Now() time.Time {
	if source == nil {
		return time.Now().UTC()
	}
	return source().UTC()
}

func SystemUTC() UTCSource {
	return func() time.Time { return time.Now() }
}

func FixedUTC(value time.Time) UTCSource {
	frozen := value.UTC()
	return func() time.Time { return frozen }
}
