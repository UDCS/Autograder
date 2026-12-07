package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/UDCS/Autograder/models"
	"github.com/google/uuid"
	"github.com/lib/pq"
)

func (store PostgresStore) CreateClassroom(classroom models.Classroom) (*models.Classroom, error) {
	var createdClassroom models.Classroom
	err := store.db.QueryRowx(
		"INSERT INTO classrooms (id, name, created_at, updated_at, start_date, end_date, course_code, course_description, banner_image_index) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id, name, created_at, updated_at, start_date, end_date, course_code, course_description, banner_image_index;",
		classroom.Id, classroom.Name, classroom.CreatedAt, classroom.UpdatedAt, classroom.StartDate, classroom.EndDate, classroom.CourseCode, classroom.CourseDescription, classroom.BannerImageIndex,
	).StructScan(&createdClassroom)

	if err != nil {
		return nil, err
	}
	return &createdClassroom, nil
}

func (store PostgresStore) GetClassroomInfo(classroomId uuid.UUID) (models.Classroom, error) {
	var classroom models.Classroom
	err := store.db.QueryRowx(
		"SELECT id, name, created_at, updated_at, start_date, end_date, course_code, course_description, banner_image_index FROM classrooms WHERE id=$1", classroomId,
	).StructScan(&classroom)
	if err != nil {
		return models.Classroom{}, fmt.Errorf("classroom not found")
	}
	return classroom, nil
}

func (store PostgresStore) MatchUserToClassroom(email string, role string, classroomId uuid.UUID) error {
	userInfo, err := store.GetUserInfo(email)
	if err != nil {
		return err
	}

	var classroomPair models.UserInClassroom
	classroomPair, err = store.GetUserClassroomInfo(userInfo.Id, classroomId)
	if err == nil {
		if classroomPair.UserRole != models.UserRole(role) {
			_, err = store.db.Exec(
				"UPDATE user_classroom_matching SET user_role = $3 WHERE user_id = $1 AND classroom_id = $2;",
				classroomPair.UserId, classroomPair.ClassroomId, role,
			)
			if err != nil {
				return err
			}
		}
		return nil
	}
	_, err = store.db.Exec("INSERT INTO user_classroom_matching (user_id, user_role, classroom_id) VALUES ($1, $2, $3)", userInfo.Id, role, classroomId)
	if err != nil {
		return err
	}
	return nil
}

func (store PostgresStore) MatchFutureUserToClassroom(email string, classroomId uuid.UUID, role models.UserRole) error {
	// "INSERT INTO assignments (id, classroom_id, name, description, assignment_mode, due_at,  updated_at, sort_index) VALUES ($1, $2, $3, $4, $5, $6, $7, $8) ON CONFLICT (id) DO UPDATE SET name = $3, description=$4, assignment_mode=$5, due_at = $6, updated_at=$7, sort_index=$8;",
	_, err := store.db.Exec(
		"INSERT INTO future_student_classroom_matching (email, classroom_id, role) VALUES ($1, $2, $3) ON CONFLICT (email, classroom_id) DO UPDATE SET role = $3",
		email, classroomId, role,
	)
	return err
}

func (store PostgresStore) RemoveFutureClassroomMatching(email string) {
	_, _ = store.db.Exec(
		"DELETE FROM future_student_classroom_matching WHERE email = $1",
		email,
	)
}

func (store PostgresStore) GetInviteClassrooms(email string) (*[]models.FutureStudentClassroomMatching, error) {
	var classrooms []models.FutureStudentClassroomMatching
	fmt.Printf("Email: %s\n", email)
	err := store.db.Select(
		&classrooms,
		"SELECT classroom_id, role FROM future_student_classroom_matching WHERE email=$1",
		email,
	)
	if err != nil {
		fmt.Println(err.Error())
	}
	return &classrooms, err
}

func (store PostgresStore) GetUserClassroomInfo(userId uuid.UUID, classroomId uuid.UUID) (models.UserInClassroom, error) {

	var user models.UserInClassroom

	err := store.db.QueryRowx(
		"SELECT user_id, classroom_id, user_role FROM user_classroom_matching WHERE user_id=$1 AND classroom_id=$2",
		userId, classroomId,
	).StructScan(&user)

	if err != nil {
		return models.UserInClassroom{}, err
	}

	return user, nil

}

func (store PostgresStore) GetFutureUserClassroomInfo(email string, classroomId uuid.UUID) (models.UserInClassroom, error) {
	var user models.UserInClassroom

	err := store.db.Get(
		&user,
		"SELECT email, classroom_id, role AS user_role FROM future_student_classroom_matching WHERE email = $1 AND classroom_id = $2",
		email, classroomId,
	)

	return user, err
}

func (store PostgresStore) GetQuestionPoints(questionId uuid.UUID) (uint16, error) {
	var points uint16
	err := store.db.Get(
		&points,
		"SELECT COALESCE(SUM(points), 0) AS total_points FROM testcases WHERE question_id = $1;",
		questionId,
	)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return points, err
	}
	return points, nil
}

func (store PostgresStore) GetStudentQuestionGrade(userId uuid.UUID, questionId uuid.UUID) (uint16, error) {
	var grade uint16
	err := store.db.Get(
		&grade,
		`SELECT COALESCE(SUM(tg.score), 0)
		 FROM testcases t
		 LEFT JOIN testcase_grades tg
		        ON tg.testcase_id = t.id AND tg.student_id = $1
		 WHERE t.question_id = $2`,
		userId, questionId,
	)
	return grade, err
}

func (store PostgresStore) UserOwnsSubmission(userId uuid.UUID, submissionId uuid.UUID) bool {
	var owns bool
	store.db.Get(
		&owns,
		"SELECT EXISTS (SELECT 1 FROM student_submissions WHERE user_id=$1 AND id=$2)",
		userId, submissionId,
	)
	return owns
}

func (store PostgresStore) GetSubmissionId(userId uuid.UUID, questionId uuid.UUID) (uuid.UUID, error) {
	var submissionId uuid.UUID
	err := store.db.Get(
		&submissionId,
		"SELECT id from student_submissions WHERE user_id=$1 AND question_id=$2",
		userId, questionId,
	)
	if err != nil {
		return uuid.UUID{}, err
	}
	return submissionId, nil
}

func (store PostgresStore) GetQuestionInfo(questionId uuid.UUID) (models.Question, error) {
	var question models.Question
	err := store.db.Get(
		&question,
		"SELECT id, assignment_id, header, body, created_at, updated_at, sort_index, prog_lang, default_code FROM questions WHERE id = $1;",
		questionId,
	)
	if err != nil {
		return models.Question{}, err
	}
	return question, nil
}

func (store PostgresStore) GetTestcaseInfo(testcaseId uuid.UUID) (models.Testcase, error) {
	var testcase models.Testcase
	err := store.db.Get(
		&testcase,
		"SELECT id, question_id, name, type, points, timeout_seconds FROM testcases WHERE id = $1;",
		testcaseId,
	)
	if err != nil {
		return models.Testcase{}, err
	}
	return testcase, nil

}

func (store PostgresStore) GetViewAssignments(userId uuid.UUID, classroomId uuid.UUID) ([]models.Assignment, error) {
	var assignments []models.Assignment
	err := store.db.Select(
		&assignments,
		"SELECT id, classroom_id, name, description, assignment_mode, to_char(due_at AT TIME ZONE $2, 'YYYY-MM-DD') AS due_at, created_at, updated_at, sort_index FROM assignments WHERE classroom_id = $1 AND assignment_mode = 'view';",
		classroomId, store.timeZone,
	)
	if err != nil {
		return []models.Assignment{}, err
	}
	sort.Slice(assignments, func(i int, j int) bool {
		return assignments[i].SortIndex < assignments[j].SortIndex
	})

	if len(assignments) == 0 {
		return assignments, nil
	}

	type viewQuestionRow struct {
		Id                  uuid.UUID       `db:"id"`
		AssignmentId        uuid.UUID       `db:"assignment_id"`
		Header              string          `db:"header"`
		Body                string          `db:"body"`
		ProgrammingLanguage models.ProgLang `db:"prog_lang"`
		SortIndex           uint8           `db:"sort_index"`
		Points              uint16          `db:"points"`
		Score               uint16          `db:"score"`
		SubmissionId        *uuid.UUID      `db:"submission_id"`
		SubmissionStatus    string          `db:"submission_status"`
		ConsoleOutput       string          `db:"console_output"`
	}

	var questionRows []viewQuestionRow
	err = store.db.Select(&questionRows, `
		WITH question_scores AS (
			SELECT q.id AS question_id,
			       COALESCE(SUM(t.points), 0) AS points,
			       COALESCE(SUM(tg.score), 0) AS score
			FROM assignments a
			JOIN questions q ON q.assignment_id = a.id
			LEFT JOIN testcases t ON t.question_id = q.id
			LEFT JOIN testcase_grades tg
			       ON tg.testcase_id = t.id AND tg.student_id = $2
			WHERE a.classroom_id = $1
			  AND a.assignment_mode = 'view'
			GROUP BY q.id
		)
		SELECT q.id,
		       q.assignment_id,
		       q.header,
		       q.body,
		       q.prog_lang,
		       q.sort_index,
		       question_scores.points,
		       question_scores.score,
		       ss.id AS submission_id,
		       COALESCE(ss.status::text, '') AS submission_status,
		       COALESCE(ss.feedback, '') AS console_output
		FROM assignments a
		JOIN questions q ON q.assignment_id = a.id
		JOIN question_scores ON question_scores.question_id = q.id
		LEFT JOIN LATERAL (
			SELECT student_submissions.id,
			       student_submissions.status,
			       student_submissions.feedback
			FROM student_submissions
			WHERE student_submissions.user_id = $2
			  AND student_submissions.question_id = q.id
			ORDER BY student_submissions.updated_at DESC, student_submissions.id DESC
			LIMIT 1
		) ss ON TRUE
		WHERE a.classroom_id = $1
		  AND a.assignment_mode = 'view'
		ORDER BY a.sort_index, q.sort_index, q.id`,
		classroomId, userId,
	)
	if err != nil {
		return []models.Assignment{}, err
	}

	assignmentIndexes := make(map[uuid.UUID]int, len(assignments))
	for i := range assignments {
		assignmentIndexes[assignments[i].Id] = i
		assignments[i].Questions = make([]models.Question, 0)
	}

	for _, row := range questionRows {
		assignmentIndex, ok := assignmentIndexes[row.AssignmentId]
		if !ok {
			continue
		}
		assignments[assignmentIndex].Questions = append(assignments[assignmentIndex].Questions, models.Question{
			Id:                  row.Id,
			AssignmentId:        row.AssignmentId,
			Header:              row.Header,
			Body:                row.Body,
			ProgrammingLanguage: row.ProgrammingLanguage,
			SortIndex:           row.SortIndex,
			Points:              row.Points,
			Score:               row.Score,
			SubmissionId:        row.SubmissionId,
			SubmissionStatus:    row.SubmissionStatus,
			ConsoleOutput:       row.ConsoleOutput,
		})
	}

	return assignments, nil
}

func (store PostgresStore) GetVerboseAssignments(userId uuid.UUID, classroomId uuid.UUID) ([]models.Assignment, error) {
	var assignments []models.Assignment
	err := store.db.Select(
		&assignments,
		"SELECT id, classroom_id, name, description, assignment_mode, to_char(due_at AT TIME ZONE $2, 'YYYY-MM-DD') AS due_at, created_at, updated_at, sort_index FROM assignments WHERE classroom_id = $1 ORDER BY sort_index, id;",
		classroomId, store.timeZone,
	)
	if err != nil {
		return []models.Assignment{}, err
	}
	if len(assignments) == 0 {
		return assignments, nil
	}

	var questions []models.Question
	err = store.db.Select(&questions, `
		SELECT q.id, q.assignment_id, q.header, q.body, q.prog_lang,
		       q.default_code, q.solution_code, q.sort_index
		FROM questions q
		JOIN assignments a ON a.id = q.assignment_id
		WHERE a.classroom_id = $1
		ORDER BY a.sort_index, q.sort_index, q.id`, classroomId)
	if err != nil {
		return []models.Assignment{}, err
	}

	var testcases []models.Testcase
	err = store.db.Select(&testcases, `
		SELECT t.id, t.name, t.question_id, t.type, t.points, t.timeout_seconds
		FROM testcases t
		JOIN questions q ON q.id = t.question_id
		JOIN assignments a ON a.id = q.assignment_id
		WHERE a.classroom_id = $1
		ORDER BY t.question_id, t.id`, classroomId)
	if err != nil {
		return []models.Assignment{}, err
	}

	var textBodies []models.TextTestcaseBody
	err = store.db.Select(&textBodies, `
		SELECT tt.testcase_id, tt.inputs, tt.outputs, tt.hidden
		FROM text_testcases tt
		JOIN testcases t ON t.id = tt.testcase_id
		JOIN questions q ON q.id = t.question_id
		JOIN assignments a ON a.id = q.assignment_id
		WHERE a.classroom_id = $1`, classroomId)
	if err != nil {
		return []models.Assignment{}, err
	}

	var bashFiles []models.File
	err = store.db.Select(&bashFiles, `
		SELECT bf.id, bf.testcase_id, bf.name, bf.suffix, bf.body, bf.primary_bash
		FROM bash_testcase_files bf
		JOIN testcases t ON t.id = bf.testcase_id
		JOIN questions q ON q.id = t.question_id
		JOIN assignments a ON a.id = q.assignment_id
		WHERE a.classroom_id = $1
		ORDER BY bf.testcase_id, bf.primary_bash DESC, bf.id`, classroomId)
	if err != nil {
		return []models.Assignment{}, err
	}

	type questionScoreRow struct {
		QuestionId uuid.UUID `db:"question_id"`
		Score      uint16    `db:"score"`
	}
	var scoreRows []questionScoreRow
	err = store.db.Select(&scoreRows, `
		SELECT q.id AS question_id, COALESCE(SUM(tg.score), 0) AS score
		FROM questions q
		JOIN assignments a ON a.id = q.assignment_id
		LEFT JOIN testcases t ON t.question_id = q.id
		LEFT JOIN testcase_grades tg
		       ON tg.testcase_id = t.id AND tg.student_id = $2
		WHERE a.classroom_id = $1
		GROUP BY q.id`, classroomId, userId)
	if err != nil {
		return []models.Assignment{}, err
	}

	textBodiesByTestcase := make(map[uuid.UUID]models.TextTestcaseBody, len(textBodies))
	for _, body := range textBodies {
		textBodiesByTestcase[body.TestcaseId] = body
	}
	bashBodiesByTestcase := make(map[uuid.UUID]models.BashTestcaseBody)
	for _, file := range bashFiles {
		body := bashBodiesByTestcase[file.TestcaseId]
		if file.PrimaryBash {
			body.PrimaryBashFile = file
		} else {
			body.OtherFiles = append(body.OtherFiles, file)
		}
		bashBodiesByTestcase[file.TestcaseId] = body
	}

	testcasesByQuestion := make(map[uuid.UUID][]models.Testcase)
	pointsByQuestion := make(map[uuid.UUID]uint64)
	for i := range testcases {
		testcase := &testcases[i]
		if testcase.Type == models.Text {
			testcase.TestcaseBody = textBodiesByTestcase[testcase.Id]
		} else {
			body := bashBodiesByTestcase[testcase.Id]
			if body.OtherFiles == nil {
				body.OtherFiles = make([]models.File, 0)
			}
			testcase.TestcaseBody = body
		}
		testcasesByQuestion[testcase.QuestionId] = append(testcasesByQuestion[testcase.QuestionId], *testcase)
		pointsByQuestion[testcase.QuestionId] += testcase.Points
	}

	scoresByQuestion := make(map[uuid.UUID]uint16, len(scoreRows))
	for _, row := range scoreRows {
		scoresByQuestion[row.QuestionId] = row.Score
	}

	questionsByAssignment := make(map[uuid.UUID][]models.Question)
	for i := range questions {
		question := &questions[i]
		question.Testcases = testcasesByQuestion[question.Id]
		if question.Testcases == nil {
			question.Testcases = make([]models.Testcase, 0)
		}
		question.Points = uint16(pointsByQuestion[question.Id])
		question.Score = scoresByQuestion[question.Id]
		questionsByAssignment[question.AssignmentId] = append(questionsByAssignment[question.AssignmentId], *question)
	}

	for i := range assignments {
		assignments[i].Questions = questionsByAssignment[assignments[i].Id]
		if assignments[i].Questions == nil {
			assignments[i].Questions = make([]models.Question, 0)
		}
	}

	return assignments, nil
}

func (store PostgresStore) GetClassroomStudents(classroomId uuid.UUID) ([]models.UserInClassroom, error) {
	var students []models.UserInClassroom

	err := store.db.Select(
		&students,
		"SELECT email, role AS user_role FROM future_student_classroom_matching WHERE classroom_id = $1",
		classroomId,
	)
	if err != nil {
		return []models.UserInClassroom{}, err
	}

	newListOfStudents := make([]models.UserInClassroom, 0)
	for _, student := range students {
		student.State = models.Unregistered
		student.UserId = uuid.New()
		student.ClassroomId = classroomId
		_, err := store.GetUserInfo(student.Email)
		userExists := err == nil
		if userExists {
			continue
		}
		newListOfStudents = append(newListOfStudents, student)
	}
	students = newListOfStudents

	var studentsInClassroom []struct {
		UserId   uuid.UUID       `db:"user_id"`
		UserRole models.UserRole `db:"user_role"`
	}

	err = store.db.Select(
		&studentsInClassroom,
		"SELECT user_id, user_role FROM user_classroom_matching WHERE classroom_id = $1",
		classroomId,
	)

	if err != nil {
		return []models.UserInClassroom{}, err
	}

	for _, studentId := range studentsInClassroom {
		var user models.UserInClassroom
		user.ClassroomId = classroomId
		user.UserRole = studentId.UserRole
		_ = store.db.Get(
			&user,
			"SELECT first_name, last_name, email, id AS user_id FROM users WHERE id = $1",
			studentId.UserId,
		)
		user.State = models.Registered
		addTo := true
		for index, alreadyStudent := range students {
			if alreadyStudent.Email == user.Email {
				students[index] = user
				addTo = false
				break
			}
		}
		if addTo {
			students = append(students, user)
		}
	}

	return students, nil
}

func (store PostgresStore) DeleteClassroomStudent(classroomId uuid.UUID, user models.UserInClassroom) error {
	userEmail := user.Email

	userInfo, err := store.GetUserInfo(userEmail)
	userRegistered := err == nil

	if userRegistered {
		_, _ = store.db.Exec(
			"DELETE FROM user_classroom_matching WHERE user_id = $1 AND classroom_id = $2",
			userInfo.Id, classroomId,
		)
	} else {
		_, _ = store.db.Exec(
			"DELETE FROM future_student_classroom_matching WHERE email = $1 AND classroom_id = $2",
			userEmail, classroomId,
		)
	}
	return nil
}

func (store PostgresStore) SetVerboseAssignment(assignment models.Assignment) error {
	// due_at is stored as the end-of-day (23:59:59) instant in the app timezone ($9)
	// for the calendar date the professor selected ($6).
	_, err := store.db.Exec(
		"INSERT INTO assignments (id, classroom_id, name, description, assignment_mode, due_at, updated_at, sort_index) VALUES ($1, $2, $3, $4, $5, (($6::date) + time '23:59:59') AT TIME ZONE $9, $7, $8) ON CONFLICT (id) DO UPDATE SET name = $3, description=$4, assignment_mode=$5, due_at = (($6::date) + time '23:59:59') AT TIME ZONE $9, updated_at=$7, sort_index=$8;",
		assignment.Id, assignment.ClassroomId, assignment.Name, assignment.Description, assignment.AssignmentMode, assignment.DueAt.String(), time.Now(), assignment.SortIndex, store.timeZone,
	)
	if err != nil {
		return err
	}
	for _, question := range assignment.Questions {
		_, err := store.db.Exec(
			"INSERT INTO questions (id, assignment_id, header, body, prog_lang, updated_at, sort_index, default_code, solution_code) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) ON CONFLICT (id) DO UPDATE SET header = $3, body=$4, prog_lang=$5, updated_at=$6, sort_index=$7, default_code = $8, solution_code = $9;",
			question.Id, question.AssignmentId, question.Header, question.Body, question.ProgrammingLanguage, time.Now(), question.SortIndex, question.DefaultCode, question.SolutionCode,
		)
		if err != nil {
			return err
		}
		for _, testCase := range question.Testcases {
			_, err = store.db.Exec("INSERT INTO testcases (id, question_id, name, type, points, timeout_seconds) VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT (id) DO UPDATE SET name=$3, points=$5, timeout_seconds=$6;",
				testCase.Id, testCase.QuestionId, testCase.Name, testCase.Type, testCase.Points, testCase.TimeoutSeconds,
			)
			if err != nil {
				return err
			}
			switch testCase.Type {
			case models.Text:
				var textTestCase models.TextTestcaseBody = testCase.TestcaseBody.(models.TextTestcaseBody)
				_, err = store.db.Exec("INSERT INTO text_testcases (testcase_id, inputs, outputs, hidden) VALUES ($1, $2, $3, $4) ON CONFLICT (testcase_id) DO UPDATE SET testcase_id=$1, inputs = $2, outputs = $3, hidden = $4;",
					textTestCase.TestcaseId, textTestCase.Inputs, textTestCase.Outputs, textTestCase.Hidden,
				)
				if err != nil {
					return err
				}
			default:
				var bashTestCase models.BashTestcaseBody = testCase.TestcaseBody.(models.BashTestcaseBody)
				var primaryBash models.File = bashTestCase.PrimaryBashFile
				_, err = store.db.Exec("INSERT INTO bash_testcase_files (id, testcase_id, name, suffix, body, primary_bash) VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT (id) DO UPDATE SET id = $1, testcase_id = $2, name = $3, suffix = $4, body = $5, primary_bash = $6",
					primaryBash.Id, primaryBash.TestcaseId, primaryBash.Name, primaryBash.Suffix, primaryBash.Body, true,
				)
				if err != nil {
					return err
				}
				for _, file := range bashTestCase.OtherFiles {
					_, err = store.db.Exec("INSERT INTO bash_testcase_files (id, testcase_id, name, suffix, body, primary_bash) VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT (id) DO UPDATE SET id = $1, testcase_id = $2, name = $3, suffix = $4, body = $5, primary_bash = $6",
						file.Id, file.TestcaseId, file.Name, file.Suffix, file.Body, false,
					)
					if err != nil {
						return err
					}
				}
			}
		}
	}
	return nil
}

func (store PostgresStore) DeleteAssignment(assignmentId uuid.UUID) error {
	_, err := store.db.Exec(
		"DELETE FROM assignments WHERE id=$1",
		assignmentId,
	)
	if err != nil {
		return err
	}
	return nil
}

func (store PostgresStore) DeleteQuestion(questionId uuid.UUID) error {
	_, err := store.db.Exec(
		"DELETE FROM questions WHERE id=$1",
		questionId,
	)
	if err != nil {
		return err
	}
	return nil
}

func (store PostgresStore) DeleteTestcase(testcaseId uuid.UUID) error {
	_, err := store.db.Exec(
		"DELETE FROM testcases WHERE id=$1",
		testcaseId,
	)
	if err != nil {
		return err
	}
	return nil
}

func (store PostgresStore) SetVerboseQuestion(question models.Question) error {
	_, err := store.db.Exec(
		"INSERT INTO questions (id, assignment_id, header, body, prog_lang, updated_at, sort_index, default_code, solution_code) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) ON CONFLICT (id) DO UPDATE SET header = $3, body=$4, prog_lang=$5, updated_at=$6, sort_index=$7, default_code = $8, solution_code = $9;",
		question.Id, question.AssignmentId, question.Header, question.Body, question.ProgrammingLanguage, time.Now(), question.SortIndex, question.DefaultCode, question.SolutionCode,
	)
	if err != nil {
		return err
	}
	for _, testCase := range question.Testcases {
		_, err = store.db.Exec("INSERT INTO testcases (id, question_id, name, type, points, timeout_seconds) VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT (id) DO UPDATE SET name=$3, points=$5, timeout_seconds=$6;",
			testCase.Id, testCase.QuestionId, testCase.Name, testCase.Type, testCase.Points, testCase.TimeoutSeconds,
		)
		if err != nil {
			return err
		}
		switch testCase.Type {
		case models.Text:
			var textTestCase models.TextTestcaseBody = testCase.TestcaseBody.(models.TextTestcaseBody)
			_, err = store.db.Exec("INSERT INTO text_testcases (testcase_id, inputs, outputs, hidden) VALUES ($1, $2, $3, $4) ON CONFLICT (testcase_id) DO UPDATE SET testcase_id=$1, inputs = $2, outputs = $3, hidden = $4;",
				textTestCase.TestcaseId, textTestCase.Inputs, textTestCase.Outputs, textTestCase.Hidden,
			)
			if err != nil {
				return err
			}
		default:
			var bashTestCase models.BashTestcaseBody = testCase.TestcaseBody.(models.BashTestcaseBody)
			var primaryBash models.File = bashTestCase.PrimaryBashFile
			_, err = store.db.Exec("INSERT INTO bash_testcase_files (id, testcase_id, name, suffix, body, primary_bash) VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT (id) DO UPDATE SET id = $1, testcase_id = $2, name = $3, suffix = $4, body = $5, primary_bash = $6",
				primaryBash.Id, primaryBash.TestcaseId, primaryBash.Name, primaryBash.Suffix, primaryBash.Body, true,
			)
			if err != nil {
				return err
			}
			for _, file := range bashTestCase.OtherFiles {
				_, err = store.db.Exec("INSERT INTO bash_testcase_files (id, testcase_id, name, suffix, body, primary_bash) VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT (id) DO UPDATE SET id = $1, testcase_id = $2, name = $3, suffix = $4, body = $5, primary_bash = $6",
					file.Id, file.TestcaseId, file.Name, file.Suffix, file.Body, false,
				)
				if err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (store PostgresStore) GetQuestionTestcases(questionId uuid.UUID) ([]models.Testcase, error) {
	var testcases []models.Testcase
	err := store.db.Select(
		&testcases,
		"SELECT id, name, question_id, type, points, timeout_seconds FROM testcases WHERE question_id = $1;",
		questionId,
	)
	if err != nil {
		return []models.Testcase{}, err
	}
	for testcaseIndex := range testcases {
		testcase := &testcases[testcaseIndex]
		switch testcase.Type {
		case models.Text:
			textBody := models.TextTestcaseBody{}
			_ = store.db.Get(
				&textBody,
				"SELECT testcase_id, inputs, outputs, hidden FROM text_testcases WHERE testcase_id = $1;",
				testcase.Id,
			)
			testcase.TestcaseBody = textBody
		default:
			bashBody := models.BashTestcaseBody{}
			var primaryBashFile models.File
			var otherFiles []models.File
			err = store.db.Select(
				&otherFiles,
				"SELECT id, testcase_id, name, suffix, body, primary_bash FROM bash_testcase_files WHERE testcase_id = $1 AND primary_bash = FALSE;",
				testcase.Id,
			)
			if err != nil {
				return []models.Testcase{}, err
			}
			err = store.db.Get(
				&primaryBashFile,
				"SELECT id, testcase_id, name, suffix, body, primary_bash FROM bash_testcase_files WHERE testcase_id = $1 AND primary_bash = TRUE;",
				testcase.Id,
			)
			if err != nil {
				return []models.Testcase{}, err
			}
			bashBody.PrimaryBashFile = primaryBashFile
			bashBody.OtherFiles = otherFiles
			testcase.TestcaseBody = bashBody
		}
	}
	return testcases, nil
}

func (store PostgresStore) GetAssignmentInfo(assignmentId uuid.UUID) (models.Assignment, error) {
	var assignment models.Assignment
	err := store.db.Get(
		&assignment,
		"SELECT id, classroom_id, name, description, assignment_mode, to_char(due_at AT TIME ZONE $2, 'YYYY-MM-DD') AS due_at, created_at, updated_at, sort_index FROM assignments WHERE id=$1;",
		assignmentId, store.timeZone,
	)
	if err != nil {
		return models.Assignment{}, err
	}
	return assignment, nil
}

func (store PostgresStore) GetAssignment(assignmentId uuid.UUID, userId uuid.UUID) (models.Assignment, error) {
	var assignment models.Assignment
	err := store.db.QueryRowx(
		"SELECT id, classroom_id, name, description, assignment_mode, to_char(due_at AT TIME ZONE $2, 'YYYY-MM-DD') AS due_at, created_at, updated_at, sort_index FROM assignments WHERE id = $1;",
		assignmentId, store.timeZone,
	).StructScan(&assignment)
	if err != nil {
		return models.Assignment{}, err
	}

	var questions []models.Question

	err = store.db.Select(
		&questions,
		"SELECT id, assignment_id, header, body, sort_index, prog_lang, default_code FROM questions WHERE assignment_id = $1;",
		assignment.Id,
	)
	if err != nil {
		return models.Assignment{}, err
	}

	sort.Slice(questions, func(i int, j int) bool {
		return questions[i].SortIndex < questions[j].SortIndex
	})

	for i := range questions {
		questionId := questions[i].Id
		score, err := store.GetStudentQuestionGrade(userId, questionId)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return models.Assignment{}, err
		}
		points, err := store.GetQuestionPoints(questionId)
		if err != nil {
			return models.Assignment{}, err
		}
		questions[i].Points = points
		questions[i].Score = score
		var submissionInfo struct {
			Id       uuid.UUID `db:"id"`
			Code     string    `db:"code"`
			Status   string    `db:"status"`
			Feedback string    `db:"feedback"`
		}
		if subErr := store.db.Get(&submissionInfo,
			"SELECT id, code, status, feedback FROM student_submissions WHERE user_id=$1 AND question_id=$2",
			userId, questionId,
		); subErr == nil {
			questions[i].CodeSubmission = submissionInfo.Code
			questions[i].SubmissionId = &submissionInfo.Id
			questions[i].SubmissionStatus = submissionInfo.Status
			questions[i].ConsoleOutput = submissionInfo.Feedback
		}
	}

	assignment.Questions = questions

	return assignment, nil
}

func (store PostgresStore) EditClassroom(request models.EditClassroomRequest) error {

	var classroom models.Classroom

	err := store.db.QueryRowx("UPDATE classrooms SET name = $1, start_date = $2, end_date = $3, course_code = $4, course_description =$5, banner_image_index = $6, updated_at = $7 WHERE id = $8 RETURNING id, name, created_at, updated_at, start_date, end_date, course_code, course_description, banner_image_index;",
		request.Name, request.StartDate, request.EndDate, request.CourseCode, request.CourseDescription, request.BannerImageIndex, time.Now(), request.RoomId,
	).StructScan(&classroom)

	if err != nil {
		return err
	}
	return nil
}

func (store PostgresStore) DeleteClassroom(request models.DeleteClassroomRequest) error {
	_, err := store.db.Exec("DELETE FROM classrooms WHERE id = $1", request.RoomId)

	if err != nil {
		return err
	}

	_, err = store.db.Exec("DELETE FROM user_classroom_matching WHERE classroom_id = $1", request.RoomId)
	if err != nil {
		return err
	}
	return nil
}

func (store PostgresStore) UpdateSubmissionCode(request models.UpdateSubmissionRequest) error {
	_, err := store.db.Exec(`
		INSERT INTO student_submissions (id, user_id, question_id, code, updated_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (user_id, question_id)
		DO UPDATE SET code = EXCLUDED.code, updated_at = EXCLUDED.updated_at`,
		request.Id, request.UserId, request.QuestionId, request.Code, request.UpdatedAt,
	)
	return err
}

func (store PostgresStore) UpdateClassroomGrades(updates []models.GradeUpdate) error {
	for _, update := range updates {
		_, err := store.db.Exec(
			`INSERT INTO question_grade_overrides (question_id, student_id, is_manual_grade, new_grade)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (student_id, question_id) DO UPDATE SET is_manual_grade = $3, new_grade = $4`,
			update.QuestionId, update.StudentId, update.IsManualGrade, update.NewScore,
		)
		if err != nil {
			return err
		}
	}
	return nil
}

func (store PostgresStore) CreateDefaultSubmission(userId uuid.UUID, questionId uuid.UUID, defaultCode string) (uuid.UUID, error) {
	submissionId := uuid.New()
	err := store.db.Get(
		&submissionId,
		`INSERT INTO student_submissions (id, user_id, question_id, code, updated_at)
		 VALUES ($1, $2, $3, $4, NOW())
		 ON CONFLICT (user_id, question_id)
		 DO UPDATE SET user_id = EXCLUDED.user_id
		 RETURNING id`,
		submissionId, userId, questionId, defaultCode,
	)
	if err != nil {
		return uuid.UUID{}, err
	}
	return submissionId, nil
}

func (store PostgresStore) GetClassroomGrades(classroomId uuid.UUID) (models.ClassroomGradesResult, error) {
	result := models.ClassroomGradesResult{Grades: make([]models.StudentAverageGrade, 0)}
	err := store.db.Select(&result.Grades, `
		WITH question_points AS (
			SELECT q.id AS question_id, COALESCE(SUM(t.points), 0) AS max_points
			FROM assignments a
			JOIN questions q ON q.assignment_id = a.id
			LEFT JOIN testcases t ON t.question_id = q.id
			WHERE a.classroom_id = $1
			GROUP BY q.id
		),
		testcase_scores AS (
			SELECT tg.student_id, t.question_id, SUM(tg.score) AS score
			FROM assignments a
			JOIN questions q ON q.assignment_id = a.id
			JOIN testcases t ON t.question_id = q.id
			JOIN testcase_grades tg ON tg.testcase_id = t.id
			WHERE a.classroom_id = $1
			GROUP BY tg.student_id, t.question_id
		)
		SELECT u.id AS student_id,
		       u.first_name || ' ' || u.last_name AS student_name,
		       COALESCE(
		           100.0 * SUM(CASE WHEN qgo.is_manual_grade
		                            THEN COALESCE(qgo.new_grade, 0)
		                            ELSE COALESCE(ts.score, 0) END)
		           / NULLIF(SUM(COALESCE(qp.max_points, 0)), 0),
		           0
		       )::double precision AS average_grade
		FROM user_classroom_matching ucm
		JOIN users u ON u.id = ucm.user_id
		LEFT JOIN assignments a ON a.classroom_id = ucm.classroom_id
		LEFT JOIN questions q ON q.assignment_id = a.id
		LEFT JOIN question_points qp ON qp.question_id = q.id
		LEFT JOIN testcase_scores ts ON ts.student_id = u.id AND ts.question_id = q.id
		LEFT JOIN question_grade_overrides qgo ON qgo.student_id = u.id AND qgo.question_id = q.id
		WHERE ucm.classroom_id = $1 AND ucm.user_role IN ('student', 'assistant')
		GROUP BY u.id, u.first_name, u.last_name
		ORDER BY MIN(CASE ucm.user_role WHEN 'student' THEN 0 ELSE 1 END),
		         u.last_name, u.first_name, u.id
	`, classroomId)
	if err != nil {
		return models.ClassroomGradesResult{}, err
	}
	return result, nil
}

func (store PostgresStore) GetClassroomGradeSummary(classroomId uuid.UUID) (models.ClassroomGradeSummaryResult, error) {
	result := models.ClassroomGradeSummaryResult{Scores: make([]models.ClassroomGradeSummaryScore, 0)}
	err := store.db.Select(&result.Scores, `
		WITH question_scores AS (
			SELECT a.id AS assignment_id,
			       u.id AS student_id,
			       q.id AS question_id,
			       CASE WHEN COALESCE(qgo.is_manual_grade, false)
			            THEN COALESCE(qgo.new_grade, 0)
			            ELSE COALESCE(SUM(tg.score), 0) END AS score
			FROM assignments a
			JOIN questions q ON q.assignment_id = a.id
			JOIN user_classroom_matching ucm
			  ON ucm.classroom_id = a.classroom_id
			 AND ucm.user_role IN ('student', 'assistant')
			JOIN users u ON u.id = ucm.user_id
			LEFT JOIN testcases t ON t.question_id = q.id
			LEFT JOIN testcase_grades tg
			  ON tg.testcase_id = t.id AND tg.student_id = u.id
			LEFT JOIN question_grade_overrides qgo
			  ON qgo.question_id = q.id AND qgo.student_id = u.id
			WHERE a.classroom_id = $1
			GROUP BY a.id, u.id, q.id, qgo.is_manual_grade, qgo.new_grade
		)
		SELECT u.id AS student_id,
		       a.id AS assignment_id,
		       COALESCE(SUM(qs.score), 0)::integer AS score
		FROM assignments a
		JOIN user_classroom_matching ucm
		  ON ucm.classroom_id = a.classroom_id
		 AND ucm.user_role IN ('student', 'assistant')
		JOIN users u ON u.id = ucm.user_id
		LEFT JOIN question_scores qs
		  ON qs.assignment_id = a.id AND qs.student_id = u.id
		WHERE a.classroom_id = $1
		GROUP BY u.id, a.id
		ORDER BY u.id, a.sort_index, a.id
	`, classroomId)
	if err != nil {
		return models.ClassroomGradeSummaryResult{}, err
	}
	return result, nil
}

func (store PostgresStore) GetQuestionGrades(classroomId uuid.UUID, questionId uuid.UUID) (models.QuestionGradesResult, error) {
	result := models.QuestionGradesResult{
		QuestionId: questionId,
		Grades:     make([]models.StudentQuestionGrade, 0),
	}

	err := store.db.QueryRowx(`
		SELECT q.header AS question_name, COALESCE(SUM(t.points), 0) AS max_points
		FROM questions q
		JOIN assignments a ON a.id = q.assignment_id
		LEFT JOIN testcases t ON t.question_id = q.id
		WHERE q.id = $1 AND a.classroom_id = $2
		GROUP BY q.id, q.header
	`, questionId, classroomId).Scan(&result.QuestionName, &result.MaxPoints)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.QuestionGradesResult{}, fmt.Errorf("question not found in classroom")
		}
		return models.QuestionGradesResult{}, err
	}

	err = store.db.Select(&result.Grades, `
		WITH testcase_scores AS (
			SELECT tg.student_id, COALESCE(SUM(tg.score), 0) AS score
			FROM testcases t
			JOIN testcase_grades tg ON tg.testcase_id = t.id
			WHERE t.question_id = $2
			GROUP BY tg.student_id
		)
		SELECT u.id AS student_id,
		       u.first_name || ' ' || u.last_name AS student_name,
		       CASE WHEN qgo.is_manual_grade THEN COALESCE(qgo.new_grade, 0)
		            ELSE COALESCE(ts.score, 0) END AS score,
		       ss.id AS submission_id
		FROM user_classroom_matching ucm
		JOIN users u ON u.id = ucm.user_id
		LEFT JOIN testcase_scores ts ON ts.student_id = u.id
		LEFT JOIN question_grade_overrides qgo
		       ON qgo.student_id = u.id AND qgo.question_id = $2
		LEFT JOIN student_submissions ss
		       ON ss.user_id = u.id AND ss.question_id = $2
		WHERE ucm.classroom_id = $1 AND ucm.user_role IN ('student', 'assistant')
		ORDER BY CASE ucm.user_role WHEN 'student' THEN 0 ELSE 1 END,
		         u.last_name, u.first_name, u.id
	`, classroomId, questionId)
	if err != nil {
		return models.QuestionGradesResult{}, err
	}

	return result, nil
}

func (store PostgresStore) GetSubmissionDetails(classroomId uuid.UUID, submissionId uuid.UUID) (models.SubmissionDetails, error) {
	var result models.SubmissionDetails
	err := store.db.Get(&result, `
		SELECT ss.id AS submission_id,
		       ss.code,
		       ss.feedback_full AS console_output,
		       COALESCE((
		           SELECT SUM(tg.score)
		           FROM testcases t
		           LEFT JOIN testcase_grades tg
		                  ON tg.testcase_id = t.id AND tg.student_id = ss.user_id
		           WHERE t.question_id = ss.question_id
		       ), 0) AS automatic_score,
		       COALESCE(qgo.is_manual_grade, false) AS is_manual_grade,
		       COALESCE(qgo.new_grade, 0) AS manual_grade,
		       ss.status
		FROM student_submissions ss
		JOIN questions q ON q.id = ss.question_id
		JOIN assignments a ON a.id = q.assignment_id
		LEFT JOIN question_grade_overrides qgo
		       ON qgo.student_id = ss.user_id AND qgo.question_id = ss.question_id
		WHERE ss.id = $1 AND a.classroom_id = $2
	`, submissionId, classroomId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.SubmissionDetails{}, fmt.Errorf("submission not found in classroom")
		}
		return models.SubmissionDetails{}, err
	}
	return result, nil
}

func (store PostgresStore) GetStudentAssignmentGrades(classroomId uuid.UUID, assignmentId uuid.UUID, studentId uuid.UUID) (models.StudentAssignmentGradesResult, error) {
	result := models.StudentAssignmentGradesResult{
		StudentId:    studentId,
		AssignmentId: assignmentId,
		Grades:       make([]models.AssignmentQuestionGrade, 0),
	}

	err := store.db.Get(&result.AssignmentName, `
		SELECT a.name
		FROM assignments a
		JOIN user_classroom_matching ucm ON ucm.classroom_id = a.classroom_id
		WHERE a.id = $2
		  AND a.classroom_id = $1
		  AND ucm.user_id = $3
		  AND ucm.user_role IN ('student', 'assistant')
		LIMIT 1
	`, classroomId, assignmentId, studentId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.StudentAssignmentGradesResult{}, fmt.Errorf("assignment or student not found in classroom")
		}
		return models.StudentAssignmentGradesResult{}, err
	}

	err = store.db.Select(&result.Grades, `
		SELECT q.id AS question_id,
		       q.header AS question_name,
		       COALESCE(SUM(t.points), 0) AS max_points,
		       CASE WHEN qgo.is_manual_grade THEN COALESCE(qgo.new_grade, 0)
		            ELSE COALESCE(SUM(tg.score), 0) END AS score,
		       ss.id AS submission_id
		FROM questions q
		LEFT JOIN testcases t ON t.question_id = q.id
		LEFT JOIN testcase_grades tg
		       ON tg.testcase_id = t.id AND tg.student_id = $2
		LEFT JOIN question_grade_overrides qgo
		       ON qgo.question_id = q.id AND qgo.student_id = $2
		LEFT JOIN LATERAL (
			SELECT student_submissions.id
			FROM student_submissions
			WHERE student_submissions.question_id = q.id
			  AND student_submissions.user_id = $2
			ORDER BY student_submissions.updated_at DESC, student_submissions.id DESC
			LIMIT 1
		) ss ON TRUE
		WHERE q.assignment_id = $1
		GROUP BY q.id, q.header, q.sort_index, qgo.is_manual_grade, qgo.new_grade, ss.id
		ORDER BY q.sort_index, q.id
	`, assignmentId, studentId)
	if err != nil {
		return models.StudentAssignmentGradesResult{}, err
	}

	return result, nil
}

func (store PostgresStore) GetAssignmentCodeDownload(classroomId uuid.UUID, assignmentId uuid.UUID) (models.AssignmentCodeDownloadResult, error) {
	result := models.AssignmentCodeDownloadResult{
		Questions: make([]models.AssignmentQuestionCode, 0),
	}
	rows, err := store.db.Queryx(`
		SELECT q.id AS question_id,
		       q.header AS question_name,
		       q.sort_index,
		       q.prog_lang,
		       u.id AS student_id,
		       COALESCE(u.first_name, '') || ' ' || COALESCE(u.last_name, '') AS student_name,
		       ss.code
		FROM assignments a
		LEFT JOIN questions q ON q.assignment_id = a.id
		LEFT JOIN user_classroom_matching ucm
		       ON ucm.classroom_id = a.classroom_id
		      AND ucm.user_role IN ('student', 'assistant')
		LEFT JOIN users u ON u.id = ucm.user_id
		LEFT JOIN student_submissions ss
		       ON ss.question_id = q.id AND ss.user_id = u.id
		WHERE a.id = $1 AND a.classroom_id = $2
		ORDER BY q.sort_index, q.id,
		         CASE ucm.user_role WHEN 'student' THEN 0 WHEN 'assistant' THEN 1 ELSE 2 END,
		         u.last_name, u.first_name, u.id
	`, assignmentId, classroomId)
	if err != nil {
		return models.AssignmentCodeDownloadResult{}, err
	}
	defer rows.Close()

	questionIndexes := make(map[uuid.UUID]int)
	assignmentFound := false
	for rows.Next() {
		assignmentFound = true
		var questionIdRaw, studentIdRaw, questionName, progLang, studentName, code sql.NullString
		var sortIndex sql.NullInt64
		if err := rows.Scan(&questionIdRaw, &questionName, &sortIndex, &progLang, &studentIdRaw, &studentName, &code); err != nil {
			return models.AssignmentCodeDownloadResult{}, err
		}
		if !questionIdRaw.Valid {
			continue
		}

		questionId, err := uuid.Parse(questionIdRaw.String)
		if err != nil {
			return models.AssignmentCodeDownloadResult{}, err
		}
		questionIndex, exists := questionIndexes[questionId]
		if !exists {
			questionIndex = len(result.Questions)
			questionIndexes[questionId] = questionIndex
			result.Questions = append(result.Questions, models.AssignmentQuestionCode{
				QuestionId:   questionId,
				QuestionName: questionName.String,
				SortIndex:    uint8(sortIndex.Int64),
				ProgLang:     models.ProgLang(progLang.String),
				Students:     make([]models.AssignmentStudentCode, 0),
			})
		}

		if studentIdRaw.Valid {
			studentId, err := uuid.Parse(studentIdRaw.String)
			if err != nil {
				return models.AssignmentCodeDownloadResult{}, err
			}
			var source *string
			if code.Valid {
				codeValue := code.String
				source = &codeValue
			}
			result.Questions[questionIndex].Students = append(result.Questions[questionIndex].Students, models.AssignmentStudentCode{
				StudentId:   studentId,
				StudentName: studentName.String,
				Code:        source,
			})
		}
	}
	if err := rows.Err(); err != nil {
		return models.AssignmentCodeDownloadResult{}, err
	}
	if !assignmentFound {
		return models.AssignmentCodeDownloadResult{}, fmt.Errorf("assignment not found in classroom")
	}
	return result, nil
}

func (store PostgresStore) SetSubmissionStatus(submissionId uuid.UUID, status models.SubmissionStatus) error {
	_, err := store.db.Exec(
		"UPDATE student_submissions SET status = $2 WHERE id = $1",
		submissionId, status,
	)
	return err
}

func (store PostgresStore) GetSubmissionStatuses(submissionIds []uuid.UUID, userId uuid.UUID, isPrivileged bool) ([]models.SubmissionStatusResult, error) {
	var rows []struct {
		Id         uuid.UUID `db:"id"`
		Status     string    `db:"status"`
		Feedback   string    `db:"feedback"`
		UserId     uuid.UUID `db:"user_id"`
		QuestionId uuid.UUID `db:"question_id"`
	}
	err := store.db.Select(&rows,
		"SELECT id, status, feedback, user_id, question_id FROM student_submissions WHERE id = ANY($1) AND ($2 OR user_id = $3)",
		pq.Array(submissionIds), isPrivileged, userId,
	)
	if err != nil {
		return nil, err
	}

	results := make([]models.SubmissionStatusResult, 0, len(rows))
	for _, row := range rows {
		score, _ := store.GetStudentQuestionGrade(row.UserId, row.QuestionId)
		results = append(results, models.SubmissionStatusResult{
			SubmissionId:  row.Id,
			Status:        row.Status,
			Score:         int(score),
			ConsoleOutput: row.Feedback,
		})
	}
	return results, nil
}

// RecordSubmissionAttempt appends a single grade-run entry to a student's
// submission history. History is metadata-only: no code snapshot is stored.
func (store PostgresStore) RecordSubmissionAttempt(userId uuid.UUID, questionId uuid.UUID, submittedAt time.Time, score int, status models.SubmissionStatus) error {
	_, err := store.db.Exec(
		"INSERT INTO submission_attempts (user_id, question_id, submitted_at, score, status) VALUES ($1, $2, $3, $4, $5)",
		userId, questionId, submittedAt, score, status,
	)
	return err
}

// GetSubmissionAttempts returns a student's grade-run history for a question,
// newest first, with is_late computed against the assignment's due date.
func (store PostgresStore) GetSubmissionAttempts(userId uuid.UUID, questionId uuid.UUID) ([]models.SubmissionAttempt, error) {
	attempts := make([]models.SubmissionAttempt, 0)
	err := store.db.Select(&attempts, `
		SELECT sa.id, sa.submitted_at, sa.score, sa.status,
		       (sa.submitted_at > a.due_at) AS is_late
		FROM submission_attempts sa
		JOIN questions q   ON q.id = sa.question_id
		JOIN assignments a ON a.id = q.assignment_id
		WHERE sa.user_id = $1 AND sa.question_id = $2
		ORDER BY sa.submitted_at DESC
	`, userId, questionId)
	if err != nil {
		return nil, err
	}
	return attempts, nil
}

// GetSubmissionStatusById returns the current status of a submission row.
func (store PostgresStore) GetSubmissionStatusById(submissionId uuid.UUID) (models.SubmissionStatus, error) {
	var status string
	err := store.db.Get(&status,
		"SELECT status FROM student_submissions WHERE id = $1",
		submissionId,
	)
	if err != nil {
		return "", err
	}
	return status, nil
}

func (store PostgresStore) UpdateSolutionCode(questionId uuid.UUID, code string) error {
	_, err := store.db.Exec(
		"UPDATE questions SET solution_code = $2, updated_at = NOW() WHERE id = $1",
		questionId, code,
	)
	return err
}

func (store PostgresStore) CreateSolutionTestRun(runId uuid.UUID, questionId uuid.UUID) error {
	// Cleanup: a question only ever has its most recent run, so drop any
	// earlier runs for this question before creating the new one.
	if _, err := store.db.Exec("DELETE FROM solution_test_runs WHERE question_id = $1", questionId); err != nil {
		return err
	}
	_, err := store.db.Exec(
		"INSERT INTO solution_test_runs (id, question_id, status, results) VALUES ($1, $2, 'running', '[]'::JSONB)",
		runId, questionId,
	)
	return err
}

func (store PostgresStore) GetSolutionTestRun(runId uuid.UUID) (models.SolutionTestRun, error) {
	var run models.SolutionTestRun
	err := store.db.Get(
		&run,
		"SELECT id, question_id, status, results FROM solution_test_runs WHERE id = $1",
		runId,
	)
	if err != nil {
		return models.SolutionTestRun{}, err
	}
	return run, nil
}

func (store PostgresStore) SetSolutionTestRunStatus(runId uuid.UUID, status models.SubmissionStatus) error {
	_, err := store.db.Exec(
		"UPDATE solution_test_runs SET status = $2, updated_at = NOW() WHERE id = $1",
		runId, status,
	)
	return err
}

func (store PostgresStore) GetUserRole(user string, classroomId uuid.UUID) (models.UserRole, error) {
	userInfo, err := store.GetUserInfo(user)
	if err != nil {
		return "", err
	}
	var role models.UserRole
	err = store.db.Get(&role, "SELECT user_role FROM user_classroom_matching WHERE user_id=$1 AND classroom_id=$2", userInfo.Id, classroomId)
	return role, err
}
