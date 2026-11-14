package types

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// Length caps for the self-declared profile, in characters.
const (
	MaxProfileFieldLength = 120
	MaxProfileBioLength   = 1000
)

// UserProfileInfo is what a user tells about themselves on the profile page:
// shown to the user and to the other members of their workspaces. Every field
// is optional free text; empty means "not given".
type UserProfileInfo struct {
	FullName   string `json:"full_name,omitempty"`
	JobTitle   string `json:"job_title,omitempty"`
	Department string `json:"department,omitempty"`
	Phone      string `json:"phone,omitempty"`
	Bio        string `json:"bio,omitempty"`
}

// Normalize trims every field and checks the length caps.
func (p *UserProfileInfo) Normalize() error {
	short := map[string]*string{
		"full_name":  &p.FullName,
		"job_title":  &p.JobTitle,
		"department": &p.Department,
		"phone":      &p.Phone,
	}
	for name, value := range short {
		*value = strings.TrimSpace(*value)
		if utf8.RuneCountInString(*value) > MaxProfileFieldLength {
			return fmt.Errorf("%s must not exceed %d characters", name, MaxProfileFieldLength)
		}
	}
	p.Bio = strings.TrimSpace(p.Bio)
	if utf8.RuneCountInString(p.Bio) > MaxProfileBioLength {
		return fmt.Errorf("bio must not exceed %d characters", MaxProfileBioLength)
	}
	return nil
}

// IsEmpty reports whether no field is given.
func (p UserProfileInfo) IsEmpty() bool {
	return p == UserProfileInfo{}
}
