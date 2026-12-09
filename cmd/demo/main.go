package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-education-command-center/internal/commandcenter"
)

func main() {
	dashboard, err := commandcenter.Aggregate(commandcenter.Snapshot{
		Cohorts: []commandcenter.Cohort{{ID: "cohort-2026-a", Name: "Year 1", LearnerIDs: []string{"learner-101", "learner-102", "learner-103"}}},
		Courses: []commandcenter.Course{{ID: "course-math", Name: "Applied Mathematics", Capacity: 24, Enrolled: 24}, {ID: "course-science", Name: "Science Lab", Capacity: 20, Enrolled: 18}},
		Attendance: []commandcenter.AttendanceRecord{
			{LearnerID: "learner-101", CohortID: "cohort-2026-a", Date: "2026-09-01", Status: commandcenter.Present},
			{LearnerID: "learner-102", CohortID: "cohort-2026-a", Date: "2026-09-01", Status: commandcenter.Absent},
			{LearnerID: "learner-103", CohortID: "cohort-2026-a", Date: "2026-09-01", Status: commandcenter.Present},
			{LearnerID: "learner-101", CohortID: "cohort-2026-a", Date: "2026-09-08", Status: commandcenter.Present},
			{LearnerID: "learner-102", CohortID: "cohort-2026-a", Date: "2026-09-08", Status: commandcenter.Absent},
			{LearnerID: "learner-103", CohortID: "cohort-2026-a", Date: "2026-09-08", Status: commandcenter.Present},
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Cohorts: %+v\nCourse capacity: %+v\nRisk signals: %+v\n", dashboard.Cohorts, dashboard.Courses, dashboard.Risks)
}
