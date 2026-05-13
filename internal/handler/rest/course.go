package rest

import (
	"github.com/azmiagr/lms-project/entity"
	"github.com/azmiagr/lms-project/model"
	"github.com/azmiagr/lms-project/pkg/response"
	"github.com/azmiagr/lms-project/pkg/validator"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (r *Rest) CreateCourse(c *gin.Context) {
	var userID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			userID = u.ElearningUserID
		}
	}

	var param model.CreateCourseRequest

	param.Name = c.PostForm("name")
	param.Description = c.PostForm("description")

	if param.Name == "" || param.Description == "" {
		response.Error(c, http.StatusBadRequest, "invalid request", nil)
		return
	}

	file, err := c.FormFile("photo")
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request", err)
		return
	}

	err = validator.ValidateImageFile(file, 1)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request", err)
		return
	}

	result, err := r.service.Course.CreateCourse(userID, &param, file)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "course created successfully", result)
}

func (r *Rest) BrowseCourses(c *gin.Context) {
	var userID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			userID = u.ElearningUserID
		}
	}

	var param model.BrowseCourseRequest
	err := c.ShouldBindQuery(&param)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "failed to bind input", err)
		return
	}

	result, err := r.service.Course.BrowseCourses(userID, &param)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "success to browse courses", result)
}

func (r *Rest) EnrollCourse(c *gin.Context) {
	var userID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			userID = u.ElearningUserID
		}
	}

	var param model.EnrollCourseRequest
	err := c.ShouldBindJSON(&param)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "failed to bind input", err)
		return
	}

	result, err := r.service.Course.EnrollCourse(userID, &param)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "success to enroll course", result)
}

func (r *Rest) GetMyEnrolledCourses(c *gin.Context) {
	var userID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			userID = u.ElearningUserID
		}
	}

	result, err := r.service.Course.GetMyEnrolledCourses(userID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "success to get my enrolled courses", result)
}

func (r *Rest) GetCourseDetails(c *gin.Context) {
	var userID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			userID = u.ElearningUserID
		}
	}

	courseIDStr := c.Param("courseID")
	courseID, err := uuid.Parse(courseIDStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid course ID", err)
		return
	}

	result, err := r.service.Course.GetCourseDetails(userID, courseID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "success to get course details", result)
}

func (r *Rest) GetMyTeachingCourses(c *gin.Context) {
	var userID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			userID = u.ElearningUserID
		}
	}

	result, err := r.service.Course.GetMyTeachingCourses(userID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "success to get my teaching courses", result)
}

func (r *Rest) AddCoTeacher(c *gin.Context) {
	var currentTeacherID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			currentTeacherID = u.ElearningUserID
		}
	}

	courseIDStr := c.Param("courseID")
	courseID, err := uuid.Parse(courseIDStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid course ID", err)
		return
	}

	var param model.AddCoTeacherRequest
	err = c.ShouldBindJSON(&param)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "failed to bind input", err)
		return
	}

	result, err := r.service.Course.AddCoTeacher(currentTeacherID, courseID, &param)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "success to add co teacher", result)
}

func (r *Rest) UpdateCourse(c *gin.Context) {
	var teacherID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			teacherID = u.ElearningUserID
		}
	}

	courseIDStr := c.Param("courseID")
	courseID, err := uuid.Parse(courseIDStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid course ID", err)
		return
	}

	var param model.UpdateCourseRequest
	if err := c.ShouldBind(&param); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request", err)
		return
	}

	file, _ := c.FormFile("photo")

	result, err := r.service.Course.UpdateCourse(teacherID, courseID, file, &param)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "success to update course", result)
}

func (r *Rest) DeleteCourse(c *gin.Context) {
	var teacherID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			teacherID = u.ElearningUserID
		}
	}

	courseIDStr := c.Param("courseID")
	courseID, err := uuid.Parse(courseIDStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid course ID", err)
		return
	}

	err = r.service.Course.DeleteCourse(teacherID, courseID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "success to delete course", nil)
}

func (r *Rest) GetEnrolledStudents(c *gin.Context) {
	var teacherID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			teacherID = u.ElearningUserID
		}
	}

	courseIDStr := c.Param("courseID")
	courseID, err := uuid.Parse(courseIDStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid course ID", err)
		return
	}

	var param model.GetEnrolledStudentRequest
	err = c.ShouldBindQuery(&param)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "failed to bind input", err)
		return
	}

	result, err := r.service.Course.GetEnrolledStudents(teacherID, courseID, &param)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "success to get enrolled students", result)
}
