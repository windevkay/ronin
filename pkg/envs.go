package pkg

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

func ReadEnvInt(name string) (int, error) {
	var val int

	v, present := os.LookupEnv(name)
	if !present {
		return val, fmt.Errorf("unable to find env var: %s", name)
	}

	val, err := strconv.Atoi(v)
	if err != nil {
		return val, errors.Join(err, fmt.Errorf("unable to parse env var value: %s", name))
	}

	return val, nil
}
