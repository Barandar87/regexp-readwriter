package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
)

func main() {

	//specifying the name of the file we want to read.
	//it may be changed at any time here.
	sourceFilename := "./input.txt"

	//specifying the name of the file, to which we want to write.
	//it may be changed at any time here.
	targetFilename := "./output.txt"

	//using os.Open to open the previously specified file in read-only mode
	//and create a File object for scanning
	inputFile, err := os.Open(sourceFilename)
	if err != nil {
		log.Fatalf("Failed to open file because of %v.", err)
	}

	//passing os.File to bufio.NewScanner() that returns a Scanner object
	scanner := bufio.NewScanner(inputFile)

	//bufio.ScanLines is used on scanner object as an input to split function to return lines of text
	//then scanner.Scan() iterates over the scanner object
	//and the Scanner.Text method fills the precreated array of strings
	scanner.Split(bufio.ScanLines)
	var sourceText []string

	for scanner.Scan() {
		sourceText = append(sourceText, scanner.Text())
	}

	//The os.File.Close method is called
	// on the os.File object to close our file
	//and free up resources
	inputFile.Close()

	//currently, the program iterates in a loop through our text
	//and displays each of the array values
	for _, each_ln := range sourceText {
		fmt.Println(each_ln)
	}

	//here we check if our calculator has anything to work with
	//if not, we warn the user and exit the program
	allSourceLines := strings.Join(sourceText, "\n")
	regexp.MustCompile(`[\d]+[\+\-\\*\/]+[\d]+[=]{1}`)
	if !regexp.MustCompile(`[\d]+[\+\-\\*\/]+[\d]+[=]{1}`).MatchString(allSourceLines) {
		fmt.Println("Ошибка! В файле должно быть хотя бы одно уравнение, содержащее 2 цифры и знак математической операции между ними.")
		fmt.Println("Новый файл не будет записан, но старый файл (если он был) мы Вам оставим.")
		os.Exit(0)
	}

	//we now check for the numbers in the lines that match the expression we want
	//only first operands (numbers) are to match the regular expression
	regDigits1 := regexp.MustCompile(`^[\d]+`)
	//we iterate over all the lines from our source text file
	//and keep the fragments that match the pattern
	//in a new array of ints called digitsSet1
	var digitsSetOne []string
	for _, each_ln := range sourceText {
		submatch := regDigits1.FindAllStringSubmatch(each_ln, -1)
		for _, each_array := range submatch {
			for _, each_array_ln := range each_array {
				digitsSetOne = append(digitsSetOne, string(each_array_ln))
			}
		}
	}
	//to make calculations possible
	//we convert []string to []int
	// if there was nothing to compute at all
	// the code will log it and exit with a processing error message
	var digitsSet1 []int
	for _, digit := range digitsSetOne {
		digit1, err := strconv.Atoi(digit)
		if err != nil {
			log.Fatalf("Couldn’t process the number because of %v.", err)
		}
		digitsSet1 = append(digitsSet1, digit1)
	}
	// fmt.Println(digitsSet1)

	//we now check for the signs + - * / (arithmetic operations)
	// in the lines that match the expression we want
	//only one sign in each line is supposed to match the regular expression
	regOperSigns := regexp.MustCompile(`[\+\-\\*\/]{1}[\D]{0}`)
	var operSignsSet []string
	for _, each_ln := range sourceText {
		submatch := regOperSigns.FindAllStringSubmatch(each_ln, -1)
		for _, each_array := range submatch {
			for _, each_array_ln := range each_array {
				operSignsSet = append(operSignsSet, each_array_ln)
			}
		}
	}
	// fmt.Println(operSignsSet)

	//we now check again for the numbers in the lines that match the expression we want
	//only second operands (numbers after the arithmetic operation sign)
	// are to match the regular expression
	regDigits2 := regexp.MustCompile(`[\d]+[=]{1}`)
	var digitsSetTwo []string
	for _, each_ln := range sourceText {
		submatch := regDigits2.FindAllStringSubmatch(each_ln, -1)
		for _, each_array := range submatch {
			for _, each_array_ln := range each_array {
				digitsSetTwo = append(digitsSetTwo, string(each_array_ln))
			}
		}
	}

	//the set of join and split strings functions below
	//removes the "=" from the expression caught by regexp
	justString := strings.Join(digitsSetTwo, "")
	digitsSetTwo = strings.Split(justString, "=")
	justString = strings.TrimSpace(strings.Join(digitsSetTwo, "  "))
	digitsSetTwo = strings.Split(justString, "  ")

	//we now convert the second array of numbers from []string to []int
	var digitsSet2 []int
	for _, digit := range digitsSetTwo {
		digit2, err := strconv.Atoi(digit)
		if err != nil {
			log.Fatalf("Couldn’t process the number because of %v.", err)
		}
		digitsSet2 = append(digitsSet2, digit2)
	}
	// fmt.Println(digitsSet2)

	// running our simplified calculator code
	var results []int
	for i, operSign := range operSignsSet {
		if operSign == "+" {
			results = append(results, (digitsSet1[i] + digitsSet2[i]))
		} else if operSign == "-" {
			results = append(results, (digitsSet1[i] - digitsSet2[i]))
		} else {
			log.Printf("Неверная операция: %s\n", operSign)
			return
		}
	}
	// fmt.Println(results)

	//now we make the []string Output that we will write into file
	var output []string
	for i := range results {
		outputLine := strconv.Itoa(digitsSet1[i]) + operSignsSet[i] + strconv.Itoa(digitsSet2[i]) + "=" + strconv.Itoa(results[i])
		fmt.Println(outputLine)
		output = append(output, outputLine)
	}

	//our destination file may have not yet been created
	//so we delete it and arbitrarily ignore the error
	_ = os.Remove(targetFilename)

	//we now create our destination file with the preestablished name
	//we allow reading and writng and append all new lines to the end
	//if the file exists somehow
	outputFile, err := os.OpenFile(targetFilename, os.O_RDWR|os.O_CREATE|os.O_APPEND, os.ModePerm)
	if err != nil {
		log.Fatalf("Couldn’t create the output file because of %v.", err)
	}

	//we postpone the closure of our destination file with defer file.Close()
	defer outputFile.Close()

	//our destination file is open
	//so we make the buffered writer
	//with bufio.NewWriter() which takes our destination file as an argument
	bufferedWriter := bufio.NewWriter(outputFile)

	//we iterate over the lines in the read line in our input file
	//and write them to destination file
	for _, each_ln := range output {
		bufferedWriter.Write([]byte(each_ln + "\n"))
	}

	//we use writer.Flush() to finally send the data to our destination file
	err = bufferedWriter.Flush()
	if err != nil {
		log.Fatalf("Couldn’t write because of %v.", err)
	}
}
