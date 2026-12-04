package config

import (
	"errors"
	"os"
	"strconv"
)

func Load() (int, error) {
	port, ok := os.LookupEnv("PORT")
	if !ok {
		return 8080, nil
	}
	intport, err := strconv.Atoi(port)
	if err != nil {
		return 0, err
	}
	if intport > 0 && intport < 65536 {
		return intport, nil
	}
	return 0, errors.New("PORT 1 ile 65535 arasında olmalıdır")

}
