package main

import (
	"errors"
	"fmt"
	"strings"
)

func cpf(cpf string) {
	for _, r := range cpf {
		fmt.Println(string(r))
	}
}

func validate(cpf string) (string, error) {
	formatError := errors.New("invalid format")
	if len(cpf) != 14 {
		return "", formatError
	}
// switch case in order to get it all together an allow just number CPFs
	}
	c1 := strings.ReplaceAll(cpf, ".", "")
	c2 := strings.ReplaceAll(c1, "-", "")

	if len(c2) != 11 {
		return "", formatError
	}

	return c2, nil
}
