package domain

import "github.com/cylixlee/fwb/internal/consts"

// DoctorEntry is one diagnostic line. Code is an i18n key; Args fill it in.
type DoctorEntry struct {
	Level consts.DoctorLevel
	Code  string
	Args  []any
}

// DoctorReport is the result of a doctor run.
type DoctorReport struct {
	Entries []DoctorEntry
}
