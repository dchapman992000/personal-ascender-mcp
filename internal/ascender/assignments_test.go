package ascender

import (
	"os"
	"slices"
	"testing"
)

func TestParseAssignmentsFixture(t *testing.T) {
	body, err := os.ReadFile("testdata/find_assignments.json")
	if err != nil {
		t.Fatal(err)
	}
	response, err := ParseAssignments(body)
	if err != nil {
		t.Fatal(err)
	}

	want := []Assignment{
		{Title: "Sample Practice", Note: "Sample feedback", Category: "Practice", Course: "Sample Algebra", DueDate: "01/15/27", Grade: "58.50", FailingGrade: true},
		{Title: "Sample Lab", Category: "Lab", Course: "Sample Earth Science", DueDate: "01/16/27"},
	}
	if response.Code != 1 || response.Message != "Success" || !slices.Equal(response.Assignments, want) {
		t.Errorf("unexpected assignments response: %+v", response)
	}
}

func TestParseAssignmentsDataArray(t *testing.T) {
	response, err := ParseAssignments([]byte(`{"code":1,"data":[]}`))
	if err != nil || response.Assignments == nil || len(response.Assignments) != 0 {
		t.Fatalf("empty array decoded as %+v, error %v", response, err)
	}
	for _, input := range []string{`{}`, `{"data":null}`, `{"data":{}}`, `{"data":[`} {
		if _, err := ParseAssignments([]byte(input)); err == nil {
			t.Errorf("expected a parse error for %q", input)
		}
	}
}
