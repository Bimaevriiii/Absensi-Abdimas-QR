package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

type WorkHours struct {
	Active    bool   `json:"active"`
	Arrival   string `json:"arrival"`
	Departure string `json:"departure"`
}
type ScheduleDay struct {
	Day     int       `json:"day"`
	Student WorkHours `json:"murid"`
	Teacher WorkHours `json:"guru"`
	Staff   WorkHours `json:"staf"`
}

func legacySchedule(cfg Settings) []ScheduleDay {
	week := make([]ScheduleDay, 7)
	for i := range week {
		week[i] = ScheduleDay{Day: i + 1,
			Student: WorkHours{true, cfg.StudentTime, cfg.StudentDepartureTime},
			Teacher: WorkHours{true, cfg.TeacherTime, cfg.TeacherDepartureTime},
			Staff:   WorkHours{true, cfg.TeacherTime, cfg.TeacherDepartureTime}}
	}
	return week
}
func validateSchedule(week []ScheduleDay) error {
	if len(week) != 7 {
		return errors.New("Isi jadwal Senin sampai Minggu.")
	}
	for i, day := range week {
		if day.Day != i+1 {
			return errors.New("Urutkan jadwal dari Senin sampai Minggu.")
		}
		for _, hours := range []WorkHours{day.Student, day.Teacher, day.Staff} {
			if !validClock(hours.Arrival) || !validClock(hours.Departure) || hours.Departure <= hours.Arrival {
				return fmt.Errorf("Jam pulang hari ke-%d harus setelah jam masuk pada hari yang sama.", day.Day)
			}
		}
	}
	return nil
}
func hoursFor(cfg Settings, day, category string) WorkHours {
	date, _ := time.Parse("2006-01-02", day)
	weekday := (int(date.Weekday()) + 6) % 7
	week := cfg.Weekly
	if len(week) != 7 {
		week = legacySchedule(cfg)
	}
	entry := week[weekday]
	switch category {
	case "murid":
		return entry.Student
	case "staf":
		return entry.Staff
	default:
		return entry.Teacher
	}
}
func (s *Server) settingsAt(ctx context.Context, cfg Settings, day string) (Settings, error) {
	var raw []byte
	err := s.db.QueryRowContext(ctx, `SELECT schedule FROM weekly_schedules WHERE settings_id='main' AND effective_from<=$1 ORDER BY effective_from DESC LIMIT 1`, day).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		cfg.Weekly = legacySchedule(cfg)
		return cfg, nil
	}
	if err != nil {
		return cfg, err
	}
	err = json.Unmarshal(raw, &cfg.Weekly)
	return cfg, err
}
func categoryFor(role, employee string) string {
	if role == "murid" {
		return "murid"
	}
	if employee == "staf" {
		return "staf"
	}
	return "guru"
}
