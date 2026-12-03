package main

import (
	"SimasterICSGen/pkg/smicsgen"
	"flag"
	"log"
	"os"
	"path"
)

var (
	htmlFilePath   = flag.String("input", "", "(Mandatory) The HTML file of Simaster Jadwal Ujian page")
	typeString     = flag.String("type", "exam", "Type of the HTML Page (exam, class)")
	examPeriod     = flag.String("exam-period", "both", "Exam period to export (uts, uas, both)")
	outputFilePath = flag.String("output", "result.ics", "The ICS output")
)

func main() {
	flag.Parse()
	if *htmlFilePath == "" {
		flag.Usage()
		os.Exit(1)
	}

	f, err := os.Open(*htmlFilePath)
	checkErr(err)
	defer f.Close()

	var (
		result           string
		eventExportedNum int
	)

	switch *typeString {
	case "exam":
		switch *examPeriod {
		case "uts", "uas", "both":
			result, eventExportedNum = smicsgen.GenerateExamICSForPeriod(f, *examPeriod)
		default:
			log.Fatalf("Invalid exam period %q: use uts, uas, or both", *examPeriod)
		}
	case "class":
		result, eventExportedNum = smicsgen.GenerateClassICS(f)
	default:
		log.Fatalf("Invalid schedule type %q: use exam or class", *typeString)
	}

	cwd, err := os.Getwd()
	checkErr(err)

	outputPath := path.Join(cwd, *outputFilePath)
	log.Printf("Writing the ICS file to: %v\n", outputPath)

	outF, err := os.Create(outputPath)
	checkErr(err)
	defer outF.Close()

	outF.WriteString(result)
	log.Printf("Successfully exported %v event(s)", eventExportedNum)
}

func checkErr(err error) {
	if err != nil {
		log.Fatalln(err)
	}
}
