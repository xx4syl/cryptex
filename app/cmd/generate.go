package cmd

import (
	"fmt"
	"os"

	pwgen "github.com/xx4syl/pwgen/pkg"
)

func Generate(args []string) {
	if err := parseFlags(args); err != nil {
		fatal(err)
	}

	r, err := openAndSaveBackup(cryptexFile)
	if err != nil {
		fatal(err)
	}

	if genCharSet != "" {
		if cs, err := pwgen.CharSetFromModifier(genCharSet); err != nil {
			fatal(err)
		} else {
			pwgen.SetCharSet(cs)
		}
	}

	value, err := pwgen.GeneratePassword(genLen)
	if err != nil {
		fatal(err)
	}

	password, err := getPassword(false)
	if err != nil {
		fatal(err)
	}

	c, err := decode(r, password)
	if err != nil {
		fatal(err)
	}

	key, err := getKey()
	if err != nil {
		fatal(err)
	}

	c.Store(key, value)

	file, err := os.Create(cryptexFile)
	if err != nil {
		fatal(err)
	}
	defer file.Close()

	if err := c.Encode(file, password); err != nil {
		fatal(err)
	}

	fmt.Printf("generated: %s\n", yellowColor.Sprint(value))
}
