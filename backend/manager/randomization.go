package manager

import (
	"hash/fnv"
	"math"
	"math/rand"
	"strconv"
)

func deterministicUnitFloat(seed uint64, scope string) float64 {
	hasher := fnv.New64a()
	_, _ = hasher.Write([]byte(strconv.FormatUint(seed, 10)))
	_, _ = hasher.Write([]byte(":"))
	_, _ = hasher.Write([]byte(scope))
	return float64(hasher.Sum64()) / float64(math.MaxUint64)
}

func deterministicFloatInRange(seed uint64, scope string, lower, upper float64) float64 {
	if lower > upper {
		lower, upper = upper, lower
	}
	return deterministicUnitFloat(seed, scope)*(upper-lower) + lower
}

func chooseIndex(length int, deterministic bool, seed uint64, scope string) int {
	if length <= 1 {
		return 0
	}
	if !deterministic {
		return rand.Intn(length)
	}
	index := int(math.Floor(deterministicUnitFloat(seed, scope) * float64(length)))
	if index >= length {
		index = length - 1
	}
	return index
}
