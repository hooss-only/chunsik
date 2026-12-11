package weather

import "time"

func getBaseNow() (string, string) {
	now := time.Now()
  if now.Minute() < 40 {
    now = now.Add(-time.Hour)
  }

	base := now.Truncate(time.Hour)
	return base.Format("20060102"), base.Format("1504")
}
