package ui

import (
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"
)

const (
	calendarDateLayout  = "2006-01-02"
	calendarMonthLayout = "2006-01"
)

type calendarWeekday struct {
	short string
	long  string
}

type calendarCell struct {
	empty    bool
	text     string
	date     string
	label    string
	selected bool
	today    bool
}

type calendarData struct {
	id             string
	name           string
	monthValue     string
	selected       string
	today          string
	weekStartValue string
	title          string
	weekdays       []calendarWeekday
	weeks          [][]calendarCell
}

// Calendar renders a month grid for p.Month, or for the month of p.Selected,
// or the current month, with p.ID or a generated id. The exported wrapper
// resolves the date fields before rendering the template.
func Calendar(p CalendarProps) templ.Component {
	id := safeID(p.ID, "ui-calendar")
	return calendarView(p, newCalendarData(p, id))
}

func newCalendarData(p CalendarProps, id string) calendarData {
	selected := normalizeISODate(p.Selected)
	today := calendarToday(p.Today)
	weekStart := calendarWeekStart(p.WeekStart)
	month := calendarMonthTime(p.Month, selected)
	monthValue := month.Format(calendarMonthLayout)
	daysInMonth := time.Date(month.Year(), month.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
	offset := (int(month.Weekday()) - weekStart + 7) % 7
	weekCount := (offset + daysInMonth + 6) / 7
	weeks := make([][]calendarCell, weekCount)
	for w := range weeks {
		row := make([]calendarCell, 7)
		for d := range row {
			day := w*7 + d - offset + 1
			if day < 1 || day > daysInMonth {
				row[d] = calendarCell{empty: true}
				continue
			}
			date := time.Date(month.Year(), month.Month(), day, 0, 0, 0, 0, time.UTC)
			iso := date.Format(calendarDateLayout)
			row[d] = calendarCell{
				text:     strconv.Itoa(day),
				date:     iso,
				label:    date.Format("Monday, January 2, 2006"),
				selected: iso == selected,
				today:    iso == today,
			}
		}
		weeks[w] = row
	}
	return calendarData{
		id:             id,
		name:           p.Name,
		monthValue:     monthValue,
		selected:       selected,
		today:          today,
		weekStartValue: strconv.Itoa(weekStart),
		title:          month.Format("January 2006"),
		weekdays:       calendarWeekdayList(weekStart),
		weeks:          weeks,
	}
}

func calendarLabel(s string) string {
	if strings.TrimSpace(s) == "" {
		return "Calendar"
	}
	return s
}

// parseISODate parses a strict YYYY-MM-DD date in UTC.
func parseISODate(s string) (time.Time, bool) {
	if len(s) != len(calendarDateLayout) {
		return time.Time{}, false
	}
	t, err := time.Parse(calendarDateLayout, s)
	if err != nil || t.Format(calendarDateLayout) != s {
		return time.Time{}, false
	}
	return t, true
}

// normalizeISODate returns s when it is a valid YYYY-MM-DD date, else "".
func normalizeISODate(s string) string {
	if t, ok := parseISODate(s); ok {
		return t.Format(calendarDateLayout)
	}
	return ""
}

// formatDateLongISO formats a valid YYYY-MM-DD date as "December 18, 2026".
func formatDateLongISO(s string) string {
	if t, ok := parseISODate(s); ok {
		return t.Format("January 2, 2006")
	}
	return ""
}

func calendarToday(s string) string {
	if t, ok := parseISODate(s); ok {
		return t.Format(calendarDateLayout)
	}
	return time.Now().Format(calendarDateLayout)
}

func calendarWeekStart(w time.Weekday) int {
	if w < time.Sunday || w > time.Saturday {
		return 0
	}
	return int(w)
}

// calendarWeekdayList returns the seven column labels starting at weekStart.
// 2024-01-07 is a Sunday.
func calendarWeekdayList(weekStart int) []calendarWeekday {
	out := make([]calendarWeekday, 7)
	for i := range out {
		day := time.Date(2024, time.January, 7+weekStart+i, 0, 0, 0, 0, time.UTC)
		out[i] = calendarWeekday{short: day.Format("Mon"), long: day.Weekday().String()}
	}
	return out
}

// calendarMonthTime resolves Month (YYYY-MM), else Selected, else the current
// month to the first day of that month in UTC.
func calendarMonthTime(month, selected string) time.Time {
	if len(month) == len(calendarMonthLayout) {
		if t, err := time.Parse(calendarMonthLayout, month); err == nil && t.Format(calendarMonthLayout) == month {
			return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
		}
	}
	if t, ok := parseISODate(selected); ok {
		return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
	}
	now := time.Now()
	return time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
}
