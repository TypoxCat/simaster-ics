package smicsgen

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateExam(t *testing.T) {
	f, err := os.Open("testdata/exam_input.html")
	if err != nil {
		fmt.Println(err)
	}
	defer f.Close()
	fics, err := os.ReadFile("testdata/exam_expected.ics")
	if err != nil {
		fmt.Println(err)
	}

	expectedICS := string(fics)
	actualICS, actualEventNum := GenerateExamICS(f)

	assert.Equal(t, expectedICS, normalizeICSForExistingFixture(actualICS))
	assert.Equal(t, 8, actualEventNum)
	assert.Contains(t, actualICS, "METHOD:PUBLISH")
	assert.Equal(t, 8, strings.Count(actualICS, "DTSTAMP:"))
}

func TestGenerateExamICSForPeriod(t *testing.T) {
	input := `<div class="row">
		<div class="col-md-12">Jadwal Ujian Tengah Semester</div>
		<div class="col-md-12"><div><table>
			<thead><tr><th>No</th><th>Kode</th><th>Mata Kuliah</th><th>SKS</th><th>Kelas</th><th>Tanggal</th><th>Jam</th><th>Ruang</th><th>No Kursi</th></tr></thead>
			<tbody>
				<tr><td>1</td><td>UTS101</td><td>Midterm Subject</td><td>3</td><td>A</td><td>14 Oktober 2026</td><td>07:30-09:30</td><td>Room 1</td><td>1</td></tr>
				<tr><td>2</td><td>UTS102</td><td>Unscheduled Subject</td><td>3</td><td>A</td><td></td><td></td><td></td><td></td></tr>
			</tbody>
		</table></div></div>
		<div class="col-md-12">Jadwal Ujian Akhir Semester</div>
		<div class="col-md-12"><div><table>
			<thead><tr><th>No</th><th>Kode</th><th>Mata Kuliah</th><th>SKS</th><th>Kelas</th><th>Tanggal</th><th>Jam</th><th>Ruang</th><th>No Kursi</th></tr></thead>
			<tbody>
				<tr><td>1</td><td>UAS101</td><td>Final Subject</td><td>3</td><td>A</td><td>16 Desember 2026</td><td>10:00-12:00</td><td>Room 2</td><td>2</td></tr>
			</tbody>
		</table></div></div>
	</div>`

	tests := []struct {
		period      string
		count       int
		included    string
		notIncluded string
	}{
		{period: "uts", count: 1, included: "Midterm Subject", notIncluded: "Final Subject"},
		{period: "uas", count: 1, included: "Final Subject", notIncluded: "Midterm Subject"},
		{period: "both", count: 2, included: "Midterm Subject", notIncluded: "Unscheduled Subject"},
	}

	for _, tt := range tests {
		t.Run(tt.period, func(t *testing.T) {
			ics, count := GenerateExamICSForPeriod(strings.NewReader(input), tt.period)

			assert.Equal(t, tt.count, count)
			assert.Contains(t, ics, "METHOD:PUBLISH")
			assert.Equal(t, tt.count, strings.Count(ics, "DTSTAMP:"))
			assert.Contains(t, ics, tt.included)
			assert.NotContains(t, ics, tt.notIncluded)
		})
	}
}

func TestGenerateClassICS(t *testing.T) {
	f, err := os.Open("testdata/class_input.html")
	if err != nil {
		fmt.Println(err)
	}
	defer f.Close()
	fics, err := os.ReadFile("testdata/class_expected.ics")
	if err != nil {
		fmt.Println(err)
	}

	expectedICS := string(fics)
	actualICS, actualEventNum := GenerateClassICS(f)

	assert.Equal(t, expectedICS, normalizeICSForExistingFixture(actualICS))
	assert.Equal(t, 8, actualEventNum)
	assert.Contains(t, actualICS, "METHOD:PUBLISH")
	assert.Equal(t, 8, strings.Count(actualICS, "DTSTAMP:"))
}

func normalizeICSForExistingFixture(ics string) string {
	lines := strings.Split(ics, "\r\n")
	filtered := lines[:0]
	for _, line := range lines {
		if !strings.HasPrefix(line, "DTSTAMP:") {
			filtered = append(filtered, line)
		}
	}
	return strings.ReplaceAll(strings.Join(filtered, "\r\n"), "METHOD:PUBLISH", "METHOD:REQUEST")
}
