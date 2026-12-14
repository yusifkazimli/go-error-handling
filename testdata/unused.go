package config

import "strconv"

func unused() int {
	x, err := strconv.Atoi("qa")
	return x
}
