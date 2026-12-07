package models

import (
	"time"

	"github.com/google/uuid"
)

type SubmissionStatus = string

const (
	SubmissionRunning = SubmissionStatus("running")
	SubmissionFailed  = SubmissionStatus("failed")
	SubmissionPartial = SubmissionStatus("partial")
	SubmissionPassed  = SubmissionStatus("passed")
	SubmissionError   = SubmissionStatus("error")
)

type QuestionSubmissionGrade struct {
	SubmissionId  uuid.UUID        `json:"submission_id"`
	StudentId     uuid.UUID        `json:"student_id"`
	StudentName   string           `json:"student_name"`
	Score         int              `json:"score"`
	Code          string           `json:"code"`
	ConsoleOutput string           `json:"console_output"`
	IsManualGrade bool             `json:"is_manual_grade"`
	ManualGrade   int              `json:"manual_grade"`
	Status        SubmissionStatus `json:"status"`
	IsLate        bool             `json:"is_late"`
}

// SubmissionAttempt is one entry in a student's grade-run history for a
// question. IsLate is computed on read by comparing SubmittedAt to the
// assignment's due_at.
type SubmissionAttempt struct {
	Id          uuid.UUID        `json:"id" db:"id"`
	SubmittedAt time.Time        `json:"submitted_at" db:"submitted_at"`
	Score       int              `json:"score" db:"score"`
	Status      SubmissionStatus `json:"status" db:"status"`
	IsLate      bool             `json:"is_late" db:"is_late"`
}

type StudentAverageGrade struct {
	StudentId    uuid.UUID `json:"student_id" db:"student_id"`
	StudentName  string    `json:"student_name" db:"student_name"`
	AverageGrade float64   `json:"average_grade" db:"average_grade"`
}

type ClassroomGradesResult struct {
	Grades []StudentAverageGrade `json:"grades"`
}

type ClassroomGradeSummaryScore struct {
	StudentId    uuid.UUID `json:"student_id" db:"student_id"`
	AssignmentId uuid.UUID `json:"assignment_id" db:"assignment_id"`
	Score        int       `json:"score" db:"score"`
}

type ClassroomGradeSummaryResult struct {
	Scores []ClassroomGradeSummaryScore `json:"scores"`
}

type StudentQuestionGrade struct {
	StudentId    uuid.UUID  `json:"student_id" db:"student_id"`
	StudentName  string     `json:"student_name" db:"student_name"`
	Score        int        `json:"score" db:"score"`
	SubmissionId *uuid.UUID `json:"submission_id" db:"submission_id"`
}

type QuestionGradesResult struct {
	QuestionId   uuid.UUID              `json:"question_id"`
	QuestionName string                 `json:"question_name"`
	MaxPoints    int                    `json:"max_points"`
	Grades       []StudentQuestionGrade `json:"grades"`
}

type SubmissionDetails struct {
	SubmissionId   uuid.UUID        `json:"submission_id" db:"submission_id"`
	Code           string           `json:"code" db:"code"`
	ConsoleOutput  string           `json:"console_output" db:"console_output"`
	AutomaticScore int              `json:"automatic_score" db:"automatic_score"`
	IsManualGrade  bool             `json:"is_manual_grade" db:"is_manual_grade"`
	ManualGrade    int              `json:"manual_grade" db:"manual_grade"`
	Status         SubmissionStatus `json:"status" db:"status"`
}

type AssignmentQuestionGrade struct {
	QuestionId   uuid.UUID  `json:"question_id" db:"question_id"`
	QuestionName string     `json:"question_name" db:"question_name"`
	MaxPoints    int        `json:"max_points" db:"max_points"`
	Score        int        `json:"score" db:"score"`
	SubmissionId *uuid.UUID `json:"submission_id" db:"submission_id"`
}

type StudentAssignmentGradesResult struct {
	StudentId      uuid.UUID                 `json:"student_id"`
	AssignmentId   uuid.UUID                 `json:"assignment_id"`
	AssignmentName string                    `json:"assignment_name"`
	Grades         []AssignmentQuestionGrade `json:"grades"`
}

type AssignmentCodeDownloadResult struct {
	Questions []AssignmentQuestionCode `json:"questions"`
}

type AssignmentQuestionCode struct {
	QuestionId   uuid.UUID               `json:"question_id"`
	QuestionName string                  `json:"question_name"`
	SortIndex    uint8                   `json:"sort_index"`
	ProgLang     ProgLang                `json:"prog_lang"`
	Students     []AssignmentStudentCode `json:"students"`
}

type AssignmentStudentCode struct {
	StudentId   uuid.UUID `json:"student_id"`
	StudentName string    `json:"student_name"`
	Code        *string   `json:"code"`
}

type GradeUpdate struct {
	QuestionId    uuid.UUID `json:"question_id"`
	StudentId     uuid.UUID `json:"student_id"`
	IsManualGrade bool      `json:"manual_grade"`
	NewScore      int       `json:"new_score"`
}

type UpdateClassroomGradesRequest struct {
	Updates []GradeUpdate `json:"updates"`
}

type StatusBatchRequest struct {
	SubmissionIds []uuid.UUID `json:"submission_ids"`
}

type SubmissionStatusResult struct {
	SubmissionId  uuid.UUID        `json:"submission_id"`
	Status        SubmissionStatus `json:"status"`
	Score         int              `json:"score"`
	ConsoleOutput string           `json:"console_output"`
}
