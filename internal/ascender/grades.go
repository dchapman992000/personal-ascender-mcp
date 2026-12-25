// Package ascender parses the district's ASCENDER ParentPortal responses.
package ascender

import (
	"encoding/json"
	"errors"
	"fmt"
)

// CycleGradesResponse contains the status and course data from getCycleGrades.
type CycleGradesResponse struct {
	Code    int           `json:"code"`
	Message string        `json:"message"`
	Courses []CourseGrade `json:"data"`
}

type CourseGrade struct {
	ID             string       `json:"courseId"`
	Name           string       `json:"courseName"`
	Period         string       `json:"period"`
	Teacher        string       `json:"teacher"`
	AssessmentType int          `json:"assessmentType"`
	Grades         []CycleGrade `json:"cycleGrades"`
	Note           string       `json:"note"`
	Withdrawn      bool         `json:"withdrawn"`
	WithdrawalDate string       `json:"withdrawalDate"`
}

type CycleGrade struct {
	// Score is portal display text. Keep it as a string to preserve its formatting.
	Score   string `json:"score"`
	Cycle   int    `json:"cycle"`
	Current bool   `json:"isCurrentCycle"`
	Failing bool   `json:"isFailingGrade"`
}

// ParseCycleGrades decodes a getCycleGrades response body. It reports the
// portal's code to callers without assuming what individual code values mean.
func ParseCycleGrades(body []byte) (CycleGradesResponse, error) {
	var response CycleGradesResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return CycleGradesResponse{}, fmt.Errorf("decode getCycleGrades response: %w", err)
	}
	if response.Courses == nil {
		return CycleGradesResponse{}, errors.New("getCycleGrades response has no course data array")
	}
	return response, nil
}
