package service

import (
	"github.com/azmiagr/lms-project/entity"
	"github.com/azmiagr/lms-project/internal/repository"
	"github.com/azmiagr/lms-project/model"
	"github.com/azmiagr/lms-project/pkg/database/mariadb"
	apperrors "github.com/azmiagr/lms-project/pkg/errors"
	"github.com/azmiagr/lms-project/pkg/supabase"
	"github.com/azmiagr/lms-project/pkg/utils"
	"log"
	"math"
	"mime/multipart"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ICourseService interface {
	CreateCourse(userID uuid.UUID, param *model.CreateCourseRequest, file *multipart.FileHeader) (*model.CourseResponse, error)
	BrowseCourses(userID uuid.UUID, param *model.BrowseCourseRequest) (*model.BrowseCourseResponse, error)
	EnrollCourse(userID uuid.UUID, param *model.EnrollCourseRequest) (*model.EnrollCourseResponse, error)
	GetMyEnrolledCourses(userID uuid.UUID) (*model.MyEnrolledCourseResponse, error)
	GetCourseDetails(userID, courseID uuid.UUID) (*model.CourseDetailResponse, error)
	GetMyTeachingCourses(teacherID uuid.UUID) (*model.MyTeachingCoursesResponse, error)
	AddCoTeacher(currentTeacherID uuid.UUID, courseID uuid.UUID, param *model.AddCoTeacherRequest) (*model.AddCoTeacherResponse, error)
	UpdateCourse(teacherID uuid.UUID, courseID uuid.UUID, file *multipart.FileHeader, param *model.UpdateCourseRequest) (*model.UpdateCourseResponse, error)
	DeleteCourse(teacherID uuid.UUID, courseID uuid.UUID) error
	GetEnrolledStudents(teacherID, courseID uuid.UUID, param *model.GetEnrolledStudentRequest) (*model.GetEnrolledStudentResponse, error)
}

type CourseService struct {
	db                *gorm.DB
	supabase          supabase.Interface
	courseRepo        repository.ICourseRepository
	topicRepo         repository.ITopicRepository
	contentRepo       repository.IContentRepository
	examRepo          repository.IExamRepository
	elearningUserRepo repository.IELearningUserRepository
	noteRepo          repository.INoteRepository
}

func NewCourseService(courseRepo repository.ICourseRepository, supabase supabase.Interface, topicRepo repository.ITopicRepository, contentRepo repository.IContentRepository, examRepo repository.IExamRepository, elearningUserRepo repository.IELearningUserRepository, noteRepo repository.INoteRepository) ICourseService {
	return &CourseService{
		db:                mariadb.Connection,
		courseRepo:        courseRepo,
		supabase:          supabase,
		topicRepo:         topicRepo,
		contentRepo:       contentRepo,
		examRepo:          examRepo,
		elearningUserRepo: elearningUserRepo,
		noteRepo:          noteRepo,
	}
}

func (s *CourseService) CreateCourse(userID uuid.UUID, param *model.CreateCourseRequest, file *multipart.FileHeader) (*model.CourseResponse, error) {
	imageURL, err := s.supabase.UploadFile(file)
	if err != nil {
		return nil, apperrors.InternalServer("failed to upload file")
	}

	tx := s.db.Begin()
	defer tx.Rollback()

	var code string
	for {
		code = utils.GenerateEnrollmentCode()

		_, err := s.courseRepo.GetCourseByEnrollmentCode(tx, code)
		if err == gorm.ErrRecordNotFound {
			break
		}
	}

	course := &entity.Course{
		CourseID:       uuid.New(),
		Name:           param.Name,
		Description:    param.Description,
		EnrollmentCode: code,
		ImageURL:       imageURL,
	}

	err = s.courseRepo.CreateCourse(tx, course)
	if err != nil {
		return nil, apperrors.InternalServer("failed to create course")
	}

	err = s.courseRepo.AssignTeacherToCourse(tx, course.CourseID, userID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to assign teacher to course")
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.CourseResponse{
		CourseID:       course.CourseID,
		Name:           course.Name,
		Description:    course.Description,
		ImageURL:       course.ImageURL,
		EnrollmentCode: course.EnrollmentCode,
		CreatedAt:      course.CreatedAt,
	}, nil
}

func (s *CourseService) BrowseCourses(userID uuid.UUID, param *model.BrowseCourseRequest) (*model.BrowseCourseResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	if param.Page < 1 {
		param.Page = 1
	}

	if param.PerPage < 1 {
		param.PerPage = 20
	}

	if param.PerPage > 100 {
		param.PerPage = 100
	}

	courses, total, err := s.courseRepo.GetAllCourse(tx, param.Page, param.PerPage, param.Search)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get courses")
	}

	var courseCards []model.CourseCard
	for _, course := range courses {
		studentCount, err := s.courseRepo.CountEnrolledStudents(tx, course.CourseID)
		if err != nil {
			studentCount = 0
		}

		isEnrolled, err := s.courseRepo.IsUserEnrolled(tx, course.CourseID, userID)
		if err != nil {
			isEnrolled = false
		}

		var progressPercentage *float64
		if isEnrolled {
			progress, err := s.courseRepo.GetCourseProgress(tx, course.CourseID, userID)
			if err == nil {
				progressPercentage = &progress
				*progressPercentage = math.Round(*progressPercentage)
			}
		}

		courseCards = append(courseCards, model.CourseCard{
			CourseID:           course.CourseID,
			Name:               course.Name,
			Description:        course.Description,
			ImageURL:           course.ImageURL,
			StudentCount:       studentCount,
			IsEnrolled:         isEnrolled,
			ProgressPercentage: progressPercentage,
			CreatedAt:          course.CreatedAt,
		})
	}

	totalPages := (total + param.PerPage - 1) / param.PerPage

	return &model.BrowseCourseResponse{
		Courses: courseCards,
		Pagination: model.PaginationMetadata{
			CurrentPage: param.Page,
			PerPage:     param.PerPage,
			TotalItems:  total,
			TotalPages:  totalPages,
		},
	}, nil

}

func (s *CourseService) EnrollCourse(userID uuid.UUID, param *model.EnrollCourseRequest) (*model.EnrollCourseResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	if len(param.EnrollmentCode) != 6 {
		return nil, apperrors.BadRequest("enrollment code must be 6 characters")
	}

	course, err := s.courseRepo.GetCourseByEnrollmentCode(tx, param.EnrollmentCode)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("course not found")
		}
		return nil, apperrors.InternalServer("failed to get course by enrollment code")
	}

	elearningUser, err := s.elearningUserRepo.GetELearningUser(tx, model.UserParam{
		ElearningUserID: userID,
	})
	if err != nil {
		return nil, apperrors.InternalServer("failed to get user")
	}

	role, err := s.elearningUserRepo.GetELearningRole(tx, model.UserParam{
		RoleID: elearningUser.RoleID,
	})
	if err != nil {
		return nil, apperrors.InternalServer("failed to get user role")
	}

	switch role.RoleName {
	case "teacher":
		isTeaching, err := s.courseRepo.IsUserTeaching(tx, course.CourseID, userID)
		if err != nil {
			return nil, apperrors.InternalServer("failed to check teaching status")
		}

		if isTeaching {
			return nil, apperrors.BadRequest("already teaching this course")
		}

		err = s.courseRepo.AssignTeacherToCourse(tx, course.CourseID, userID)
		if err != nil {
			return nil, apperrors.InternalServer("failed to add as co-teacher")
		}
	case "student":
		isEnrolled, err := s.courseRepo.IsUserEnrolled(tx, course.CourseID, userID)
		if err != nil {
			return nil, apperrors.InternalServer("failed to check enrollment status")
		}

		if isEnrolled {
			return nil, apperrors.BadRequest("already enrolled in this course")
		}

		err = s.courseRepo.EnrollStudent(tx, course.CourseID, userID)
		if err != nil {
			return nil, apperrors.InternalServer("failed to enroll student")
		}
	default:
		return nil, apperrors.BadRequest("invalid role for course enrollment")
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.EnrollCourseResponse{
		CourseID:       course.CourseID,
		Name:           course.Name,
		Description:    course.Description,
		ImageURL:       course.ImageURL,
		EnrollmentCode: course.EnrollmentCode,
		EnrolledAt:     time.Now(),
	}, nil
}

func (s *CourseService) GetMyEnrolledCourses(userID uuid.UUID) (*model.MyEnrolledCourseResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	courses, err := s.courseRepo.GetMyEnrolledCourses(tx, userID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get enrolled courses")
	}

	var enrolledCourses []model.EnrolledCourseCard
	for _, course := range courses {
		progressPercentage, err := s.courseRepo.GetCourseProgress(tx, course.CourseID, userID)
		if err != nil {
			progressPercentage = 0
		} else {
			progressPercentage = math.Round(progressPercentage)
		}

		isCompleted := progressPercentage >= 100

		enrolledCourses = append(enrolledCourses, model.EnrolledCourseCard{
			CourseID:           course.CourseID,
			Name:               course.Name,
			Description:        course.Description,
			ImageURL:           course.ImageURL,
			ProgressPercentage: progressPercentage,
			EnrolledAt:         course.CreatedAt,
			IsCompleted:        isCompleted,
		})
	}

	return &model.MyEnrolledCourseResponse{
		Courses: enrolledCourses,
		Total:   len(enrolledCourses),
	}, nil
}

func (s *CourseService) GetCourseDetails(userID, courseID uuid.UUID) (*model.CourseDetailResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	course, err := s.courseRepo.GetCourse(tx, model.GetCourse{
		CourseID: courseID,
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("course not found")
		}
		return nil, apperrors.InternalServer("failed to get course details")
	}

	user, err := s.elearningUserRepo.GetELearningUser(tx, model.UserParam{
		ElearningUserID: userID,
	})
	if err != nil {
		return nil, apperrors.InternalServer("failed to get user details")
	}

	role, err := s.elearningUserRepo.GetELearningRole(tx, model.UserParam{
		RoleID: user.RoleID,
	})
	if err != nil {
		return nil, apperrors.InternalServer("failed to get user role")
	}
	var enrollmentCode *string
	enrollmentCode = &course.EnrollmentCode

	if role.RoleName == "student" {
		enrollmentCode = nil
		isEnrolled, err := s.courseRepo.IsUserEnrolled(tx, courseID, userID)
		if err != nil {
			return nil, apperrors.InternalServer("failed to check enrollment status")
		}

		if !isEnrolled {
			return nil, apperrors.Forbidden("you are not enrolled in this course")
		}
	}

	var isTeaching bool
	if role.RoleName == "teacher" {
		isTeaching, err = s.courseRepo.IsUserTeaching(tx, courseID, userID)
		if err != nil {
			return nil, apperrors.InternalServer("failed to check teaching status")
		}
	}

	topics, err := s.topicRepo.GetTopicByCourseID(tx, courseID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get topics")
	}

	var topicsWithContent []model.TopicWithContents
	totalContent := 0
	completedContents := 0

	for i, topic := range topics {
		contents, err := s.contentRepo.GetContentByTopicID(tx, topic.TopicID)
		if err != nil {
			continue
		}

		var contentIDs []uuid.UUID
		for _, content := range contents {
			contentIDs = append(contentIDs, content.ContentID)
		}

		completedIDs, _ := s.contentRepo.GetCompletedContentIDs(tx, userID, contentIDs)
		completedMap := make(map[uuid.UUID]bool)
		for _, id := range completedIDs {
			completedMap[id] = true
		}

		var contentInfos []model.ContentSummary
		topicCompletedCount := 0
		for _, content := range contents {
			isCompleted := completedMap[content.ContentID]
			if isCompleted {
				topicCompletedCount++
				completedContents++
			}
			totalContent++

			contentInfos = append(contentInfos, model.ContentSummary{
				ContentID:   content.ContentID,
				Title:       content.Title,
				Type:        content.Type,
				Sequence:    content.Sequence,
				IsCompleted: isCompleted,
			})
		}

		completionStatus := "unlocked"
		if topicCompletedCount == len(contents) && len(contents) > 0 {
			completionStatus = "completed"
		} else if topicCompletedCount > 0 {
			completionStatus = "in_progress"
		}

		status := "locked"
		if i == 0 {
			status = completionStatus
		} else if len(topicsWithContent) > 0 {
			prevTopic := topicsWithContent[len(topicsWithContent)-1]
			if prevTopic.Status == "completed" {
				status = completionStatus
			}
		}

		if isTeaching {
			status = completionStatus
		}

		topicsWithContent = append(topicsWithContent, model.TopicWithContents{
			TopicID:       topic.TopicID,
			Title:         topic.Name,
			Description:   topic.Description,
			TotalContents: totalContent,
			Sequence:      topic.Sequence,
			Status:        status,
			Contents:      contentInfos,
		})
	}

	currentExp := completedContents * 10
	totalExp := totalContent * 10
	percentage := 0.0
	if totalExp > 0 {
		percentage = float64(currentExp) / float64(totalExp) * 100
		percentage = math.Round(percentage)
	}

	var teachersInfos []model.UserInfo
	teachers, _ := s.courseRepo.GetCourseTeachers(tx, courseID)
	for _, teacher := range teachers {
		teachersInfos = append(teachersInfos, model.UserInfo{
			UserID: teacher.ElearningUserID,
			Name:   teacher.FirstName + " " + teacher.LastName,
		})
	}

	var participantInfos []model.UserInfo
	participants, total, _ := s.courseRepo.GetCourseParticipants(tx, courseID, 3)
	for _, participant := range participants {
		participantInfos = append(participantInfos, model.UserInfo{
			UserID: participant.ElearningUserID,
			Name:   participant.FirstName + " " + participant.LastName,
		})
	}

	var examInfo *model.ExamInfo
	exam, err := s.examRepo.GetExamByCourseID(tx, courseID)
	if err == nil {
		status := "locked"
		var userScore *float64

		totalAttempts, _ := s.examRepo.CountUserExamAttempts(tx, exam.ExamID, userID)
		attemptsLeft := max(exam.MaxAttempts-totalAttempts, 0)

		attempt, err := s.examRepo.GetUserExamAttempt(tx, exam.ExamID, userID)
		if err == nil {
			score := attempt.Score
			userScore = score
			status = "completed"
			if *score >= exam.PassingScore {
				status = "passed"
			} else {
				status = "failed"
			}
		} else {
			allCompleted := true
			for _, topic := range topicsWithContent {
				if topic.Status != "completed" {
					allCompleted = false
					break
				}
			}
			if allCompleted {
				status = "available"
			}
		}
		examInfo = &model.ExamInfo{
			ExamID:       exam.ExamID,
			Title:        exam.Title,
			Duration:     exam.Duration,
			PassingScore: exam.PassingScore,
			Status:       status,
			UserScore:    userScore,
			AttemptsLeft: attemptsLeft,
		}
	}

	myNotes, _ := s.noteRepo.GetNotesByCourse(tx, courseID, userID)
	if myNotes == nil {
		myNotes = []*model.NoteSummary{}
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.CourseDetailResponse{
		CourseID:    course.CourseID,
		Name:        course.Name,
		Description: course.Description,
		ImageURL:    course.ImageURL,
		Progress: model.ProgressInfo{
			CurrentExp: currentExp,
			TotalExp:   totalExp,
			Percentage: percentage,
		},
		Topics:            topicsWithContent,
		Exam:              examInfo,
		Teachers:          teachersInfos,
		Participants:      participantInfos,
		TotalParticipants: total,
		LastAccessed:      nil,
		MyNotes:           myNotes,
		EnrollmentCode:    enrollmentCode,
	}, nil

}

func (s *CourseService) GetMyTeachingCourses(teacherID uuid.UUID) (*model.MyTeachingCoursesResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	courses, err := s.courseRepo.GetTeachingCourses(tx, teacherID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get teaching courses")
	}

	var teachingCourses []model.TeachingCourseCard
	for _, course := range courses {
		studentCount, err := s.courseRepo.CountEnrolledStudents(tx, course.CourseID)
		if err != nil {
			studentCount = 0
		}

		teachingCourses = append(teachingCourses, model.TeachingCourseCard{
			CourseID:       course.CourseID,
			Name:           course.Name,
			Description:    course.Description,
			ImageURL:       course.ImageURL,
			EnrollmentCode: course.EnrollmentCode,
			StudentCount:   studentCount,
			CreatedAt:      course.CreatedAt,
		})
	}

	return &model.MyTeachingCoursesResponse{
		Courses: teachingCourses,
		Total:   len(teachingCourses),
	}, nil
}

func (s *CourseService) AddCoTeacher(currentTeacherID, courseID uuid.UUID, param *model.AddCoTeacherRequest) (*model.AddCoTeacherResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	if param.TeacherEmail == nil && param.TeacherID == nil {
		return nil, apperrors.BadRequest("teacher email or teacher id is required")
	}

	if param.TeacherEmail != nil && param.TeacherID != nil {
		return nil, apperrors.BadRequest("teacher email or teacher id is required, not both")
	}

	isTeaching, err := s.courseRepo.IsUserTeaching(tx, courseID, currentTeacherID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to check if user is teaching")
	}
	if !isTeaching {
		return nil, apperrors.Forbidden("you are not teaching this course")
	}

	var targetTeacher *entity.ELearningUser
	if param.TeacherID != nil {
		targetTeacher, err = s.elearningUserRepo.GetELearningUser(tx, model.UserParam{
			ElearningUserID: *param.TeacherID,
		})
	} else {
		targetTeacher, err = s.elearningUserRepo.GetELearningUser(tx, model.UserParam{
			Email: *param.TeacherEmail,
		})
	}

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("teacher not found")
		}
		return nil, apperrors.InternalServer("failed to get teacher details")
	}

	role, err := s.elearningUserRepo.GetELearningRole(tx, model.UserParam{
		RoleID: targetTeacher.RoleID,
	})
	if err != nil {
		return nil, apperrors.InternalServer("failed to get teacher role")
	}

	if role.RoleName != "teacher" {
		return nil, apperrors.Forbidden("user is not a teacher")
	}

	isAlreadyTeaching, err := s.courseRepo.IsUserTeaching(tx, courseID, targetTeacher.ElearningUserID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to check if user is teaching")
	}
	if isAlreadyTeaching {
		return nil, apperrors.BadRequest("user is already teaching this course")
	}

	err = s.courseRepo.AssignTeacherToCourse(tx, courseID, targetTeacher.ElearningUserID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to assign teacher to course")
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.AddCoTeacherResponse{
		TeacherID: targetTeacher.ElearningUserID,
		Name:      targetTeacher.FirstName + " " + targetTeacher.LastName,
		Email:     *targetTeacher.Email,
		AddedAt:   time.Now(),
	}, nil
}

func (s *CourseService) UpdateCourse(teacherID, courseID uuid.UUID, file *multipart.FileHeader, param *model.UpdateCourseRequest) (*model.UpdateCourseResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	isTeaching, err := s.courseRepo.IsUserTeaching(tx, courseID, teacherID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to check if user is teaching")
	}
	if !isTeaching {
		return nil, apperrors.Forbidden("you are not teaching this course")
	}

	course, err := s.courseRepo.GetCourse(tx, model.GetCourse{
		CourseID: courseID,
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("course not found")
		}
		return nil, apperrors.InternalServer("failed to get course details")
	}

	if param.Name == nil && param.Description == nil && file == nil {
		return nil, apperrors.BadRequest("at least one field must be provided for update")
	}

	if param.Name != nil {
		course.Name = *param.Name
	}
	if param.Description != nil {
		course.Description = *param.Description
	}

	if file != nil {
		if course.ImageURL != "" {
			err := s.supabase.DeleteFile(course.ImageURL)
			if err != nil {
				log.Printf("failed to delete old image: %v", err)
			}
		}
		imageUrl, err := s.supabase.UploadFile(file)
		if err != nil {
			return nil, apperrors.InternalServer("failed to upload image")
		}
		course.ImageURL = imageUrl
	}

	err = s.courseRepo.UpdateCourse(tx, course)
	if err != nil {
		return nil, apperrors.InternalServer("failed to update course")
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.UpdateCourseResponse{
		CourseID:       courseID,
		Name:           course.Name,
		Description:    course.Description,
		ImageURL:       course.ImageURL,
		EnrollmentCode: course.EnrollmentCode,
		UpdatedAt:      time.Now(),
	}, nil
}

func (s *CourseService) DeleteCourse(teacherID, courseID uuid.UUID) error {
	tx := s.db.Begin()
	defer tx.Rollback()

	isTeaching, err := s.courseRepo.IsUserTeaching(tx, courseID, teacherID)
	if err != nil {
		return apperrors.InternalServer("failed to check if user is teaching")
	}

	if !isTeaching {
		return apperrors.Forbidden("you are not teaching this course")
	}

	course, err := s.courseRepo.GetCourse(tx, model.GetCourse{
		CourseID: courseID,
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return apperrors.NotFound("course not found")
		}
		return apperrors.InternalServer("failed to get course details")
	}

	err = s.courseRepo.DeleteCourse(tx, courseID)
	if err != nil {
		return apperrors.InternalServer("failed to delete course")
	}

	if course.ImageURL != "" {
		err := s.supabase.DeleteFile(course.ImageURL)
		if err != nil {
			log.Printf("failed to delete old image: %v", err)
		}
	}

	err = tx.Commit().Error
	if err != nil {
		return apperrors.InternalServer("failed to commit transaction")
	}

	return nil
}

func (s *CourseService) GetEnrolledStudents(teacherID, courseID uuid.UUID, param *model.GetEnrolledStudentRequest) (*model.GetEnrolledStudentResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	isTeaching, err := s.courseRepo.IsUserTeaching(tx, courseID, teacherID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to check teaching status")
	}
	if !isTeaching {
		return nil, apperrors.Forbidden("you are not teaching this course")
	}

	_, err = s.courseRepo.GetCourse(tx, model.GetCourse{CourseID: courseID})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("course not found")
		}
		return nil, apperrors.InternalServer("failed to get course")
	}

	page, perPage := s.normalizePagination(param.Page, param.PerPage)

	students, total, err := s.courseRepo.GetEnrolledStudents(tx, courseID, page, perPage)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get enrolled students")
	}

	studentInfos := make([]model.EnrolledStudentInfo, 0, len(students))
	for _, student := range students {
		enrolledAt, _ := s.courseRepo.GetEnrollmentDate(tx, courseID, student.ElearningUserID)

		studentInfos = append(studentInfos, model.EnrolledStudentInfo{
			StudentID:  student.ElearningUserID,
			Name:       student.FirstName + " " + student.LastName,
			Email:      *student.Email,
			Team:       s.buildTeamInfo(student),
			EnrolledAt: enrolledAt,
		})
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.GetEnrolledStudentResponse{
		Students:   studentInfos,
		Pagination: s.buildPagination(page, perPage, total),
	}, nil
}

func (s *CourseService) normalizePagination(page, perPage int) (int, int) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}
	if perPage > 100 {
		perPage = 100
	}
	return page, perPage
}

func (s *CourseService) buildTeamInfo(student *entity.ELearningUser) *model.TeamInfo {
	if student.Team.TeamID == uuid.Nil {
		return nil
	}

	memberInfos := make([]model.MemberInfo, 0, len(student.Team.TeamMembers))
	for _, member := range student.Team.TeamMembers {
		role := "member"
		if member.TeamMemberID == student.ElearningUserID {
			role = "leader"
		}

		memberInfos = append(memberInfos, model.MemberInfo{
			MemberID: member.TeamMemberID,
			Name:     member.Name,
			Role:     role,
		})
	}

	return &model.TeamInfo{
		TeamID:      student.Team.TeamID,
		TeamName:    student.Team.Name,
		MemberCount: len(memberInfos),
		Members:     memberInfos,
	}
}

func (s *CourseService) buildPagination(page, perPage, total int) model.PaginationMetadata {
	totalPages := (total + perPage - 1) / perPage
	return model.PaginationMetadata{
		CurrentPage: page,
		PerPage:     perPage,
		TotalItems:  total,
		TotalPages:  totalPages,
	}
}
