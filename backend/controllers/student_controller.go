package controllers

import (
	"database/sql"
	"net/http"
	"strconv"

	"student-management/database"
	"student-management/models"
	"student-management/utils"

	"github.com/gin-gonic/gin"
)

// CreateStudent creates a new student and recalculates grades
func CreateStudent(c *gin.Context) { // c is the variable name for -> http req - res object && gin.Context stores everything about the current HTTP request , while * points to it
    var input models.Student
    if err := c.ShouldBindJSON(&input); err != nil { 
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    var id int
    err := database.DB.QueryRow(
        "INSERT INTO students (name, roll_no, marks, grade) VALUES ($1,$2,$3,$4) RETURNING id",
        input.Name, input.RollNo, input.Marks, input.Grade,
    ).Scan(&id)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    input.ID = id

    if err := utils.RecalculateGrades(database.DB); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusCreated, input)
}

// GetAllStudents returns all students
func GetAllStudents(c *gin.Context) {
    rows, err := database.DB.Query("SELECT id, name, roll_no, marks, grade FROM students ORDER BY roll_no")
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    defer rows.Close()

    var out []models.Student
    for rows.Next() {
        var s models.Student
        if err := rows.Scan(&s.ID, &s.Name, &s.RollNo, &s.Marks, &s.Grade); err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
            return
        }
        out = append(out, s)
    }

    c.JSON(http.StatusOK, out)
}

// GetStudentByRoll fetches a student by roll number
func GetStudentByRoll(c *gin.Context) {
    roll := c.Param("roll")
    r, err := strconv.Atoi(roll)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid roll"})
        return
    }

    var s models.Student
    err = database.DB.QueryRow("SELECT id, name, roll_no, marks, grade FROM students WHERE roll_no = $1", r).Scan(&s.ID, &s.Name, &s.RollNo, &s.Marks, &s.Grade)
    if err == sql.ErrNoRows {
        c.JSON(http.StatusNotFound, gin.H{"error": "student not found"})
        return
    }
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, s)
}

// DeleteStudent deletes by roll number
func DeleteStudent(c *gin.Context) {
    roll := c.Param("roll")
    r, err := strconv.Atoi(roll)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid roll"})
        return
    }

    _, err = database.DB.Exec("DELETE FROM students WHERE roll_no = $1", r)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    _ = utils.RecalculateGrades(database.DB)
    c.Status(http.StatusNoContent)
}

// UpdateMarks updates marks for a student and recalculates grades
func UpdateMarks(c *gin.Context) {
    roll := c.Param("roll")
    r, err := strconv.Atoi(roll)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid roll"})
        return
    }

    var payload struct{
        Marks float64 `json:"marks"`
    }
    if err := c.ShouldBindJSON(&payload); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    _, err = database.DB.Exec("UPDATE students SET marks = $1 WHERE roll_no = $2", payload.Marks, r)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    if err := utils.RecalculateGrades(database.DB); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    // return updated student
    var s models.Student
    err = database.DB.QueryRow("SELECT id, name, roll_no, marks, grade FROM students WHERE roll_no = $1", r).Scan(&s.ID, &s.Name, &s.RollNo, &s.Marks, &s.Grade)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, s)
}
