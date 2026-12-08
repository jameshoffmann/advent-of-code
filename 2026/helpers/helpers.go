package helpers

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
)

func TxtToList(day int, sample bool) []string {
	dayStr := ""
	if day <= 9 {
		dayStr = "0" + strconv.Itoa(day)
	}
	fname := ""
	if sample {
		fname = "/sample.txt"
	} else {
		fname = "/input.txt"
	}

	path, _ := filepath.Abs("../day" + dayStr + fname)

	file, _ := os.Open(path)

	out := []string{}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		out = append(out, scanner.Text())
	}
	scanner.Err()

	return out
}
