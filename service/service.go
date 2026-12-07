package service

import (
	"github.com/UDCS/Autograder/models"
	"github.com/UDCS/Autograder/repository"
	"github.com/UDCS/Autograder/utils/config"
	"github.com/google/uuid"
)

type App interface {
	// Auth
	CreateInvitation(jwksToken string, invitation models.Invitation) (*models.Invitation, error)
	sendInviteLink(invitation models.Invitation, token string) error
	InviteAdmin(invitation models.Invitation) (*models.Invitation, error)
	SignUp(user models.UserWithInvitation, session models.Session) (*models.JWTTokens, error)
	Login(user models.UserWithPassword, session models.Session) (*models.JWTTokens, error)
	Logout(sessionId uuid.UUID) error
	PasswordResetRequest(jwksToken string) error
	PasswordResetRequestByEmail(userEmail string) error
	PasswordReset(details models.NewPasswordDetails, session models.Session) (*models.JWTTokens, error)
	RefreshToken(tokenString string) (*models.JWTTokens, error)
	IsValidLogin(jwksToken string) bool
	ValidInvite(inviteId uuid.UUID, token string) bool
	ValidPasswordReset(requestId uuid.UUID, tokenString string) bool
	GetUserName(jwksToken string) (*models.UserName, error)
	GetRole(jwksToken string) (models.UserRole, error)
	// Classroom
	CreateClassroom(jwksToken string, classroom models.Classroom) (*models.Classroom, error)
	MatchUserToClassroom(jwksToken string, userId string, role string, classroomId uuid.UUID) error
	EditClassroom(jwksToken string, request models.EditClassroomRequest) error
	DeleteClassroom(jwksToken string, request models.DeleteClassroomRequest) error
	GetClassroomsOfUser(jwksToken string) ([]models.Classroom, error)
	GetClassroom(jwksToken string, classroomId uuid.UUID) (models.Classroom, error)
	GetClassroomStudents(jwksToken string, classroomId uuid.UUID) ([]models.UserInClassroom, error)
	EditClassroomStudents(jwksToken string, classroomId uuid.UUID, newUsers []models.UserInClassroom) ([]models.UserInClassroom, error)
	DeleteClassroomStudent(jwksToken string, classroomId uuid.UUID, user models.UserInClassroom) error
	ChangeUserInfo(jwksToken string, request models.ChangeUserInfoRequest) error
	GetUserRole(jwksToken string, roomId uuid.UUID) (models.UserRole, error)
	// Grades
	GetClassroomGrades(jwksToken string, classroomId uuid.UUID) (models.ClassroomGradesResult, error)
	GetClassroomGradeSummary(jwksToken string, classroomId uuid.UUID) (models.ClassroomGradeSummaryResult, error)
	GetQuestionGrades(jwksToken string, classroomId uuid.UUID, questionId uuid.UUID) (models.QuestionGradesResult, error)
	GetSubmissionDetails(jwksToken string, classroomId uuid.UUID, submissionId uuid.UUID) (models.SubmissionDetails, error)
	GetStudentAssignmentGrades(jwksToken string, classroomId uuid.UUID, assignmentId uuid.UUID, studentId uuid.UUID) (models.StudentAssignmentGradesResult, error)
	GetAssignmentCodeDownload(jwksToken string, classroomId uuid.UUID, assignmentId uuid.UUID) (models.AssignmentCodeDownloadResult, error)
	UpdateClassroomGrades(jwksToken string, classroomId uuid.UUID, request models.UpdateClassroomGradesRequest) error
	GetSubmissionStatuses(jwksToken string, submissionIds []uuid.UUID) ([]models.SubmissionStatusResult, error)
	// Assignments
	GetViewAssignments(jwksToken string, classroomId uuid.UUID) ([]models.Assignment, error)
	GetVerboseAssignments(jwksToken string, classroomId uuid.UUID) ([]models.Assignment, error)
	SetVerboseAssignments(jwksToken string, assignments []models.Assignment) error
	SetVerboseQuestions(jwksToken string, questions []models.Question) error
	DeleteAssignment(jwksToken string, assignmentId uuid.UUID) error
	DeleteQuestion(jwksToken string, questionId uuid.UUID) error
	DeleteTestcase(jwksToken string, testcaseId uuid.UUID) error
	GetAssignment(jwksToken string, assignmentId uuid.UUID) (models.Assignment, error)
	UpdateSubmissionCode(jwksToken string, request models.UpdateSubmissionRequest) error
	// Grader
	GradeSubmission(jwksToken string, questionId uuid.UUID, targetUserId *uuid.UUID, code *string) (uuid.UUID, error)
	GetSubmissionHistory(jwksToken string, questionId uuid.UUID, studentId uuid.UUID) ([]models.SubmissionAttempt, error)
	RunSolutionTests(jwksToken string, questionId uuid.UUID, testcaseId *uuid.UUID, solutionCode string) (uuid.UUID, error)
	GetSolutionTestRun(jwksToken string, runId uuid.UUID) (models.SolutionTestRunResult, error)
}

type GraderApp struct {
	store      repository.Datastore
	authConfig *config.Auth
}

func New(store repository.Datastore, authConfig *config.Auth) *GraderApp {
	return &GraderApp{
		store,
		authConfig,
	}
}
