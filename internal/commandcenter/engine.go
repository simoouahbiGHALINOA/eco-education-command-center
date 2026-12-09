package commandcenter

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

var ErrInvalidSnapshot = errors.New("invalid education snapshot")

type AttendanceStatus string

const (
	Present AttendanceStatus = "present"
	Absent  AttendanceStatus = "absent"
	Excused AttendanceStatus = "excused"
)

type Cohort struct {
	ID         string
	Name       string
	LearnerIDs []string
}

type Course struct {
	ID       string
	Name     string
	Capacity int
	Enrolled int
}

type AttendanceRecord struct {
	LearnerID string
	CohortID  string
	Date      string
	Status    AttendanceStatus
}

type Snapshot struct {
	Cohorts    []Cohort
	Courses    []Course
	Attendance []AttendanceRecord
}

type CohortSummary struct {
	CohortID       string
	Name           string
	Learners       int
	Present        int
	Absent         int
	Excused        int
	AttendanceRate float64
}

type CourseCapacity struct {
	CourseID    string
	Name        string
	Capacity    int
	Enrolled    int
	Available   int
	Utilization float64
}

type RiskLevel string

const (
	RiskWarning  RiskLevel = "warning"
	RiskCritical RiskLevel = "critical"
)

type RiskSignal struct {
	EntityType string
	EntityID   string
	Level      RiskLevel
	Code       string
	Message    string
}

type Dashboard struct {
	Cohorts []CohortSummary
	Courses []CourseCapacity
	Risks   []RiskSignal
}

// Aggregate validates a point-in-time education snapshot and returns stable,
// cohort-level attendance, course-capacity, and intervention summaries.
func Aggregate(snapshot Snapshot) (Dashboard, error) {
	cohorts := make(map[string]Cohort, len(snapshot.Cohorts))
	learnerCohort := make(map[string]string)
	for _, cohort := range snapshot.Cohorts {
		if strings.TrimSpace(cohort.ID) == "" || strings.TrimSpace(cohort.Name) == "" {
			return Dashboard{}, fmt.Errorf("%w: cohort id and name are required", ErrInvalidSnapshot)
		}
		if _, exists := cohorts[cohort.ID]; exists {
			return Dashboard{}, fmt.Errorf("%w: duplicate cohort %q", ErrInvalidSnapshot, cohort.ID)
		}
		cohorts[cohort.ID] = cohort
		seen := make(map[string]bool, len(cohort.LearnerIDs))
		for _, learnerID := range cohort.LearnerIDs {
			if strings.TrimSpace(learnerID) == "" || seen[learnerID] {
				return Dashboard{}, fmt.Errorf("%w: empty or duplicate learner in cohort %q", ErrInvalidSnapshot, cohort.ID)
			}
			if prior, exists := learnerCohort[learnerID]; exists {
				return Dashboard{}, fmt.Errorf("%w: learner %q belongs to cohorts %q and %q", ErrInvalidSnapshot, learnerID, prior, cohort.ID)
			}
			seen[learnerID] = true
			learnerCohort[learnerID] = cohort.ID
		}
	}

	courseByID := make(map[string]Course, len(snapshot.Courses))
	for _, course := range snapshot.Courses {
		if strings.TrimSpace(course.ID) == "" || strings.TrimSpace(course.Name) == "" || course.Capacity < 0 || course.Enrolled < 0 {
			return Dashboard{}, fmt.Errorf("%w: course requires an id, name, and non-negative capacity/enrollment", ErrInvalidSnapshot)
		}
		if _, exists := courseByID[course.ID]; exists {
			return Dashboard{}, fmt.Errorf("%w: duplicate course %q", ErrInvalidSnapshot, course.ID)
		}
		courseByID[course.ID] = course
	}

	type counts struct{ present, absent, excused int }
	attendanceByCohort := make(map[string]*counts, len(cohorts))
	attendanceByLearner := make(map[string]*counts, len(learnerCohort))
	for id := range cohorts {
		attendanceByCohort[id] = &counts{}
	}
	for id := range learnerCohort {
		attendanceByLearner[id] = &counts{}
	}
	seenAttendance := make(map[string]bool, len(snapshot.Attendance))
	for _, record := range snapshot.Attendance {
		cohortID, cohortExists := cohorts[record.CohortID]
		if strings.TrimSpace(record.LearnerID) == "" || strings.TrimSpace(record.Date) == "" || !cohortExists || learnerCohort[record.LearnerID] != record.CohortID {
			return Dashboard{}, fmt.Errorf("%w: attendance must reference a learner in an existing cohort and include a date", ErrInvalidSnapshot)
		}
		key := record.CohortID + "\x00" + record.LearnerID + "\x00" + record.Date
		if seenAttendance[key] {
			return Dashboard{}, fmt.Errorf("%w: duplicate attendance record for learner %q on %q", ErrInvalidSnapshot, record.LearnerID, record.Date)
		}
		seenAttendance[key] = true
		switch record.Status {
		case Present:
			attendanceByCohort[cohortID.ID].present++
			attendanceByLearner[record.LearnerID].present++
		case Absent:
			attendanceByCohort[cohortID.ID].absent++
			attendanceByLearner[record.LearnerID].absent++
		case Excused:
			attendanceByCohort[cohortID.ID].excused++
			attendanceByLearner[record.LearnerID].excused++
		default:
			return Dashboard{}, fmt.Errorf("%w: unknown attendance status %q", ErrInvalidSnapshot, record.Status)
		}
	}

	dashboard := Dashboard{
		Cohorts: make([]CohortSummary, 0, len(cohorts)),
		Courses: make([]CourseCapacity, 0, len(courseByID)),
		Risks:   make([]RiskSignal, 0),
	}
	for id, cohort := range cohorts {
		count := attendanceByCohort[id]
		eligible := count.present + count.absent
		rate := 0.0
		if eligible > 0 {
			rate = float64(count.present) / float64(eligible)
		}
		dashboard.Cohorts = append(dashboard.Cohorts, CohortSummary{
			CohortID: id, Name: cohort.Name, Learners: len(cohort.LearnerIDs),
			Present: count.present, Absent: count.absent, Excused: count.excused, AttendanceRate: rate,
		})
		if eligible > 0 && rate < 0.75 {
			dashboard.Risks = append(dashboard.Risks, RiskSignal{
				EntityType: "cohort", EntityID: id, Level: RiskWarning, Code: "low-cohort-attendance",
				Message: fmt.Sprintf("%s attendance is %.0f%%, below the 75%% target", cohort.Name, rate*100),
			})
		}
	}
	for learnerID, count := range attendanceByLearner {
		eligible := count.present + count.absent
		if eligible >= 2 && float64(count.present)/float64(eligible) < 0.5 {
			dashboard.Risks = append(dashboard.Risks, RiskSignal{
				EntityType: "learner", EntityID: learnerID, Level: RiskWarning, Code: "repeated-absence",
				Message: fmt.Sprintf("Learner %s attended fewer than half of %d recorded sessions", learnerID, eligible),
			})
		}
	}
	for _, course := range courseByID {
		available := course.Capacity - course.Enrolled
		utilization := 0.0
		if course.Capacity > 0 {
			utilization = float64(course.Enrolled) / float64(course.Capacity)
		}
		dashboard.Courses = append(dashboard.Courses, CourseCapacity{
			CourseID: course.ID, Name: course.Name, Capacity: course.Capacity,
			Enrolled: course.Enrolled, Available: available, Utilization: utilization,
		})
		if course.Enrolled > course.Capacity {
			dashboard.Risks = append(dashboard.Risks, RiskSignal{
				EntityType: "course", EntityID: course.ID, Level: RiskCritical, Code: "over-capacity",
				Message: fmt.Sprintf("%s is over capacity by %d learners", course.Name, course.Enrolled-course.Capacity),
			})
		} else if course.Capacity > 0 && course.Enrolled == course.Capacity {
			dashboard.Risks = append(dashboard.Risks, RiskSignal{
				EntityType: "course", EntityID: course.ID, Level: RiskWarning, Code: "at-capacity",
				Message: fmt.Sprintf("%s has no remaining seats", course.Name),
			})
		}
	}

	sort.Slice(dashboard.Cohorts, func(i, j int) bool { return dashboard.Cohorts[i].CohortID < dashboard.Cohorts[j].CohortID })
	sort.Slice(dashboard.Courses, func(i, j int) bool { return dashboard.Courses[i].CourseID < dashboard.Courses[j].CourseID })
	sort.Slice(dashboard.Risks, func(i, j int) bool {
		if dashboard.Risks[i].Level != dashboard.Risks[j].Level {
			return dashboard.Risks[i].Level == RiskCritical
		}
		if dashboard.Risks[i].EntityType != dashboard.Risks[j].EntityType {
			return dashboard.Risks[i].EntityType < dashboard.Risks[j].EntityType
		}
		return dashboard.Risks[i].EntityID < dashboard.Risks[j].EntityID
	})
	return dashboard, nil
}
