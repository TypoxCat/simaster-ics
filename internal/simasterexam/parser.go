package simasterexam

import (
	"SimasterICSGen/internal/simastertime"
	"io"
	"log"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

type Exam struct {
	Code    string
	Subject string
	Sks     string
	Class   string
	Period  string
	Date    string
	StartAt time.Time
	EndAt   time.Time
	Room    string
	Chair   string
}

func Parse(page io.Reader) []Exam {
	doc, err := goquery.NewDocumentFromReader(page)
	if err != nil {
		log.Fatalln(err)
	}

	exams := []Exam{}

	doc.Find("table").Each(func(_ int, table *goquery.Selection) {
		headers := strings.ToLower(table.Find("thead th").Text())
		if !strings.Contains(headers, "kode") ||
			!strings.Contains(headers, "mata kuliah") ||
			!strings.Contains(headers, "tanggal") {
			return
		}

		period := ""
		heading := strings.ToLower(table.Closest("div.col-md-12").PrevAll().Filter("div.col-md-12").First().Text())
		switch {
		case strings.Contains(heading, "ujian tengah semester"):
			period = "uts"
		case strings.Contains(heading, "ujian akhir semester"):
			period = "uas"
		}

		table.Find("tbody > tr").Each(func(_ int, row *goquery.Selection) {
			exam := Exam{Period: period}

			row.Children().Each(func(i int, cell *goquery.Selection) {
				switch i {
				case 1:
					exam.Code = strings.TrimSpace(cell.Text())
				case 2:
					exam.Subject = strings.TrimSpace(cell.Text())
				case 3:
					exam.Sks = strings.TrimSpace(cell.Text())
				case 4:
					exam.Class = strings.TrimSpace(cell.Text())
				case 5:
					exam.Date = strings.TrimSpace(cell.Text())
				case 6:
					times := strings.Split(strings.TrimSpace(cell.Text()), "-")
					if exam.Date == "" || len(times) != 2 {
						return
					}

					exam.StartAt = simastertime.Parse(exam.Date, strings.TrimSpace(times[0]))
					exam.EndAt = simastertime.Parse(exam.Date, strings.TrimSpace(times[1]))
				case 7:
					exam.Room = strings.TrimSpace(cell.Text())
				case 8:
					exam.Chair = strings.TrimSpace(cell.Text())
				}
			})

			if exam.Date == "" || exam.StartAt.IsZero() || exam.EndAt.IsZero() {
				return
			}

			exams = append(exams, exam)
		})
	})

	return exams
}
