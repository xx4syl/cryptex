package cmd

import (
	"bufio"
	"bytes"
	cryptex "cryptex/pkg"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path"
	"strings"

	"github.com/fatih/color"
	"golang.org/x/term"
)

const (
	useSetNew = true

	defaultIter   = 600_000
	defaultGenLen = 8

	filePrefix = "file://"
)

var (
	grayColor = color.New(color.FgWhite, color.Faint)

	redColor    = color.New(color.FgRed)
	greenColor  = color.New(color.FgGreen)
	blueColor   = color.New(color.FgBlue)
	yellowColor = color.New(color.FgYellow)
)

var (
	errPasswordsMismatch  = errors.New("passwords mismatch")
	errNoPasswordProvided = errors.New("no password provided")
)

var (
	cryptexFile   string
	inputKey      string
	inputString   string
	inputPassword string
	iter          uint
	genLen        int
	genCharSet    string
)

func parseFlags(args []string) error {
	set := flag.NewFlagSet("cryptex", flag.ExitOnError)

	set.StringVar(
		&cryptexFile,
		"f",
		".cryptex",
		"cryptex file",
	)

	set.StringVar(
		&inputKey,
		"k",
		"",
		"key",
	)

	set.StringVar(
		&inputString,
		"s",
		"",
		"string",
	)

	set.StringVar(
		&inputPassword,
		"p",
		"",
		"password",
	)

	set.UintVar(
		&iter,
		"i",
		defaultIter,
		fmt.Sprintf("iterations (max %d)", cryptex.MaxIter),
	)

	set.IntVar(
		&genLen,
		"l",
		defaultGenLen,
		"generation length",
	)

	set.StringVar(
		&genCharSet,
		"m",
		"",
		"generation charset modifier",
	)

	var config string
	set.StringVar(
		&config,
		"json",
		"",
		"use json file instead of flags",
	)

	set.Parse(args)

	if config != "" {
		return parseConfig(config)
	}

	return nil
}

func parseConfig(configPath string) error {
	file, err := os.Open(configPath)
	if err != nil {
		return err
	}
	defer file.Close()

	var flags map[string]any
	if err := json.NewDecoder(file).Decode(&flags); err != nil {
		return err
	}

	loadString := func(flag *string, name string) {
		if data, ok := flags[name]; ok {
			if data, ok := data.(string); ok {
				*flag = data
			}
		}
	}

	loadInt := func(flag *int, name string) {
		if data, ok := flags[name]; ok {
			if data, ok := data.(float64); ok {
				*flag = int(data)
			}
		}
	}

	loadUint := func(flag *uint, name string) {
		if data, ok := flags[name]; ok {
			if data, ok := data.(float64); ok {
				*flag = uint(data)
			}
		}
	}

	loadString(&cryptexFile, "file")
	loadString(&inputKey, "key")
	loadString(&inputString, "string")
	loadString(&inputPassword, "password")
	loadUint(&iter, "iterations")
	loadInt(&genLen, "generationLength")
	loadString(&genCharSet, "generationModifier")

	return nil
}

func resetFlags() {
	cryptexFile = ".cryptex"
	inputKey = ""
	inputString = ""
	inputPassword = ""
	iter = defaultIter
	genLen = defaultGenLen
	genCharSet = ""
}

func readPassword(confirm bool) (password string, err error) {
	fd := int(os.Stdin.Fd())

	state, err := term.MakeRaw(fd)
	if err != nil {
		return "", err
	}
	defer func() {
		if err != nil {
			term.Restore(fd, state)
		} else {
			err = term.Restore(fd, state)
		}
	}()

	fmt.Print("password: ")
	defer clearLine()
	passBytes, err := term.ReadPassword(fd)
	if err != nil {
		return "", err
	}

	if len(passBytes) == 0 {
		return "", errNoPasswordProvided
	}

	password = string(passBytes)

	if confirm && !strings.HasPrefix(password, filePrefix) {
		clearLine()

		fmt.Print("confirm: ")
		confirmBytes, err := term.ReadPassword(fd)
		if err != nil {
			return "", err
		}

		if password != string(confirmBytes) {
			return "", errPasswordsMismatch
		}
	}

	return password, nil
}

func readLine(prompt string) string {
	fmt.Printf("%s: ", prompt)
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	return scanner.Text()
}

func readUntilEnd(prompt string) string {
	const (
		endMark    = "\\end"
		notEndMark = "\\\\end"
	)

	fmt.Println("end line with '\\end' to enter")
	fmt.Printf("%s: ", prompt)

	scanner := bufio.NewScanner(os.Stdin)
	buf := []byte{}
	for scanner.Scan() {
		line := scanner.Bytes()
		if bytes.HasSuffix(line, []byte(endMark)) {
			if bytes.HasSuffix(line, []byte(notEndMark)) {
				line = append(line[:len(line)-len(notEndMark)], endMark...)
			} else {
				buf = append(buf, line[:len(line)-len(endMark)]...)
				break
			}
		}
		buf = append(buf, append(line, '\n')...)
	}

	return string(buf)
}

func clearLine() {
	fmt.Print("\r\x1b[K")
}

func rewrite(file *os.File) error {
	if err := file.Truncate(0); err != nil {
		return err
	}
	if _, err := file.Seek(0, 0); err != nil {
		return err
	}
	return nil
}

func getKey() (string, error) {
	var key string = inputKey
	var err error

	if key == "" {
		key = strings.TrimSpace(readLine("key"))
	}

	if strings.HasPrefix(key, filePrefix) {
		key, err = readFromFile(key)
		if err != nil {
			return "", err
		}
		greenColor.Println("key was readed from file")
	}

	if err = validateKey(key); err != nil {
		return "", err
	}

	return key, nil
}

func getString() (string, error) {
	var value string = inputString
	var err error

	if value == "" {
		value = strings.TrimSpace(readUntilEnd("string"))
	}

	if strings.HasPrefix(value, filePrefix) {
		value, err = readFromFile(value)
		if err != nil {
			return "", err
		}
		greenColor.Println("string was readed from file")
	}

	return value, nil
}

func getPassword(confirm bool) (string, error) {
	var password string = inputPassword
	var err error

	if password == "" {
		password, err = readPassword(confirm)
		if err != nil {
			return "", err
		}
	}

	if strings.HasPrefix(password, filePrefix) {
		password, err = readFromFile(password)
		if err != nil {
			return "", err
		}
		greenColor.Println("password was readed from file")
	}

	return password, nil
}

func readFromFile(input string) (string, error) {
	data, err := os.ReadFile(input[len(filePrefix):])
	return strings.TrimSpace(string(data)), err
}

func decode(r io.Reader, p string) (*cryptex.Cryptex, error) {
	c, err := cryptex.Decode(r, p)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func fatal(a any) {
	redColor.Println(a)
	os.Exit(0)
}

func fatalf(format string, a ...any) {
	redColor.Printf(format, a...)
	os.Exit(0)
}

func validateKey(key string) error {
	if key == "" {
		return errors.New("empty key")
	}

	var prev byte
	for _, ch := range []byte(key) {
		if !('a' <= ch && ch <= 'z' ||
			ch == '.' && prev != '.') {
			return errors.New("invalid key format")
		}
		prev = ch
	}

	return nil
}

func openAndSaveBackup(filepath string) (io.Reader, error) {
	rFile, err := os.Open(filepath)
	if err != nil {
		return nil, err
	}
	defer rFile.Close()

	data, err := io.ReadAll(rFile)
	if err != nil {
		return nil, err
	}

	wFile, err := os.Create(addSuffix(filepath, "backup"))
	if err != nil {
		return nil, err
	}
	defer wFile.Close()

	if _, err := wFile.Write(data); err != nil {
		return nil, err
	}

	cp := make([]byte, len(data))
	copy(cp, data)
	return bytes.NewReader(cp), nil
}

func addSuffix(p string, suffix string) string {
	dir := path.Dir(p)
	ext := path.Ext(p)
	name, _ := strings.CutSuffix(path.Base(p), ext)
	if name != "" && !strings.HasSuffix(name, "_") {
		name += "_"
	}
	return path.Join(dir, name+suffix+ext)
}

func createCryptex() (*cryptex.Cryptex, error) {
	c, err := cryptex.New(iter)
	if err != nil {
		return nil, err
	}

	return c, nil
}

func getPasswordWithRetry() (string, error) {
	for {
		password, err := getPassword(true)
		if err != nil {
			if errors.Is(err, errNoPasswordProvided) ||
				errors.Is(err, errPasswordsMismatch) {
				fmt.Printf("%v: retry: ", err)
				continue
			}
			return "", err
		}
		return password, nil
	}
}

func getNewPasswordWithRetry() (string, error) {
	/* prevent use of flag */
	recoverInputPassword := inputPassword
	defer func() { inputPassword = recoverInputPassword }()
	inputPassword = ""

	fmt.Print("new ")
	return getNewPasswordWithRetry()
}
