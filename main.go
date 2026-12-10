package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
)

func main() {
	inFile := flag.String("p", "script.ps1", "path to PowerShell script file (*.ps1)")
	flag.Parse()

	script, err := os.Open(*inFile)
	if err != nil {
		log.Fatalln(err)
	}
	defer script.Close()

	fileInfo, err := script.Stat()
	if err != nil {
		log.Println(err)
	}
	totalBytes := fileInfo.Size()
	fmt.Printf("Total file size: %v", float64(totalBytes)/1024)

	scanner := bufio.NewScanner(script)
	scanner.Split(bufio.ScanRunes)
	charCounts := 0
	for scanner.Scan() {
		charCounts++
		fmt.Printf("\rReading characters: %d chars", charCounts)
	}
	if err := scanner.Err(); err != nil {
		log.Fatalln(err)
	}
	fmt.Println("\ndone")
}
