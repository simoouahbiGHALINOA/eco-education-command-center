package commandcenter

import (
	"errors"
	"testing"
)

func TestAggregateBuildsCohortCapacityAndRiskDashboard(t *testing.T) {
	dashboard, err := Aggregate(Snapshot{
		Cohorts: []Cohort{
			{ID: "cohort-b", Name: "North", LearnerIDs: []string{"learner-1", "learner-2"}},
			{ID: "cohort-a", Name: "South", LearnerIDs: []string{"learner-3"}},
		},
		Courses: []Course{
			{ID: "course-full", Name: "Biology", Capacity: 2, Enrolled: 2},
			{ID: "course-over", Name: "Physics", Capacity: 1, Enrolled: 2},
		},
		Attendance: []AttendanceRecord{
			{LearnerID: "learner-1", CohortID: "cohort-b", Date: "2026-09-01", Status: Present},
			{LearnerID: "learner-2", CohortID: "cohort-b", Date: "2026-09-01", Status: Absent},
			{LearnerID: "learner-1", CohortID: "cohort-b", Date: "2026-09-08", Status: Present},
			{LearnerID: "learner-2", CohortID: "cohort-b", Date: "2026-09-08", Status: Absent},
			{LearnerID: "learner-3", CohortID: "cohort-a", Date: "2026-09-01", Status: Excused},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(dashboard.Cohorts) != 2 || dashboard.Cohorts[0].CohortID != "cohort-a" {
		t.Fatalf("cohorts are not deterministic: %#v", dashboard.Cohorts)
	}
	north := dashboard.Cohorts[1]
	if north.Learners != 2 || north.Present != 2 || north.Absent != 2 || north.AttendanceRate != 0.5 {
		t.Fatalf("unexpected cohort attendance aggregate: %#v", north)
	}
	if dashboard.Cohorts[0].AttendanceRate != 0 || dashboard.Cohorts[0].Excused != 1 {
		t.Fatalf("excused-only attendance should not count in denominator: %#v", dashboard.Cohorts[0])
	}
	if dashboard.Courses[0].Available != 0 || dashboard.Courses[0].Utilization != 1 {
		t.Fatalf("unexpected full-course capacity: %#v", dashboard.Courses[0])
	}
	if dashboard.Courses[1].Available != -1 || dashboard.Courses[1].Utilization != 2 {
		t.Fatalf("over-capacity courses should remain visible: %#v", dashboard.Courses[1])
	}
	codes := make(map[string]bool)
	for _, risk := range dashboard.Risks {
		codes[risk.Code+":"+risk.EntityID] = true
	}
	for _, expected := range []string{"low-cohort-attendance:cohort-b", "repeated-absence:learner-2", "at-capacity:course-full", "over-capacity:course-over"} {
		if !codes[expected] {
			t.Errorf("missing risk signal %q in %#v", expected, dashboard.Risks)
		}
	}
}

func TestAggregateRejectsInvalidAttendanceReferencesAndDuplicates(t *testing.T) {
	base := Snapshot{Cohorts: []Cohort{{ID: "c1", Name: "Cohort 1", LearnerIDs: []string{"l1"}}}}
	cases := []struct {
		name       string
		attendance []AttendanceRecord
	}{
		{name: "unknown learner", attendance: []AttendanceRecord{{LearnerID: "other", CohortID: "c1", Date: "2026-09-01", Status: Present}}},
		{name: "duplicate session", attendance: []AttendanceRecord{{LearnerID: "l1", CohortID: "c1", Date: "2026-09-01", Status: Present}, {LearnerID: "l1", CohortID: "c1", Date: "2026-09-01", Status: Absent}}},
		{name: "unknown status", attendance: []AttendanceRecord{{LearnerID: "l1", CohortID: "c1", Date: "2026-09-01", Status: "late"}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			base.Attendance = tc.attendance
			if _, err := Aggregate(base); !errors.Is(err, ErrInvalidSnapshot) {
				t.Fatalf("Aggregate() error = %v, want ErrInvalidSnapshot", err)
			}
		})
	}
}

func TestAggregateRejectsInvalidCourseCapacity(t *testing.T) {
	_, err := Aggregate(Snapshot{Courses: []Course{{ID: "c", Name: "Course", Capacity: -1}}})
	if !errors.Is(err, ErrInvalidSnapshot) {
		t.Fatalf("Aggregate() error = %v, want ErrInvalidSnapshot", err)
	}
}
