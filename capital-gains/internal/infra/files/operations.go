package files

import (
	"bufio"
	"capital-gains/internal/domain/stocks"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"strings"
)

func ReadJSON(pathFile string) ([][]stocks.Entry, error) {
	jsonFile, err := os.Open(pathFile)
	if err != nil {
		return nil, err
	}
	defer jsonFile.Close()

	byteValueJSON, err := ioutil.ReadAll(jsonFile)
	if err != nil {
		return nil, err
	}
	entries := make([][]stocks.Entry, 0)
	err = json.Unmarshal(byteValueJSON, &entries)
	if err != nil {
		return nil, err
	}
	return entries, nil
}

func ReadLine(pathFile string) ([][]stocks.Entry, error) {
	file, err := os.Open(pathFile)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	entries := make([][]stocks.Entry, 0)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var e []stocks.Entry
		err = json.Unmarshal([]byte(scanner.Text()), &e)
		if err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}

	return entries, nil
}

func Write(pathFile string, rates [][]stocks.Rate) error {
	byteValueJSON, err := json.Marshal(rates)
	if err != nil {
		fmt.Println(err)
	}

	err = ioutil.WriteFile(pathFile, byteValueJSON, 0644)
	if err != nil {
		fmt.Println(err)
	}

	return nil
}

func GenerateProcessedName(pathFiles string) string {
	a := pathFiles[strings.LastIndex(pathFiles, "/")+1:]
	n := strings.Split(a, ".")
	return fmt.Sprintf("%s-processed.%s", n[0], n[1])
}
