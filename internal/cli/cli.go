package cli

import (
	"errors"
	"strconv"
)

func ParseID(fields []string) (int, error) {
	if len(fields) < 2 {
		return 0, errors.New("enter task id")
	}
	taskID, err := strconv.Atoi(fields[1])
	if err != nil {
		return 0, errors.New("invalid id")
	}
	return taskID, nil
}
