package httpapi

import (
	"time"

	"toolshed/internal/config"
	"toolshed/internal/model"
	"toolshed/internal/store"
)

// seesPersonal reports whether the holder of a token may see who the members
// are. For everybody else names are shortened and contact data is missing.
func seesPersonal(who config.Token) bool { return who.Role.Includes(config.RoleDesk) }

// publicMember is a member without personal data. It lists what may be shown,
// so that a new field of a member stays hidden until somebody decides about it.
type publicMember struct {
	ID           string     `json:"id"`
	Name         string     `json:"name"`
	Tier         model.Tier `json:"tier"`
	JoinedAt     time.Time  `json:"joined_at"`
	Blocked      bool       `json:"blocked"`
	Forgotten    bool       `json:"forgotten"`
	OpenLoans    int        `json:"open_loans"`
	OverdueLoans int        `json:"overdue_loans"`
}

func publicMemberOf(m store.MemberRow) publicMember {
	return publicMember{
		ID:           m.ID,
		Name:         m.Public().Name,
		Tier:         m.Tier,
		JoinedAt:     m.JoinedAt,
		Blocked:      m.Blocked,
		Forgotten:    m.Forgotten,
		OpenLoans:    m.OpenLoans,
		OverdueLoans: m.OverdueLoans,
	}
}
