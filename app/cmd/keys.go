package cmd

import (
	"os"
)

func Keys(args []string) {
	if err := parseFlags(args); err != nil {
		fatal(err)
	}

	file, err := os.Open(cryptexFile)
	if err != nil {
		fatal(err)
	}
	defer file.Close()

	password, err := getPassword(false)
	if err != nil {
		fatal(err)
	}

	c, err := decode(file, password)
	if err != nil {
		fatal(err)
	}

	isEmpty := true
	for k := range c.Keys() {
		isEmpty = false
		yellowColor.Println(k)
	}

	if isEmpty {
		grayColor.Println("empty")
	}
}
