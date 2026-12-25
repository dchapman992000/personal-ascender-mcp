package ascender

import (
	"os"
	"testing"
)

func TestParseCycleGradesFixture(t *testing.T) {
	body, err := os.ReadFile("testdata/get_cycle_grades.json")
	if err != nil {
		t.Fatal(err)
	}
	result, err := ParseCycleGrades(body)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Courses) != 13 {
		t.Fatalf("got %d courses, want 13", len(result.Courses))
	}
	for i, course := range result.Courses {
		if len(course.Grades) != 2 || course.Grades[0].Score != "Sample" || course.Name != "Sample" {
			t.Errorf("course %d did not retain fixture grade fields", i)
		}
	}
}

func TestParseCycleGradesPreservesScoresAndFlags(t *testing.T) {
	body := []byte(`{"code":4,"message":"Sample","data":[{"courseId":"001","withdrawn":true,
		"cycleGrades":[{"cycle":1,"score":"94.50","isCurrentCycle":true},
		{"cycle":2,"score":"","isFailingGrade":true}]}]}`)
	result, err := ParseCycleGrades(body)
	if err != nil {
		t.Fatal(err)
	}
	course := result.Courses[0]
	want := []CycleGrade{
		{Cycle: 1, Score: "94.50", Current: true},
		{Cycle: 2, Score: "", Failing: true},
	}
	if result.Code != 4 || course.ID != "001" || !course.Withdrawn || len(course.Grades) != len(want) {
		t.Fatalf("response or course fields were lost: %+v", result)
	}
	for i, grade := range course.Grades {
		if grade != want[i] {
			t.Errorf("grade %d = %+v, want %+v", i, grade, want[i])
		}
	}
}
