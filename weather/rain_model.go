package weather

type RainType int
const (
	RainTypeNone RainType = iota
	RainTypeRainy
	RainTypeSleet
	RainTypeSnowy
	RainTypeShower
	RainTypeDrizzle
	RainTypeDrizzleSnow
	RainTypeSnowFlurry
)

type Rain struct {
	RainType
	Precipitation float64
}

func (r RainType) String() string {
  switch r {
  case RainTypeNone:
    return "없음"
  case RainTypeRainy:
    return "비"
  case RainTypeSleet:
    return "진눈깨비"
  case RainTypeSnowy:
    return "눈"
  case RainTypeShower:
    return "소나기"
  case RainTypeDrizzle:
    return "빗방울"
  case RainTypeDrizzleSnow:
    return "빗방울눈날림"
  case RainTypeSnowFlurry:
    return "눈날림"
  default:
    return "알 수 없음"
  }
}
