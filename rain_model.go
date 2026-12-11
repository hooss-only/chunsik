package main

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
