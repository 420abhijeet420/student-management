package models

import (
	"database/sql"
	"sort"
)

type Student struct {
    ID     int     `json:"id"`
    Name   string  `json:"name"`
    RollNo int     `json:"roll_no"`
    Marks  float64 `json:"marks"`
    Grade  string  `json:"grade"`
}

// RecalculateGrades computes grades for all students using percentile rules.
// Uses plain SQL via *sql.DB.
func RecalculateGrades(db *sql.DB) error {
    rows, err := db.Query("SELECT id, marks FROM students")
    if err != nil {
        return err
    }
    defer rows.Close()

    type s struct {
        id    int
        marks float64
    }

    var list []s
    for rows.Next() {
        var it s
        if err := rows.Scan(&it.id, &it.marks); err != nil {
            return err
        }
        list = append(list, it)
    }

    if len(list) == 0 {
        return nil
    }

    // sort by marks desc
    sort.SliceStable(list, func(i, j int) bool { return list[i].marks > list[j].marks })
    n := len(list)

    cutoff := func(p float64) int {
        idx := int((p / 100.0) * float64(n))
        if idx < 0 {
            idx = 0
        }
        if idx > n {
            idx = n
        }
        return idx
    }

    aPlusEnd := cutoff(10)
    aEnd := cutoff(30)
    bEnd := cutoff(50)
    cEnd := cutoff(70)
    dEnd := cutoff(90)

    tx, err := db.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback()

    upd, err := tx.Prepare("UPDATE students SET grade = $1 WHERE id = $2")
    if err != nil {
        return err
    }
    defer upd.Close()

    for i := range list {
        var grade string
        if list[i].marks < 40 {
            grade = "F"
        } else if i < aPlusEnd {
            grade = "A+"
        } else if i < aEnd {
            grade = "A"
        } else if i < bEnd {
            grade = "B"
        } else if i < cEnd {
            grade = "C"
        } else if i < dEnd {
            grade = "D"
        } else {
            grade = "E"
        }

        if _, err := upd.Exec(grade, list[i].id); err != nil {
            return err
        }
    }

    return tx.Commit()
}
